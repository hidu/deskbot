package automation

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"
	"github.com/xanygo/anygo/safely"
	"github.com/xanygo/anygo/xsync"
	"github.com/xanygo/anygo/xsys/xprocess"

	"github.com/xanygo/deskbot/internal/zaudio"
)

var botID atomic.Int64

func NewAutomation() *Automation {
	id := botID.Add(1)
	logPrefix := fmt.Sprintf("[Bot][%d] ", id)
	bot := &Automation{
		KB:   &Keyboard{},
		HTTP: &HTTP{},

		shotDir:  "shots",
		minScore: 0.7,
		logger:   log.New(os.Stderr, logPrefix, log.LstdFlags),
		player:   &zaudio.Player{},
	}
	bot.ctx, bot.cancel = context.WithCancel(context.Background())
	return bot
}

type Automation struct {
	home     string
	shotDir  string
	minScore float32

	logger *log.Logger
	player *zaudio.Player

	ctx    context.Context
	cancel context.CancelFunc

	KB   *Keyboard
	HTTP *HTTP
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

func (r *Automation) Exec(name string, args ...string) error {
	ctx, cancel := context.WithCancel(r.ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	xprocess.Configure(cmd, xprocess.Option{
		HideWindow:     true,
		KillWithParent: true,
	})
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err := cmd.Run()
	r.LogF("Exec(%q, %q), err=%v", name, args, err)
	return err
}

func (r *Automation) GoExec(name string, args ...string) {
	go safely.RunVoid(func() {
		r.Exec(name, args...)
	})
}

func (r *Automation) ExecTimeout(ms int, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(r.ctx, time.Duration(ms)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	xprocess.Configure(cmd, xprocess.Option{
		HideWindow:     true,
		KillWithParent: true,
	})
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	err := cmd.Run()
	r.LogF("ExecTimeout(%d, %q, %q), err=%v", ms, name, args, err)
	return err
}

func (r *Automation) GoExecTimeout(ms int, name string, args ...string) {
	go safely.RunVoid(func() {
		r.ExecTimeout(ms, name, args...)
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

func (r *Automation) Close() {
	r.cancel()
}

func NewVM() *goja.Runtime {
	vm := goja.New()
	bot := NewAutomation()
	bot.toVM(vm)
	return vm
}

func RunJSFile(ctx context.Context, filename string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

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

	var wg xsync.WaitFirst
	wg.GoCtxErr(ctx, func(ctx context.Context) error {
		_, err1 := vm.RunString(string(content))
		return err1
	})
	wg.GoCtxErr(ctx, func(ctx context.Context) error {
		<-ctx.Done()
		vm.Interrupt("context cancel")
		return ctx.Err()
	})
	return wg.Wait()
}
