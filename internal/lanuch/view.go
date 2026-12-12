package lanuch

import (
	"context"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/xanygo/deskbot/internal/asset"
	"github.com/xanygo/deskbot/internal/helper"
)

func MainMenu() *mygo.MenuItem {
	sub := subMenuItems(globalItems)
	switch len(sub) {
	case 0:
		return nil
	case 1:
		return sub[0]
	default:
		// pass
	}
	menu := &mygo.MenuItem{
		Label:   helper.Text("启动器", "Launcher"),
		Icon:    asset.LauncherIcon,
		Submenu: sub,
	}
	return menu
}

var trayMenu *mygo.Menu

func SetTrayMenu(m *mygo.Menu) {
	trayMenu = m
}

func subMenuItems(items []ItemConfig) []*mygo.MenuItem {
	return menuItems(items)
}

func menuItems(items []ItemConfig) []*mygo.MenuItem {
	groups := make(map[string][]*mygo.MenuItem)
	var groupNames []string
	for _, item := range items {
		if !item.isEnable() {
			continue
		}
		v := &view{
			cfg: item,
		}
		menu := v.menuItem()
		if menu != nil {
			if _, has := groups[item.Group]; !has {
				groupNames = append(groupNames, item.Group)
			}
			groups[item.Group] = append(groups[item.Group], menu)
		}
	}
	switch len(groups) {
	case 0:
		return nil
	case 1:
		for _, items := range groups {
			return items
		}
	}

	menus := make([]*mygo.MenuItem, 0, len(groupNames))
	for _, name := range groupNames {
		if name == "" {
			name = helper.Text("默认", "default")
		}
		menu := &mygo.MenuItem{
			Label:   name,
			Submenu: groups[name],
		}
		menus = append(menus, menu)
	}
	return menus
}

type view struct {
	cfg ItemConfig
}

func (v view) menuItem() *mygo.MenuItem {
	if !v.cfg.isEnable() {
		return nil
	}
	item := &mygo.MenuItem{
		ID:      v.cfg.uniqID,
		Label:   v.cfg.Name,
		Type:    mygo.MenuItemSubmenu,
		Icon:    asset.PointRedIcon,
		Submenu: v.sub(),
	}
	return item
}

const (
	opBrowser = "_browser"
	opStart   = "_start"
	opStop    = "_stop"
	opRestart = "_restart"
)

func (v view) sub() []*mygo.MenuItem {
	ti := v.cfg
	items := []*mygo.MenuItem{
		{
			Label: ti.Name,
		},
		mygo.Separator(),
	}
	if v.cfg.Web != "" {
		items = append(items, &mygo.MenuItem{
			ID:    ti.uniqID + opBrowser,
			Label: helper.Text("浏览器", "Browser"),
			Icon:  asset.BrowserIcon,
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				helper.OpenURL(ti.Web)
			},
		})
	}

	if ti.Home != "" {
		items = append(items, &mygo.MenuItem{
			ID:    ti.uniqID + "_explore",
			Label: helper.Text("目录", "Explore"),
			Icon:  asset.FolderIcon,
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				helper.OpenDir(ti.Home)
			},
		})
	}

	if ti.Start != "" {
		itemsOp := []*mygo.MenuItem{
			{
				ID:    ti.uniqID + opStart,
				Label: helper.Text("启动", "Start"),
				Icon:  asset.StartIcon,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					instance.start(ti)
				},
			},
			{
				ID:    ti.uniqID + opStop,
				Label: helper.Text("停止", "Stop"),
				Icon:  asset.StopIcon,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					instance.stop(ti)
				},
				Disabled: true,
			},

			{
				ID:       ti.uniqID + opRestart,
				Label:    helper.Text("重启", "Restart"),
				Icon:     asset.RefreshIcon,
				Disabled: true,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					instance.restart(ti)
				},
			},
		}
		items = append(items, itemsOp...)
	}
	var si []*mygo.MenuItem
	for _, z := range ti.Links {
		if m := linkMenuItem(z); m != nil {
			si = append(si, m)
		}
	}
	if len(si) > 0 {
		items = append(items, mygo.Separator())
		items = append(items, si...)
	}
	return items
}

func (v view) onUI(suf string, fn func(m *mygo.MenuItem)) {
	if trayMenu == nil {
		return
	}
	item := trayMenu.ItemByID(v.cfg.uniqID + suf)
	if item == nil {
		return
	}
	fn(item)
}

func (v view) uiMenuError() {
	v.onUI("", func(m *mygo.MenuItem) {
		m.SetIcon(asset.AlertIcon)
	})
	v.updateMenuStatus(false)
}

func (v view) updateMenuStatus(running bool) {
	if running {
		v.onUI("", func(m *mygo.MenuItem) {
			m.SetIcon(asset.PointGreenIcon)
		})
		v.onUI(opStart, func(m *mygo.MenuItem) {
			m.SetEnabled(false)
		})
		v.onUI(opStop, func(m *mygo.MenuItem) {
			m.SetEnabled(true)
		})
		v.onUI(opRestart, func(m *mygo.MenuItem) {
			m.SetEnabled(true)
		})
		return
	}

	v.onUI("", func(m *mygo.MenuItem) {
		m.SetIcon(asset.PointRedIcon)
	})
	v.onUI(opStart, func(m *mygo.MenuItem) {
		m.SetEnabled(true)
	})
	v.onUI(opStop, func(m *mygo.MenuItem) {
		m.SetEnabled(false)
	})
	v.onUI(opRestart, func(m *mygo.MenuItem) {
		m.SetEnabled(false)
	})
}

func linkMenuItem(l LinkConfig) *mygo.MenuItem {
	if l.URL == "" && l.Command == "" {
		return nil
	}
	mi := &mygo.MenuItem{
		Label: l.Name,
		Icon:  asset.BrowserIcon,
	}
	if l.URL != "" {
		mi.Icon = asset.BrowserIcon
		mi.Click = func(item *mygo.MenuItem, win *mygo.Window) {
			helper.OpenURL(l.URL)
		}
	} else if l.Command != "" {
		mi.Click = func(item *mygo.MenuItem, win *mygo.Window) {
			cmd, err := helper.ParseCommand(context.Background(), l.Shell, l.Command)
			if err != nil {
				msg := fmt.Sprintf("Command=%q, error=%v", l.Command, err)
				helper.Notify(l.Name, msg)
				return
			}
			err = cmd.Run()
			if err != nil {
				msg := fmt.Sprintf("Command=%q, error=%v", l.Command, err)
				helper.Notify(l.Name, msg)
			} else {
				helper.Notify(l.Name, helper.Text("运行完成", "Done"))
			}
		}
	}
	return mi
}
