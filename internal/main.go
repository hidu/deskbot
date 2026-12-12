package internal

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/xanygo/anygo/xattr"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xslice"
	"github.com/xanygo/deskbot/internal/helper"
	"github.com/xanygo/deskbot/internal/lanuch"
)

var win *mygo.Window

func Start(ctx context.Context, icon []byte) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mygo.App.SetLanguages("zh-Hans", "en")
	lanuch.LoadConfig()

	go lanuch.Run(ctx)

	var quitting bool
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		quitting = true
	})
	mygo.App.OnQuitCanceled(func() {
		quitting = false
	})

	mygo.App.WhenReady(func() {
		tray := createTray(icon)
		tray.OnClick(func() {
			tray.PopUpMenu()
		})
		win = newAppWin()
		win.OnClose(func(e *mygo.CloseEvent) {
			if quitting {
				return
			}
			e.PreventDefault()
			win.Hide()
		})
	})
	defer lanuch.Stop()

	return mygo.App.Run()
}

var memoryLogWriter = xslice.NewSyncRingWriter(200)

func Setup(ctx context.Context) {
	opt := xlog.FileLoggerOpt{
		Cfg: &xlog.FileConfig{
			FileName: filepath.Join(xattr.LogDir(), "deskbot.log"),
			ExtRule:  "1day",
			MaxFiles: 2,
		},
	}
	lg := opt.MustNewLogger()
	xlog.SetAllDefaultLogger(xlog.MultiLogger(lg, xlog.NewSimple(memoryLogWriter)))

	ep, err := os.Executable()
	xlog.Info(ctx, "os.Executable", xlog.String("exe", ep), xlog.Err("error", err))
	if err == nil {
		if !strings.Contains(ep, filepath.Join(".mygo", "dev")) {
			dir := filepath.Dir(ep)
			xattr.Init(xattr.AppName(), dir)
			err = os.Chdir(dir)
			xlog.Info(ctx, "os.Chdir", xlog.Err("error", err))
		}
	}
}

func text(zh, en string) string {
	return helper.Text(zh, en)
}
