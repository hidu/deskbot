package zaudio

import (
	"bytes"
	"context"
	"embed"
	_ "embed"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	"github.com/xanygo/anygo/safely"
)

const inner = "inner:"

func IsInner(str string) bool {
	return strings.HasPrefix(str, inner)
}

const AssetDingDongMp3 = inner + "dingdong.mp3"

//go:embed asset
var asset embed.FS

func newPlayer(filename string) (*audio.Player, error) {
	var f *os.File
	var err error
	var r io.ReadSeeker
	after, found := strings.CutPrefix(filename, inner)
	if found {
		content, err := asset.ReadFile(path.Join("asset", after))
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(content)
	} else {
		f, err = os.Open(filename)
		if err != nil {
			return nil, err
		}
		r = f
	}

	p, err := audio.OpenStream(r)
	if err != nil {
		if f != nil {
			f.Close()
		}
		return nil, err
	}
	return p, nil
}

// playFor 播放最大指定时长
func playFor(ctx context.Context, p *audio.Player, duration time.Duration) error {
	p.Play()
	var timer <-chan time.Time

	if duration > 0 {
		t := time.NewTimer(duration)
		defer t.Stop()
		timer = t.C
	}

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.Stop()
			return ctx.Err()

		case <-timer:
			p.Stop()
			return nil

		case <-ticker.C:
			// 检查播放状态
			if !p.Playing() {
				return nil
			}
		}
	}
}

type Player struct {
	mux        sync.Mutex
	lastPlayer *audio.Player
}

func (p *Player) PlayFile(ctx context.Context, filename string, duration time.Duration) error {
	pl, err := newPlayer(filename)
	if err != nil {
		return err
	}
	p.Play(ctx, pl, duration)
	return nil
}

func (p *Player) Play(ctx context.Context, pl *audio.Player, duration time.Duration) {
	p.mux.Lock()
	defer p.mux.Unlock()
	if p.lastPlayer != nil {
		p.lastPlayer.Stop()
		p.lastPlayer.Close()
		p.lastPlayer = nil
	}

	p.lastPlayer = pl
	go safely.RunVoid(func() {
		playFor(ctx, pl, duration)
	})
}
