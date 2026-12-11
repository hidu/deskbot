package automation

import (
	"image"

	"github.com/go-vgo/robotgo"
)

type Point struct {
	X, Y int
}

func (p Point) Move() error {
	return robotgo.Move(p.X, p.Y)
}

func (p Point) Click() error {
	if err := p.Move(); err != nil {
		return err
	}
	return robotgo.Click()
}

func (p Point) Add(x, y int) Point {
	return Point{
		X: p.X + x,
		Y: p.Y + y,
	}
}

func (p Point) AddX(x int) Point {
	return Point{
		X: p.X + x,
		Y: p.Y,
	}
}

func (p Point) AddY(y int) Point {
	return Point{
		X: p.X,
		Y: p.Y + y,
	}
}

func (p Point) Click2() error {
	if err := p.Move(); err != nil {
		return err
	}
	return robotgo.Click("left", true)
}

func fromImagePoint(p image.Point) Point {
	return Point{
		X: p.X,
		Y: p.Y,
	}
}

func fromImageRect(r image.Rectangle) Rectangle {
	return Rectangle{
		Min: fromImagePoint(r.Min),
		Max: fromImagePoint(r.Max),
	}
}

type Rectangle struct {
	Min Point
	Max Point
}

func (b Rectangle) Center() Point {
	return center(b)
}

func (b Rectangle) Width() int {
	return b.Max.X - b.Min.X
}

func (b Rectangle) Height() int {
	return b.Max.Y - b.Min.Y
}

// AddRatio 按照比例移动矩形
//
// xRatio: X 轴移动比例, >0 为向右移动，<0 为向左移动
// yRatio: Y 轴移动比例，>0 为向下移动，<0 为向上移动
// 0.0 表示不移动，1.0 表示移动一个完整的宽度或高度。
// 返回新的 Rectangle，不修改原对象。
func (r Rectangle) AddRatio(xRatio, yRatio float64) Rectangle {
	dx := float64(r.Max.X-r.Min.X) * xRatio
	dy := float64(r.Max.Y-r.Min.Y) * yRatio

	return Rectangle{
		Min: Point{
			X: r.Min.X + int(dx),
			Y: r.Min.Y + int(dy),
		},
		Max: Point{
			X: r.Max.X + int(dx),
			Y: r.Max.Y + int(dy),
		},
	}
}

// PointRatio 从 Min 开始，按照比例移动后的 Point
func (r Rectangle) PointRatio(xRatio, yRatio float64) Point {
	dx := float64(r.Max.X-r.Min.X) * xRatio
	dy := float64(r.Max.Y-r.Min.Y) * yRatio
	return Point{
		X: r.Min.X + int(dx),
		Y: r.Min.Y + int(dy),
	}
}

func (r Rectangle) Add(x, y int) Rectangle {
	return Rectangle{
		Min: Point{
			X: r.Min.X + x,
			Y: r.Min.Y + y,
		},
		Max: Point{
			X: r.Max.X + x,
			Y: r.Max.Y + y,
		},
	}
}

func center(r Rectangle) Point {
	return Point{
		X: (r.Min.X + r.Max.X) / 2,
		Y: (r.Min.Y + r.Max.Y) / 2,
	}
}
