package helper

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

func OpenDir(dir string) error {
	err := openDir(dir)
	if err != nil {
		Notify("OpenDir", err.Error())
	}
	return err
}
func openDir(dir string) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	switch runtime.GOOS {
	case "windows":
		c := exec.Command("explorer.exe", dir)
		SetupCmd(c)
		return c.Start()
	case "darwin":
		c := exec.Command("open", dir)
		SetupCmd(c)
		return c.Start()
	default:
		c := exec.Command("xdg-open", dir)
		SetupCmd(c)
		return c.Start()
	}
}

func OpenURL(url string) error {
	switch runtime.GOOS {
	case "windows":
		c := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		SetupCmd(c)
		return c.Start()
	case "darwin":
		c := exec.Command("open", url)
		SetupCmd(c)
		return c.Start()
	default:
		c := exec.Command("xdg-open", url)
		SetupCmd(c)
		return c.Start()
	}
}

// ParseCommand 将命令字符串转换为跨平台 Shell 命令
func ParseCommand(ctx context.Context, shell []string, command string) (*exec.Cmd, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil, errors.New("empty command")
	}

	if len(shell) > 0 {
		args := slices.Clone(shell)
		args = append(args, command)
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		SetupCmd(c)
		return c, nil
	}

	if !strings.ContainsAny(command, "|&;<>()$`\n\r\"'") {
		args := strings.Fields(command)
		c := exec.CommandContext(ctx, args[0], args[1:]...)
		SetupCmd(c)
		return c, nil
	}

	switch runtime.GOOS {
	case "windows":
		fp, err := exec.LookPath("sh")
		if err == nil && fp != "" {
			c := exec.CommandContext(ctx, fp, "-c", command)
			SetupCmd(c)
			c.Env = append(c.Env, "MSYS_NO_PATHCONV=1")
			return c, nil
		}
		c := exec.CommandContext(ctx, "cmd.exe", "/C", command)
		SetupCmd(c)
		return c, nil
	default:
		c := exec.CommandContext(ctx, "/bin/sh", "-c", command)
		SetupCmd(c)
		return c, nil
	}
}

func DurationString(d time.Duration) string {
	minute := time.Duration(d.Minutes())
	seconds := (d - minute*time.Minute) / time.Second
	if IsChinese() {
		if minute > 0 {
			return fmt.Sprintf("%d 分 %d 秒", minute, seconds)
		}
		return fmt.Sprintf("%d 秒", seconds)
	}
	if minute > 0 {
		return fmt.Sprintf("%d M %d S", minute, seconds)
	}
	return fmt.Sprintf("%d S", seconds)
}

func SetupCmd(cmd *exec.Cmd) {
	opt := xprocess.Option{
		HideWindow: true,
	}
	xprocess.Configure(cmd, opt)
}
