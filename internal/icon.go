package internal

import (
	_ "embed"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed asset/point-green.svg
var assetPointGreen []byte

//go:embed asset/point-red.svg
var assetPointRed []byte

//go:embed asset/alert-red.svg
var assetAlertRed []byte

//go:embed asset/runner.svg
var assetRunner []byte

//go:embed asset/start.svg
var assetStart []byte

//go:embed asset/stop.svg
var assetStop []byte

//go:embed asset/refresh.svg
var assetRestart []byte

//go:embed asset/browser.svg
var assetBrowser []byte

//go:embed asset/folder.svg
var assetFolder []byte

//go:embed asset/power.svg
var assetPower []byte

var (
	greenIcon  = svgIcon(assetPointGreen)
	redIcon    = svgIcon(assetPointRed)
	alertIcon  = svgIcon(assetAlertRed)
	runnerIcon = svgIcon(assetRunner)

	startIcon   = svgIcon(assetStart)
	stopIcon    = svgIcon(assetStop)
	reStartIcon = svgIcon(assetRestart)
	browserIcon = svgIcon(assetBrowser)
	folderIcon  = svgIcon(assetFolder)

	powerIcon = svgIcon(assetPower)
)

func svgIcon(data []byte) *mygo.MenuIcon {
	svg := ui.MustParseSVG(data)
	mi, _ := mygo.NewMenuIconSVG(svg, false)
	return mi
}
