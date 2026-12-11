package internal

import (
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

type Tab interface {
	Key() string
	Init()
	MenuItem(c *ui.Context) ui.Element
	View(c *ui.Context)
}

type app struct {
	panel   string
	tabKeys []string
	tabs    map[string]Tab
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

func (a *app) switchTab(key string) {
	mygo.RunOnMain(func() {
		a.panel = key
	})
}

func (a *app) left(c *ui.Context) {
	for _, key := range a.tabKeys {
		a.tabs[key].MenuItem(c).OnClick(func() {
			a.panel = key
		})
	}
}

func (a *app) right(c *ui.Context) {
	a.tabs[a.panel].View(c)
}

func (a *app) registerTab(tab Tab) {
	if a.panel == "" {
		a.panel = tab.Key()
	}
	a.tabKeys = append(a.tabKeys, tab.Key())
	if a.tabs == nil {
		a.tabs = make(map[string]Tab)
	}
	a.tabs[tab.Key()] = tab
	tab.Init()
}

var appInstance = &app{}

func newAppWin() *mygo.Window {
	a := appInstance
	a.registerTab(newConfigTab())
	a.registerTab(shutdownTabInstance)
	a.registerTab(&loggerTab{})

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
