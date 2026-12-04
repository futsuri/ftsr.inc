package ui

import (
	"unsafe"

	"github.com/lxn/walk"
	d "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
)

const brand = "ftsr.inc"

var (
	ink     = walk.RGB(26, 34, 51)
	ocean   = walk.RGB(28, 59, 78)
	mint    = walk.RGB(111, 226, 189)
	snow    = walk.RGB(244, 249, 253)
	muted   = walk.RGB(78, 93, 112)
	surface = d.SolidColorBrush{Color: walk.RGB(236, 242, 248)}
	uiFont  = d.Font{Family: "Segoe UI", PointSize: 10}
)

func brandHeader(subtitle string) d.Composite {
	return d.Composite{
		Background: d.SolidColorBrush{Color: ink},
		Layout:     d.HBox{Margins: d.Margins{Left: 16, Top: 10, Right: 16, Bottom: 10}, Spacing: 14},
		Children: []d.Widget{
			d.Label{Text: brand, TextColor: mint, Font: d.Font{Family: "Segoe UI", PointSize: 22, Bold: true}},
			d.TextLabel{Text: subtitle, TextColor: snow, MinSize: d.Size{Width: 92}, Alignment: d.AlignHNearVCenter},
		},
	}
}

// fitWindow помещает начальный размер окна в рабочую область текущего монитора.
func fitWindow(window walk.Form) error {
	monitor := win.MonitorFromWindow(window.Handle(), win.MONITOR_DEFAULTTONEAREST)
	info := win.MONITORINFO{CbSize: uint32(unsafe.Sizeof(win.MONITORINFO{}))}
	if !win.GetMonitorInfo(monitor, &info) {
		return nil
	}
	area := info.RcWork
	bounds := window.BoundsPixels()
	bounds.Width = min(bounds.Width, int(area.Right-area.Left))
	bounds.Height = min(bounds.Height, int(area.Bottom-area.Top))
	bounds.X = max(int(area.Left), min(bounds.X, int(area.Right)-bounds.Width))
	bounds.Y = max(int(area.Top), min(bounds.Y, int(area.Bottom)-bounds.Height))
	return window.SetBoundsPixels(bounds)
}
