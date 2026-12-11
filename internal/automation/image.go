package automation

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hkloudou/cv2"
)

type Image struct {
	rt  *Automation
	Pos Rectangle // 在屏幕中的坐标
	img *image.RGBA

	matMux sync.RWMutex
	mat    *Mat
}

func (img *Image) Center() Point {
	return center(img.Pos)
}

func (img *Image) Save(name string) error {
	if !filepath.IsAbs(name) && img.rt.shotDir != "" {
		name = filepath.Join(img.rt.shotDir, name)
	}
	nameSlash := filepath.ToSlash(name)
	dir := filepath.Dir(name)
	err := os.MkdirAll(dir, 0777)
	if err != nil {
		img.rt.LogF("Image.Save(%q) MkdirAll(%q), err=%v", nameSlash, filepath.ToSlash(dir), err)
		return err
	}
	bf := &bytes.Buffer{}
	if err = png.Encode(bf, img.img); err != nil {
		img.rt.LogF("Image.Save(%q) png.Encode, err=%v", nameSlash, err)
		return err
	}
	err = os.WriteFile(name, bf.Bytes(), 0644)
	img.rt.LogF("Image.Save(%q), err=%v", nameSlash, err)
	return err
}

func (img *Image) Ok() bool {
	return img != nil
}

var autoID atomic.Int64

func (img *Image) SaveAuto() error {
	name := time.Now().Format("20060102_150405") + "_" + strconv.FormatInt(autoID.Add(1), 10) + ".png"
	return img.Save(name)
}

var errNoImage = errors.New("no image, ImageToMat failed")

func (img *Image) toMat() *Mat {
	img.matMux.Lock()
	defer img.matMux.Unlock()

	if img.mat == nil {
		img.mat = &Mat{
			Image: img.img,
			Err:   errNoImage,
		}
		if img.img != nil {
			img.mat.Mat, img.mat.Err = cv2.ImageToMatRGBA(img.img)
		}
	}
	return img.mat
}

func (img *Image) Find(name string) *Image {
	return img.FindScore(name, img.rt.minScore)
}

func (img *Image) FindScore(name string, minScore float32) *Image {
	parent := img.toMat()
	if parent.Err != nil {
		img.rt.LogF("Image.FindScore(%q, %v), toMat, err=%v", name, minScore, parent.Err)
		return nil
	}
	sub := imageMatCache.Get(img.rt.getWorkPath(name))
	if sub.Err != nil {
		img.rt.LogF("Image.FindScore(%q, %v), loadMat, err=%v", name, minScore, sub.Err)
		return nil
	}
	score, loc := matMatch(parent.Mat, sub.Mat)
	found := score > minScore
	img.rt.LogF("Image.FindScore(%q, %v), match %v, score=%v, loc=%v", name, minScore, found, score, loc)
	if !found {
		return nil
	}
	pos := Rectangle{
		Min: Point{
			X: img.Pos.Min.X + loc.X,
			Y: img.Pos.Min.Y + loc.Y,
		},
		Max: Point{
			X: img.Pos.Min.X + loc.X + sub.Mat.Cols(),
			Y: img.Pos.Min.Y + loc.Y + sub.Mat.Rows(),
		},
	}
	return &Image{
		Pos: pos,
		rt:  img.rt,
	}
}

func (img *Image) First(filenames ...string) (index int, i *Image) {
	for idx, filename := range filenames {
		if i = img.Find(filename); i != nil {
			return idx, i
		}
	}
	return -1, nil
}

func (img *Image) Exists(filenames ...string) bool {
	return img.existsContext(context.Background(), img.rt.minScore, filenames...)
}

func (img *Image) ExistsScore(minScore float32, filenames ...string) bool {
	return img.existsContext(context.Background(), minScore, filenames...)
}

func (img *Image) existsContext(ctx context.Context, minScore float32, filenames ...string) bool {
	if len(filenames) == 0 {
		return false
	}
	parent := img.toMat()
	if parent.Err != nil {
		return false
	}

	for _, filename := range filenames {
		select {
		case <-ctx.Done():
			return false
		default:
		}
		sub := imageMatCache.Get(img.rt.getWorkPath(filename))
		if sub.Err != nil {
			continue
		}
		score, _ := matMatch(parent.Mat, sub.Mat)
		if score > minScore {
			return true
		}
	}
	return false
}

func (img *Image) Move() error {
	c := center(img.Pos)
	return c.Move()
}

func (img *Image) Click() error {
	c := center(img.Pos)
	return c.Click()
}

func (img *Image) Click2() error {
	c := center(img.Pos)
	return c.Click2()
}

func (img *Image) Close() {
	img.matMux.RLock()
	defer img.matMux.RUnlock()
	if img.mat != nil {
		img.mat.Close()
		img.mat = nil
	}
}
