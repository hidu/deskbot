package automation

import (
	"context"
	"image"
	"time"

	"github.com/vcaesar/screenshot"
	"github.com/xanygo/anygo/xtime"
)

type Screen struct {
	rt   *Automation
	id   int
	rect image.Rectangle
}

func (s *Screen) Clone() *Screen {
	return &Screen{
		id:   s.id,
		rect: s.rect,
		rt:   s.rt,
	}
}

// SetRect 设置屏幕范围，（x,y）是起点坐标,(w,h)是尺寸
func (s *Screen) SetRect(x, y, w, h int) {
	s.rect = image.Rect(x, y, x+w, y+h)
}

// SetRectCenter 设置屏幕范围，（x,y）是中心点坐标, (w,h)是尺寸
func (s *Screen) SetRectCenter(x, y, w, h int) {
	s.rect = image.Rect(x-w/2, y-h/2, x+w/2, y+h/2)
}

func (s *Screen) DisplayBounds() Rectangle {
	b := screenshot.GetDisplayBounds(s.id)
	return Rectangle{
		Min: fromImagePoint(b.Min),
		Max: fromImagePoint(b.Max),
	}
}

func (s *Screen) Capture() *Image {
	start := time.Now()
	bounds := s.rect
	if bounds.Max.X == 0 && bounds.Max.Y == 0 {
		bounds = screenshot.GetDisplayBounds(s.id)
	}
	img, err := screenshot.CaptureRect(bounds)
	cost := time.Since(start)
	s.rt.LogF("Capture(%d), bounds=%v, cost=%s, err=%v", s.id, bounds, cost.String(), err)
	if err != nil {
		return nil
	}
	return &Image{
		rt:  s.rt,
		img: img,
		Pos: fromImageRect(bounds),
	}
}

// CaptureRect 在起点坐标（x,y）截图,尺寸为 (w,h)
func (s *Screen) CaptureRect(x, y, w, h int) *Image {
	start := time.Now()
	bounds := image.Rectangle{
		Min: image.Point{X: x, Y: y},
		Max: image.Point{X: x + w, Y: y + h},
	}
	img, err := screenshot.CaptureRect(bounds)
	cost := time.Since(start)
	s.rt.LogF("CaptureRect(%d), bounds=%v, count=%s, err=%v", s.id, bounds, cost.String(), err)
	if err != nil {
		return nil
	}
	return &Image{
		rt:  s.rt,
		img: img,
		Pos: fromImageRect(bounds),
	}
}

// CaptureCenter 在中心点坐标（x,y）截图,尺寸为 (w,h)
func (s *Screen) CaptureCenter(x, y, w, h int) *Image {
	return s.CaptureRect(x-w/2, y-h/2, w, h)
}

// 找出图片
func (s *Screen) Find(name string) *Image {
	return s.FindScore(name, s.rt.minScore)
}

func (s *Screen) FindScore(name string, minScore float32) *Image {
	img := s.Capture()
	if img == nil {
		return nil
	}
	return img.FindScore(name, minScore)
}

func (s *Screen) FindWait(timeout int, name string) *Image {
	if timeout <= 0 {
		return s.Find(name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Millisecond)
	defer cancel()
	for {
		img := s.Capture()
		if img == nil {
			return nil
		}
		sub := img.Find(name)
		img.Close()
		if sub != nil {
			return sub
		}
		select {
		case <-ctx.Done():
			return nil
		default:
			// pass
		}
		xtime.Sleep(ctx, 50*time.Millisecond)
	}
}

func (s *Screen) Exists(filenames ...string) bool {
	return s.existsContext(context.Background(), s.rt.minScore, filenames...)
}

func (s *Screen) ExistsScore(minScore float32, filenames ...string) bool {
	return s.existsContext(context.Background(), minScore, filenames...)
}

func (s *Screen) existsContext(ctx context.Context, minScore float32, filenames ...string) bool {
	if len(filenames) == 0 {
		return false
	}
	img := s.Capture()
	if img == nil {
		return false
	}
	defer img.Close()
	return img.existsContext(ctx, minScore, filenames...)
}

func (s *Screen) ExistsWait(timeout int, filenames ...string) bool {
	return s.ExistsScoreWait(s.rt.minScore, timeout, filenames...)
}

func (s *Screen) ExistsScoreWait(minScore float32, timeout int, filenames ...string) bool {
	if len(filenames) == 0 {
		return false
	}
	if timeout <= 0 {
		return s.ExistsScore(minScore, filenames...)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Millisecond)
	defer cancel()
	for {

		if s.existsContext(ctx, minScore, filenames...) {
			return true
		}

		select {
		case <-ctx.Done():
			return false
		default:
			// pass
		}
		xtime.Sleep(ctx, 50*time.Millisecond)
	}
}
