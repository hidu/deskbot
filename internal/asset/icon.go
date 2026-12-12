package asset

import (
	"embed"
	_ "embed"
	"path"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xanygo/anygo/xmap"
)

var (
	PointGreenIcon = SVGIcon("point-green.svg")
	PointRedIcon   = SVGIcon("point-red.svg")
	AlertIcon      = SVGIcon("alert-red.svg")
	LauncherIcon   = SVGIcon("launcher.svg")

	StartIcon   = SVGIcon("start.svg")
	StopIcon    = SVGIcon("stop.svg")
	RefreshIcon = SVGIcon("refresh.svg")
	BrowserIcon = SVGIcon("browser.svg")
	FolderIcon  = SVGIcon("folder.svg")

	PowerIcon = SVGIcon("power.svg")
	QuitIcon  = SVGIcon("x.svg")
)

func svgIcon(data []byte) *mygo.MenuIcon {
	svg := ui.MustParseSVG(data)
	mi, _ := mygo.NewMenuIconSVG(svg, false)
	return mi
}

//go:embed icons
var iconsFS embed.FS

var svgIconCache = &xmap.Cached[string, *mygo.MenuIcon]{
	New: func(key string) *mygo.MenuIcon {
		bf, err := iconsFS.ReadFile(path.Join("icons", key))
		if err != nil {
			return nil
		}
		return svgIcon(bf)
	},
}

func SVGIcon(name string) *mygo.MenuIcon {
	return svgIconCache.Get(name)
}
