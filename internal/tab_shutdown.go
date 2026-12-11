package internal

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xsys/xpower"
)

var _ Tab = (*shutdownTab)(nil)

type shutdownTab struct {
	timer *time.Timer

	shutdownTime time.Time // 关机时间
	remind       float64   // 提前提醒的时长,分钟
}

func (s *shutdownTab) Init() {
	s.remind = 5
}

func (s *shutdownTab) Key() string {
	return "scheduled"
}

func (s *shutdownTab) MenuItem(c *ui.Context) ui.Element {
	return ui.Button(c, text("定时关机", "Scheduled"))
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
				ui.Text(c, durationString(dur)).TextColor(ui.Hex("#f07b72")).MarginRight(30)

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
		}

		if ui.Button(c, text("停止", "Stop")).Disabled(s.timer == nil).Clicked() {
			s.stopTimer()
		}

		if ui.Button(c, text("重置", "Reset")).Clicked() {
			s.stopTimer()
			s.remind = 5
			s.shutdownTime = time.Now().Add(time.Hour)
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
		err := xpower.Shutdown()
		xlog.Info(context.Background(), "call Shutdown", xlog.Err("error", err))
	})
}

func (s *shutdownTab) stopTimer() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}
