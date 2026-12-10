package internal

import (
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xanygo/anygo/xcfg"
	"github.com/xanygo/anygo/xenc"
	"go.yaml.in/yaml/v4"
)

func init() {
	xcfg.MustWithDecoder(".yml", xenc.UnmarshalFunc(yaml.Unmarshal))
	xcfg.MustWithDecoder(".yaml", xenc.UnmarshalFunc(yaml.Unmarshal))
}

type app struct {
	panel string
}

func (a *app) view(c *ui.Context) {
	ui.Row(c).Fill().AlignItems(ui.Stretch).Padding(5).Gap(12).Children(func() {
		ui.Column(c).Grow(2).Background(ui.Hex("#f1f3f9")).Radius(11).
			Border(1, ui.RGBA(0, 0, 0, .04)).Padding(6).Gap(5).Children(func() {
			a.left(c)
		})

		ui.Column(c).Grow(8).Padding(8).Children(func() {
			a.right(c)
		})
	})
}

func (a *app) left(c *ui.Context) {
	ui.Button(c, text("配置", "config")).OnClick(func() {
		a.panel = "config"
	})
	ui.Button(c, text("日志", "Logger")).OnClick(func() {
		a.panel = "logger"
	})
}

func (a *app) right(c *ui.Context) {
	switch a.panel {
	case "config", "":
		a.rightConfig(c)
	case "logger":
		a.rightLogPanel(c)
	}
}

func (a *app) rightConfig(c *ui.Context) {
	ui.Text(c, text("配置", "config")).TextAlign(ui.Center).FontSize(18)

	ac := mygo.App.OpenAtLogin()
	label1 := text("开机时自动启动", "Launch at startup")
	ui.Checkbox(c, &ac, label1).OnChange(func() {
		err := mygo.App.SetOpenAtLogin(ac)
		log.Println("ac=", ac, "err=", err)
	})
}
func (a *app) rightLogPanel(c *ui.Context) {
	ui.Text(c, text("日志", "Logger")).TextAlign(ui.Center).FontSize(18)
	str := memoryLogWriter.String()
	ui.TextArea(c, &str).FillHeight()
}

func newAppWin() *mygo.Window {
	a := &app{}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:     "Deskbot",
		Width:     800,
		Height:    600,
		MinWidth:  600,
		MinHeight: 400,
		Hidden:    true,
		// Opens where the user left it last time.
		StateKey: "main",
		// The window shows the interface MyGo draws, not a web page.
		Content: ui.View(a.view),
	})
	return win
}

func isChinese() bool {
	return strings.HasPrefix(mygo.App.Locale(), "zh-")
}

func text(zh, en string) string {
	if isChinese() {
		return zh
	}
	return en
}
