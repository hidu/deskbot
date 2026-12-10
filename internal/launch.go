package internal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/xanygo/anygo/xcfg"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xmap"
	"github.com/xanygo/anygo/xtime"
)

var launchConfig = &launchConfigFile{}

func loadRunnerConfig() {
	err := xcfg.Parse("launch", &launchConfig)
	if err != nil {
		xlog.Warn(context.Background(), "load launch config failed", xlog.Err("error", err))
	} else {
		xlog.Info(context.Background(), "load launch config success", xlog.Int("items", len(launchConfig.Items)))
	}
	launchConfig.init()
}

type launchConfigFile struct {
	Home  string             `yaml:"Home"`
	Shell []string           `yaml:"Shell"` // 启动器，配置 /bin/sh -c 或者 cmd.exe /C
	Items []launchItemConfig `yaml:"Items"`
}

func (tc *launchConfigFile) init() {
	for i, item := range launchConfig.Items {
		item.id = fmt.Sprintf("item_%d", i)
		item.Home = item.mergeHome(tc.Home)
		launchConfig.Items[i] = item
	}
}

func (tc *launchConfigFile) view() *mygo.MenuItem {
	sub := tc.submenu()
	if len(sub) == 0 {
		return nil
	}
	menu := &mygo.MenuItem{
		Label:   text("启动器", "Launcher"),
		Submenu: sub,
		Icon:    runnerIcon,
	}
	return menu
}

func (tc *launchConfigFile) submenu() []*mygo.MenuItem {
	groups := make(map[string][]*mygo.MenuItem)
	var groupNames []string
	for _, item := range tc.Items {
		if !item.isEnable() {
			continue
		}
		menu := item.menuItem()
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
			name = text("默认", "default")
		}
		menu := &mygo.MenuItem{
			Label:   name,
			Submenu: groups[name],
		}
		menus = append(menus, menu)
	}
	return menus
}

type launchItemConfig struct {
	id string

	Group string `yaml:"Group"`

	// 标题
	Name string `yaml:"Name"`

	// 状态是否正常，默认为u true
	Enable *bool `yaml:"Enable"`

	// 当前条目的根目录，启动 tray 后，启动此 app 时使用此为 HOME 目录
	Home string `yaml:"Home"`

	// 启动命令，必填，如 "./bin/aimux.exe"、"docker compose up"
	Start string `yaml:"Start"`

	// tray 启动前执行的命令列表
	Before []string `yaml:"Before"`

	// tray 启动时需要删除的文件列表
	Cleanup []string `yaml:"Cleanup"`

	// 停止命令，可选
	Stop string `yaml:"Stop"`

	// 是否自动启动，默认 false
	AutoStart bool `yaml:"AutoStart"`

	// 浏览器访问地址
	Web string `yaml:"Web"`

	// 是否自动在浏览器打开
	AutoOpen bool `yaml:"AutoOpen"`

	// 是否启用进程保活，进程退出后自动重启,默认 true
	KeepAlive *bool `yaml:"KeepAlive"`

	// 最大存活时长（秒），0 表示不限制
	MaxLifetime xtime.Duration `yaml:"MaxLifetime"`

	// 打开 URI 列表
	Links []launchLink `yaml:"Links"`
}

func (ti launchItemConfig) mergeHome(parent string) string {
	if parent == "" || filepath.IsAbs(ti.Home) {
		return ti.Home
	}

	return filepath.Join(parent, ti.Home)
}

func (ti launchItemConfig) isEnable() bool {
	return ti.Enable == nil || *ti.Enable
}

func (ti launchItemConfig) isKeepAlive() bool {
	return ti.KeepAlive == nil || *ti.KeepAlive
}

func (ti launchItemConfig) menuItem() *mygo.MenuItem {
	if !ti.isEnable() {
		return nil
	}
	item := &mygo.MenuItem{
		ID:      ti.id,
		Label:   ti.Name,
		Type:    mygo.MenuItemSubmenu,
		Icon:    redIcon,
		Submenu: ti.sub(),
	}
	return item
}

const (
	opBrowser = "_browser"
	opStart   = "_start"
	opStop    = "_stop"
	opRestart = "_restart"
)

func (ti launchItemConfig) sub() []*mygo.MenuItem {
	items := []*mygo.MenuItem{
		{
			Label: ti.Name,
		},
		mygo.Separator(),
	}
	if ti.Web != "" {
		items = append(items, &mygo.MenuItem{
			ID:    ti.id + opBrowser,
			Label: text("浏览器", "Browser"),
			Icon:  browserIcon,
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				openURL(ti.Web)
			},
		})
	}

	if ti.Home != "" {
		items = append(items, &mygo.MenuItem{
			ID:    ti.id + "_explore",
			Label: text("目录", "Explore"),
			Icon:  folderIcon,
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				openDir(ti.Home)
			},
		})
	}

	if ti.Start != "" {
		itemsOp := []*mygo.MenuItem{
			{
				ID:    ti.id + opStart,
				Label: text("启动", "Start"),
				Icon:  startIcon,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					launcherInstance.start(ti)
				},
			},
			{
				ID:    ti.id + opStop,
				Label: text("停止", "Stop"),
				Icon:  stopIcon,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					launcherInstance.stop(ti)
				},
				Disabled: true,
			},

			{
				ID:       ti.id + opRestart,
				Label:    text("重启", "Restart"),
				Icon:     reStartIcon,
				Disabled: true,
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					launcherInstance.reStart(ti)
				},
			},
		}
		items = append(items, itemsOp...)
	}
	var si []*mygo.MenuItem
	for _, z := range ti.Links {
		if m := z.menuItem(); m != nil {
			si = append(si, m)
		}
	}
	if len(si) > 0 {
		items = append(items, mygo.Separator())
		items = append(items, si...)
	}
	return items
}

func (ti launchItemConfig) onUI(suf string, fn func(m *mygo.MenuItem)) {
	if trayMenu == nil {
		return
	}
	item := trayMenu.ItemByID(ti.id + suf)
	if item == nil {
		return
	}
	fn(item)
}

func (ti launchItemConfig) uiMenuError() {
	ti.onUI("", func(m *mygo.MenuItem) {
		m.SetIcon(alertIcon)
	})
	ti.uiMenuStatus(false)
}

func (ti launchItemConfig) uiMenuStatus(running bool) {
	if running {
		ti.onUI("", func(m *mygo.MenuItem) {
			m.SetIcon(greenIcon)
		})
		ti.onUI(opStart, func(m *mygo.MenuItem) {
			m.SetEnabled(false)
		})
		ti.onUI(opStop, func(m *mygo.MenuItem) {
			m.SetEnabled(true)
		})
		ti.onUI(opRestart, func(m *mygo.MenuItem) {
			m.SetEnabled(true)
		})
		return
	}

	ti.onUI("", func(m *mygo.MenuItem) {
		m.SetIcon(redIcon)
	})
	ti.onUI(opStart, func(m *mygo.MenuItem) {
		m.SetEnabled(true)
	})
	ti.onUI(opStop, func(m *mygo.MenuItem) {
		m.SetEnabled(false)
	})
	ti.onUI(opRestart, func(m *mygo.MenuItem) {
		m.SetEnabled(false)
	})
}

type launchLink struct {
	Name string `yaml:"Name"`
	URL  string `yaml:"URL"`
}

func (l launchLink) menuItem() *mygo.MenuItem {
	if l.URL == "" {
		return nil
	}
	mi := &mygo.MenuItem{
		Label: l.Name,
		Icon:  browserIcon,
		Click: func(item *mygo.MenuItem, win *mygo.Window) {
			openURL(l.URL)
		},
	}
	return mi
}

var launcherInstance = &launcher{}

type launcher struct {
	ctx     context.Context
	process xmap.Sync[string, *os.Process]
	stopped xmap.Sync[string, bool]
}

func (r *launcher) Context() context.Context {
	return r.ctx
}

func (r *launcher) run() {
	for _, item := range launchConfig.Items {
		if !item.isEnable() {
			continue
		}
		if item.AutoStart && item.Start != "" {
			r.reStart(item)
		}
	}
}

func (r *launcher) start(item launchItemConfig) {
	ctx := xlog.ForkMetaContext(r.Context())
	ctx = xlog.NewContext(ctx)

	xlog.AddMetaAttr(ctx,
		xlog.String("action", "launch"),
		xlog.String("name", item.Name),
		xlog.String("start", item.Start),
	)

	xlog.Info(ctx, "starting...")

	doStart := func(ctx context.Context) {
		xlog.Info(ctx, "process starting...")

		if item.MaxLifetime > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, item.MaxLifetime.Duration())
			defer cancel()
		}

		cmd, err := parseCommand(ctx, item.Start)
		if err != nil {
			item.uiMenuError()
			xlog.Warn(ctx, "invalid command", xlog.Err("error", err))
			return
		}
		cmd.Dir = item.Home
		xlog.AddAttr(ctx, xlog.String("cmd", cmd.String()))

		item.uiMenuStatus(true)

		if err := cmd.Start(); err != nil {
			xlog.Warn(ctx, "start failed", xlog.Err("error", err))
			item.uiMenuError()
			return
		}
		process := cmd.Process
		xlog.AddAttr(ctx, xlog.Int("pid", process.Pid))
		xlog.Info(ctx, "process startted")
		old, loaded := r.process.LoadOrStore(item.id, process)

		if loaded && old != nil {
			old.Kill()
		}

		if err := cmd.Wait(); err != nil {
			xlog.Warn(ctx, "wait error", xlog.Err("error", err))
			item.uiMenuError()
		}

		item.uiMenuStatus(false)
		xlog.Info(ctx, "process stopped", xlog.Int("exit", cmd.ProcessState.ExitCode()))
	}

	go func() {
		defer func() {
			xlog.Info(ctx, "for loop stopped")
		}()
		for i := 0; ; i++ {
			xlog.AddAttr(ctx, xlog.Int("loop", i))

			s := time.Now()
			doStart(ctx)
			if !item.isKeepAlive() {
				return
			}
			if _, ok := r.stopped.Load(item.id); ok {
				return
			}
			if time.Since(s) < time.Second {
				xtime.Sleep(ctx, time.Second)
			}
		}
	}()
}

func (r *launcher) stop(item launchItemConfig) {
	r.stopped.Store(item.id, true)
	process, loaded := r.process.LoadAndDelete(item.id)
	if loaded && process != nil {
		err := process.Kill()
		xlog.Info(r.Context(), "call stop", xlog.Err("error", err),
			xlog.String("runner-name", item.Name),
			xlog.Int("pid", process.Pid),
		)
	} else {
		xlog.Info(r.Context(), "call stop without process",
			xlog.String("runner-name", item.Name),
		)
	}
	r.callStop(item)

	item.uiMenuStatus(false)
}

func (r *launcher) callStop(item launchItemConfig) {
	if item.Stop == "" {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	cmd, err := parseCommand(ctx, item.Stop)
	if err != nil {
		xlog.Warn(ctx, "create stop Command error", xlog.Err("error", err),
			xlog.String("runner-name", item.Name),
		)
		item.uiMenuError()
		return
	}
	cmd.Dir = item.Home
	err = cmd.Run()
	xlog.Warn(ctx, "call stop Command", xlog.Err("error", err),
		xlog.String("runner-name", item.Name),
	)
}

func (r *launcher) reStart(item launchItemConfig) {
	r.stop(item)
	r.start(item)
}

func (r *launcher) stopAll() {
	xlog.Info(r.Context(), "stop all")
	var wg sync.WaitGroup
	for _, item := range launchConfig.Items {
		wg.Go(func() {
			r.stop(item)
		})
	}
	wg.Wait()
}
