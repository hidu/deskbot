package internal

import (
	"context"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xanygo/anygo/xlog"
)

var _ Tab = (*configTab)(nil)

func newConfigTab() *configTab {
	return &configTab{
		hotKey: "Shift+Alt+C",
	}
}

type configTab struct {
	hotKey      string // 全局热键
	hotkeyDraft string // 全局热键，临时
}

// Init implements [Tab].
func (ct *configTab) Init() {
	ct.registerHotKey()
}

func (ct *configTab) Key() string {
	return "config"
}

func (*configTab) MenuItem(c *ui.Context) ui.Element {
	return ui.Button(c, text("配置", "config"))
}

func (ct *configTab) View(c *ui.Context) {
	ui.Text(c, text("配置", "config")).TextAlign(ui.Center).FontSize(18)

	ui.Row(c).Gap(8).Children(func() {
		ac := mygo.App.OpenAtLogin()
		label1 := text("开机时自动启动", "Launch at startup")
		ui.Checkbox(c, &ac, label1).OnChange(func() {
			err := mygo.App.SetOpenAtLogin(ac)
			log.Println("ac=", ac, "err=", err)
		})
	})
	ui.Row(c).Gap(8).PaddingTop(10).Children(func() {
		ui.Text(c, text("全局热键", "Hot Key"))
		ui.Row(c).Grow(8).Gap(8).Children(func() {
			ui.TextInput(c, &ct.hotKey).OnChange(func() {
				ct.registerHotKey()
			})
			// hotkey := ui.NewSignal(ui.KeyShortcut{})
			// ui.ShortcutRecorder(hotkey).
			// 	Label(text("全局热键", "Hot Key"))
		})
	})
}

func (ct *configTab) registerHotKey() {
	log.Println("hotkey=", ct.hotKey)
	if ct.hotKey == "" {
		return
	}
	err := mygo.GlobalShortcut.Register(ct.hotKey, func() {
		xlog.Info(context.Background(), "Global shortcut triggered")
		win.Show()
	})
	if err != nil {
		xlog.Warn(context.Background(), "register GlobalShortcut failed", xlog.Err("error", err))
	} else {
		xlog.Info(context.Background(), "register GlobalShortcut success")
	}
}
