package automation

import (
	"image"
	"image/draw"
	"log"
	"os"

	"github.com/hkloudou/cv2"
	"github.com/xanygo/anygo/safely"
	"github.com/xanygo/anygo/xmap"
)

var imageMatCache = &xmap.Cached[string, *Mat]{
	New: func(key string) *Mat {
		ret := &Mat{}
		ret.Image, ret.Err = loadImage(key)
		if ret.Err == nil {
			ret.Mat, ret.Err = cv2.ImageToMatRGBA(ret.Image)
			// defer ret.Mat.Close()
		}
		return ret
	},
}

type Mat struct {
	Mat   cv2.Mat
	Image image.Image
	Err   error
}

func (m *Mat) Close() {
	m.Mat.Close()
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	rgba := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	return img, nil
}

func matMatch(parent, sub cv2.Mat) (float32, image.Point) {
	result := cv2.NewMat()
	defer result.Close()
	mask := cv2.NewMat()
	defer mask.Close()

	err := safely.Run(func() {
		cv2.MatchTemplate(parent, sub, &result, cv2.TmCcoeffNormed, mask)
	})
	if err != nil {
		log.Printf("matMatch panic: %s", err.Error())
		return 0, image.Point{}
	}
	_, maxVal, _, maxLoc := cv2.MinMaxLoc(result)
	return maxVal, maxLoc
}
