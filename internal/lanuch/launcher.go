package lanuch

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xmap"
	"github.com/xanygo/anygo/xtime"
	"github.com/xanygo/deskbot/internal/helper"
)

var instance = &Launcher{}

func Run(ctx context.Context) {
	instance.Run(ctx)
}

func Stop() {
	instance.stopAll()
}

type Launcher struct {
	ctx     context.Context
	process xmap.Sync[string, *os.Process]
	stopped xmap.Sync[string, bool]
}

func (r *Launcher) Context() context.Context {
	return r.ctx
}

func (r *Launcher) Run(ctx context.Context) {
	r.ctx = ctx
	for _, item := range globalItems {
		if !item.isEnable() {
			continue
		}
		if item.AutoStart && item.Start != "" {
			r.restart(item)
		}
	}
}

func (r *Launcher) start(item ItemConfig) {
	ctx := xlog.ForkMetaContext(r.Context())
	ctx = xlog.NewContext(ctx)

	xlog.AddMetaAttr(ctx,
		xlog.String("action", "launch"),
		xlog.String("name", item.Name),
		xlog.String("start", item.Start),
	)

	xlog.Info(ctx, "starting...")

	v := view{
		cfg: item,
	}

	doStart := func(ctx context.Context) {
		xlog.Info(ctx, "process starting...")

		if item.MaxLifetime > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, item.MaxLifetime.Duration())
			defer cancel()
		}

		r.stopped.Delete(item.uniqID)

		cmd, err := helper.ParseCommand(ctx, item.Shell, item.Start)
		if err != nil {
			v.uiMenuError()
			xlog.Warn(ctx, "invalid command", xlog.Err("error", err))
			helper.Notify(item.Name, err.Error())
			return
		}
		cmd.Dir = item.Home
		xlog.AddAttr(ctx, xlog.String("cmd", cmd.String()))

		if old, loaded := r.process.Load(item.uniqID); loaded && old != nil {
			old.Kill()
		}

		if err := cmd.Start(); err != nil {
			xlog.Warn(ctx, "start failed", xlog.Err("error", err))
			v.uiMenuError()

			helper.Notify(item.Name, err.Error())
			return
		}

		r.process.Store(item.uniqID, cmd.Process)

		v.updateMenuStatus(true)

		process := cmd.Process
		xlog.AddAttr(ctx, xlog.Int("pid", process.Pid))
		xlog.Info(ctx, "process startted")

		if err := cmd.Wait(); err != nil {
			xlog.Warn(ctx, "wait error", xlog.Err("error", err))
			v.uiMenuError()
			if _, ok := r.stopped.Load(item.uniqID); !ok {
				helper.Notify(item.Name, err.Error())
			}
		}

		v.updateMenuStatus(false)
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
			if _, ok := r.stopped.Load(item.uniqID); ok {
				return
			}
			if time.Since(s) < time.Second {
				xtime.Sleep(ctx, time.Second)
			}
		}
	}()
}

func (r *Launcher) stop(item ItemConfig) {
	r.stopped.Store(item.uniqID, true)

	process, loaded := r.process.LoadAndDelete(item.uniqID)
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

	v := view{
		cfg: item,
	}

	v.updateMenuStatus(false)
}

func (r *Launcher) callStop(item ItemConfig) {
	if item.Stop == "" {
		return
	}

	v := view{
		cfg: item,
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	cmd, err := helper.ParseCommand(ctx, item.Shell, item.Stop)
	if err != nil {
		xlog.Warn(ctx, "create stop Command error", xlog.Err("error", err),
			xlog.String("runner-name", item.Name),
		)
		v.uiMenuError()
		return
	}
	cmd.Dir = item.Home
	err = cmd.Run()
	xlog.Warn(ctx, "call stop Command", xlog.Err("error", err),
		xlog.String("runner-name", item.Name),
	)
}

func (r *Launcher) restart(item ItemConfig) {
	r.stop(item)
	r.start(item)
}

func (r *Launcher) stopAll() {
	xlog.Info(r.Context(), "stop all")
	var wg sync.WaitGroup
	for _, item := range globalItems {
		wg.Go(func() {
			r.stop(item)
		})
	}
	wg.Wait()
}
