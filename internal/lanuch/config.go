package lanuch

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sync/atomic"

	"github.com/xanygo/anygo/xcfg"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xtime"
)

var globalItems []ItemConfig

func LoadConfig() {
	cf := &ConfigFile{}
	err := xcfg.Parse("launch", cf)
	if err != nil {
		xlog.Warn(context.Background(), "load launch config failed", xlog.Err("error", err))
	} else {
		xlog.Info(context.Background(), "load launch config success", xlog.Int("items", len(cf.Items)))
	}
	cf.init()
	globalItems = slices.Clone(cf.Items)
}

type ConfigFile struct {
	Home  string       `yaml:"Home"`
	Shell []string     `yaml:"Shell"` // 启动器，配置 /bin/sh -c 或者 cmd.exe /C
	Items []ItemConfig `yaml:"Items"`
}

var uniqID atomic.Int64

func (tc *ConfigFile) init() {
	for i, item := range tc.Items {
		item.uniqID = fmt.Sprintf("item_%d", uniqID.Add(1))
		item.Home = item.mergeHome(tc.Home)
		if len(tc.Shell) != 0 && len(item.Shell) == 0 {
			item.Shell = slices.Clone(tc.Shell)
		}
		tc.Items[i] = item
	}
}

type ItemConfig struct {
	uniqID string // 菜单ID 等需要唯一标志的地方

	Shell []string `yaml:"Shell"`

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
	Links []LinkConfig `yaml:"Links"`
}

func (ti ItemConfig) mergeHome(parent string) string {
	if parent == "" || filepath.IsAbs(ti.Home) {
		return ti.Home
	}

	return filepath.Join(parent, ti.Home)
}

func (ti ItemConfig) isEnable() bool {
	return ti.Enable == nil || *ti.Enable
}

func (ti ItemConfig) isKeepAlive() bool {
	return ti.KeepAlive == nil || *ti.KeepAlive
}

type LinkConfig struct {
	Name    string   `yaml:"Name"`
	URL     string   `yaml:"URL"`
	Shell   []string `yaml:"Shell"`
	Command string   `yaml:"Command"`
}
