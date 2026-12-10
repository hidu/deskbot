package automation

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"
	"github.com/xanygo/anygo/safely"
	"github.com/xanygo/deskbot/internal/zaudio"
)

var botID atomic.Int64

func NewAutomation() *Automation {
	id := botID.Add(1)
	logPrefix := fmt.Sprintf("[Bot][%d] ", id)
	bot := &Automation{
		KB:       &Keyboard{},
		shotDir:  "shots",
		minScore: 0.7,
		logger:   log.New(os.Stderr, logPrefix, log.LstdFlags),
		player:   &zaudio.Player{},
	}
	return bot
}

type Automation struct {
	home     string
	shotDir  string
	minScore float32
	KB       *Keyboard
	logger   *log.Logger
	player   *zaudio.Player
}

func (r *Automation) Screen(id int) *Screen {
	return &Screen{id: id, rt: r}
}

func (r *Automation) SetHomeDir(dir string) {
	r.home = dir
}

func (r *Automation) SetShotDir(dir string) {
	r.shotDir = dir
}

func (r *Automation) SetMinScore(score float32) {
	if score > 0 {
		r.minScore = score
	}
}

func (r *Automation) Sleep(t int) {
	time.Sleep(time.Duration(t) * time.Millisecond)
}

func (r *Automation) Log(v ...any) {
	r.logger.Println(v...)
}
func (r *Automation) LogF(format string, v ...any) {
	r.logger.Printf(format, v...)
}

func (r *Automation) WantCost(t int) *wantCost {
	return newWantCost(t)
}

func (r *Automation) PlayAudio(name string, seconds int) {
	r.LogF("start PlayAudio %q, seconds=%d", name, seconds)
	start := time.Now()
	if !zaudio.IsInner(name) {
		name = r.getWorkPath(name)
	}
	err := r.player.PlayFile(context.Background(), name, time.Duration(seconds)*time.Second)
	cost := time.Since(start)
	r.LogF("PlayAudio %q, seconds=%d, cost=%s, err=%v", name, seconds, cost.String(), err)
}

func (r *Automation) GoPlayAudio(name string, seconds int) {
	go safely.RunVoid(func() {
		r.PlayAudio(name, seconds)
	})
}

func (r *Automation) PlayDingDong() {
	r.PlayAudio(zaudio.AssetDingDongMp3, 0)
}
func (r *Automation) GoPlayDingDong() {
	go safely.RunVoid(func() {
		r.PlayDingDong()
	})
}

func (r *Automation) toVM(vm *goja.Runtime) {
	vm.Set("bot", r)
	vm.Set("log", r.Log)
	vm.Set("logf", r.LogF)
	vm.Set("sleep", r.Sleep)
}

func (r *Automation) getWorkPath(filename string) string {
	if r.home == "" || filepath.IsAbs(filename) {
		return filename
	}
	return filepath.Join(r.home, filename)
}

func NewVM() *goja.Runtime {
	vm := goja.New()
	bot := NewAutomation()
	bot.toVM(vm)
	return vm
}

func RunJSFile(filename string) error {
	content, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	dir := filepath.Dir(filename)
	vm := goja.New()
	bot := NewAutomation()
	bot.SetHomeDir(dir)
	bot.SetShotDir(filepath.Join(dir, "shots"))
	bot.toVM(vm)
	_, err = vm.RunString(string(content))
	return err
}
