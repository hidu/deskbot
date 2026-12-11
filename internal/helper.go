package internal

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/xanygo/anygo/xsys/xprocess"
)

func openDir(dir string) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	switch runtime.GOOS {
	case "windows":
		c := exec.Command("explorer.exe", dir)
		setupCmd(c)
		return c.Start()
	case "darwin":
		c := exec.Command("open", dir)
		setupCmd(c)
		return c.Start()
	default:
		c := exec.Command("xdg-open", dir)
		setupCmd(c)
		return c.Start()
	}
}

func openURL(url string) error {
	switch runtime.GOOS {
	case "windows":
		c := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		setupCmd(c)
		return c.Start()
	case "darwin":
		c := exec.Command("open", url)
		setupCmd(c)
		return c.Start()
	default:
		c := exec.Command("xdg-open", url)
		setupCmd(c)
		return c.Start()
	}
}

// parseCommand 将命令字符串转换为跨平台 Shell 命令
func parseCommand(ctx context.Context, command string) (*exec.Cmd, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil, errors.New("empty command")
	}

	if len(launchConfig.Shell) > 0 {
		args := slices.Clone(launchConfig.Shell)
		args = append(args, command)
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		setupCmd(c)
		return c, nil
	}

	if !strings.ContainsAny(command, "|&;<>()$`\n\r\"'") {
		args := strings.Fields(command)
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		setupCmd(c)
		return c, nil
	}

	switch runtime.GOOS {
	case "windows":
		fp, err := exec.LookPath("sh")
		if err == nil && fp != "" {
			c := exec.CommandContext(ctx, fp, "-c", command)
			setupCmd(c)
			c.Env = append(c.Env, "MSYS_NO_PATHCONV=1")
			return c, nil
		}
		c := exec.CommandContext(ctx, "cmd.exe", "/C", command)
		setupCmd(c)
		return c, nil
	default:
		c := exec.CommandContext(ctx, "/bin/sh", "-c", command)
		setupCmd(c)
		return c, nil
	}
}

func durationString(d time.Duration) string {
	minute := time.Duration(d.Minutes())
	seconds := (d - minute*time.Minute) / time.Second
	var s strings.Builder
	if isChinese() {
		if minute > 0 {
			fmt.Fprintf(&s, " %d 分钟", minute)
		}
		if seconds > 0 {
			fmt.Fprintf(&s, " %d 秒", seconds)
		}
		return s.String()
	}
	if minute > 0 {
		fmt.Fprintf(&s, " %d Minutes", minute)
	}
	if seconds > 0 {
		fmt.Fprintf(&s, " %d Seconds", seconds)
	}
	return s.String()
}

func setupCmd(cmd *exec.Cmd) {
	opt := xprocess.Option{
		HideWindow: true,
	}
	xprocess.Configure(cmd, opt)
}
