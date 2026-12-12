package internal

import (
	"context"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xanygo/anygo/safely"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xsys/xpower"
	"github.com/xanygo/deskbot/internal/asset"
	"github.com/xanygo/deskbot/internal/helper"
)

var shutdownTabInstance = &shutdownTab{}

var _ Tab = (*shutdownTab)(nil)

type shutdownTab struct {
	timer      *time.Timer // 执行关机的定时器
	trayTicker *time.Ticker

	shutdownTime time.Time // 关机时间
	remind       float64   // 提前提醒的时长,分钟

	widgetOnceValue func() *mygo.Window
}

func (s *shutdownTab) Init() {
	s.remind = 5
	s.widgetOnceValue = sync.OnceValue(s.newWidgetWin)
}

func (s *shutdownTab) Key() string {
	return "scheduled"
}

func (s *shutdownTab) MenuItem(c *ui.Context) ui.Element {
	return ui.Button(c, text("定时关机", "Scheduled"))
}

func (s *shutdownTab) trayMemu() *mygo.MenuItem {
	return &mygo.MenuItem{
		ID:     s.Key(),
		Label:  text("定时关机", "Scheduled"),
		Icon:   asset.PowerIcon,
		Hidden: true,
		Click: func(item *mygo.MenuItem, _ *mygo.Window) {
			s.showMain()
		},
	}
}

func (s *shutdownTab) showMain() {
	appInstance.switchTab(s.Key())
	win.Show()
}

func (s *shutdownTab) View(c *ui.Context) {
	ui.Text(c, text("定时关机", "Scheduled Shutdown")).TextAlign(ui.Center).FontSize(18)

	// ui.Row(c).Padding(10).Gap(12).Children(func() {
	// 	ui.Column(c).Grow(2).Gap(4).Children(func() {
	// 		ui.Text(c, text("启用开关", "Enable")).Bold()
	// 	})
	// 	ui.Column(c).Grow(8).Children(func() {
	// 		ui.Switch(c, &sc.Enabled) // 界面上不可修改
	// 	})
	// })

	if s.shutdownTime.Before(time.Now()) {
		s.shutdownTime = time.Time{}
	}

	if s.shutdownTime.IsZero() {
		s.shutdownTime = time.Now().Add(time.Hour)
	}

	ui.Row(c).Padding(10).Gap(12).Children(func() {
		ui.Column(c).Grow(2).Gap(4).Children(func() {
			ui.Text(c, text("关机时间", "Shutdown time")).Bold()
		})
		ui.Row(c).Grow(8).Children(func() {
			disabled := s.timer != nil
			ui.DateInput(c, &s.shutdownTime).MarginRight(10).Disabled(disabled)
			ui.TimeInput(c, &s.shutdownTime).Disabled(disabled)
		})
	})

	{
		dur := time.Until(s.shutdownTime)
		c.After(time.Second)
		ui.Row(c).Padding(10).Gap(12).Children(func() {
			ui.Column(c).Grow(2).Gap(4).Children(func() {
				ui.Text(c, text("倒计时", "Countdown")).Bold()
			})
			ui.Row(c).Grow(8).Children(func() {
				ui.Text(c, helper.DurationString(dur)).TextColor(ui.Hex("#f07b72")).MarginRight(30)

				if s.timer != nil {
					ui.Text(c, text("已启动", "Startted")).Bold().TextColor(ui.Hex("#538c5c"))
				} else {
					ui.Text(c, text("未启动", "Waitting")).Bold().TextColor(ui.Hex("#bda556"))
				}
			})
		})
	}

	ui.Row(c).Padding(10).Gap(12).Children(func() {
		ui.Column(c).Grow(2).Gap(4).Children(func() {
			ui.Text(c, text("提前提醒", "Reminder")).Bold()
		})
		ui.Row(c).Grow(8).Children(func() {
			// todo：平铺在一行
			ui.Text(c, text("提前", "Remind me")).MarginRight(10)
			ui.NumberInput(c, &s.remind, 0, 60, 1).Width(120).Disabled(s.timer != nil)
			ui.Text(c, text("分钟", "minutes")).MarginLeft(10)
		})
	})

	ui.Row(c).Justify(ui.SpaceAround).Gap(12).Children(func() {
		if ui.PrimaryButton(c, text("启动", "Start")).Disabled(s.timer != nil).Clicked() {
			s.startTimer()
			s.updateTrayMenu()

			s.togWidgetWin(true)
		}

		if ui.Button(c, text("停止", "Stop")).Disabled(s.timer == nil).Clicked() {
			s.stopTimer()
			s.updateTrayMenu()
			s.togWidgetWin(false)
		}

		if ui.Button(c, text("重置", "Reset")).Clicked() {
			s.stopTimer()
			s.remind = 5
			s.shutdownTime = time.Now().Add(time.Hour)
			s.updateTrayMenu()

			s.togWidgetWin(false)
		}

		if ui.Button(c, text("倒计时部件", "Widget")).Disabled(s.timer == nil).Clicked() {
			w := s.widgetOnceValue()
			if w.IsVisible() {
				w.Hide()
			} else {
				w.Show()
			}
		}
	})

	ui.Column(c).MarginTop(20).Padding(10).Gap(12).Children(func() {
		const textZh = `系统 或 Deskbot 重启后，此功能需要重新设置。`
		const textEn = `After the system or Deskbot restarts, this feature must be configured again.`
		ui.Text(c, text(textZh, textEn))
	})
}

func (s *shutdownTab) startTimer() {
	s.stopTimer()
	dur := time.Until(s.shutdownTime)
	if dur <= 0 {
		return
	}
	s.timer = time.AfterFunc(dur, func() {
		s.showNotify()
		err := xpower.Shutdown()
		xlog.Info(context.Background(), "call Shutdown", xlog.Err("error", err))
	})

	s.trayTicker = time.NewTicker(time.Second)

	var remindTimer *time.Timer
	var remindTk <-chan time.Time
	if s.remind > 0 {
		next := dur - time.Duration(s.remind)*time.Minute
		next = max(next, time.Second)
		remindTimer = time.NewTimer(next)
		remindTk = remindTimer.C
	}

	go safely.RunVoid(func() {
		if remindTimer != nil {
			defer remindTimer.Stop()
		}
		for {
			select {
			case <-s.trayTicker.C:
				s.updateTrayMenu()
			case <-remindTk:
				s.showNotify()
			}
		}
	})
}

func (s *shutdownTab) stopTimer() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.trayTicker != nil {
		s.trayTicker.Stop()
		s.trayTicker = nil
	}
}

func (s *shutdownTab) updateTrayMenu() {
	mygo.RunOnMain(func() {
		m := trayMenu.ItemByID(s.Key())
		if s.timer == nil {
			m.SetLabel(text("定时关机", "Scheduled Shutdown"))
			m.Hidden = true
		} else {
			dur := time.Until(s.shutdownTime)
			m.Hidden = false
			txt := helper.DurationString(dur)
			m.SetLabel(text("关机:"+txt, "Shutdown: "+txt))
			m.SetBadge(s.shutdownTime.Format("15:04:05"))
		}
	})
}

func (s *shutdownTab) togWidgetWin(show bool) {
	w := s.widgetOnceValue()
	if show {
		w.Show()
	} else {
		w.Hide()
	}
}

func (s *shutdownTab) newWidgetWin() *mygo.Window {
	display := mygo.Screen.PrimaryDisplay()
	area := display.WorkArea
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "定时关机",
		Width:           140,
		Height:          100,
		X:               area.Width - 220,
		Y:               40,
		StateKey:        "shutdown-widget",
		SkipTaskbar:     true,
		AlwaysOnTop:     true,
		Transparent:     true,
		Opacity:         0.95,
		DisableMaximize: true,
		DisableShadow:   true,
		DisableResize:   true,
		DisableMinimize: true,
		DisableClose:    true,
		Content:         ui.View(s.widgetView),
	})
	return win
}

func (s *shutdownTab) widgetView(c *ui.Context) {
	c.After(time.Second)
	ui.Column(c).AlignItems(ui.Center).Padding(10).Children(func() {
		ui.Text(c, s.shutdownTime.Format("15:04:05")).FontSize(16).TextColor(ui.Hex("#f07b72"))
		dur := time.Until(s.shutdownTime)
		ui.Text(c, helper.DurationString(dur)).FontSize(20)
	}).OnClick(func() {
		s.showMain()
	})
}

func (s *shutdownTab) showNotify() {
	dur := time.Until(s.shutdownTime)
	n := mygo.NewNotification(mygo.NotificationOptions{
		Title: text("定时关机提醒", "Shutdown"),
		Body:  text("倒计时", "Countdown") + ":" + helper.DurationString(dur),
	})
	n.OnClick(func() {
		s.showMain()
	})
	n.Show()
}
