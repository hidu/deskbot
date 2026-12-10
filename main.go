package main

import (
	"context"
	_ "embed"
	"os"

	"github.com/xanygo/anygo/xlog"

	"github.com/xanygo/deskbot/internal"
)

//go:embed resources/icon.png
var icon []byte

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx = xlog.NewContext(ctx)
	xlog.AddMetaAttr(ctx, xlog.Int("pid", os.Getpid()))

	internal.Setup(ctx)

	err := internal.Start(ctx, icon)
	if err != nil {
		cancel()
		xlog.Warn(ctx, "exit", xlog.Err("error", err))
		os.Exit(2)
	}
}
