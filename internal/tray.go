package internal

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
)

//go:embed asset/x.svg
var xSvg []byte

var trayMenu *mygo.Menu

func createTray(icon []byte) *mygo.Tray {
	var items []*mygo.MenuItem
	items = append(items,
		&mygo.MenuItem{
			Label: text("主界面", "Main View"),
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				win.Show()
			},
		},
		shutdownTabInstance.trayMemu(),
	)

	if runner := launchConfig.view(); runner != nil {
		items = append(items, runner)
	}

	items = append(items, &mygo.MenuItem{
		Label: text("退出", "Exit"),
		Role:  mygo.RoleQuit,
		Icon:  svgIcon(xSvg),
	})

	trayMenu = mygo.NewMenu(items)
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:           icon,
		IconIsTemplate: false, // macOS tints it to match the menu bar
		ToolTip:        "Notes",
		Menu:           trayMenu,
	})
	if err != nil {
		log.Println("tray:", err)
	}
	return tray
}
