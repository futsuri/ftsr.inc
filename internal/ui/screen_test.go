package ui

import (
	"math"
	"testing"
	"time"

	"complex/internal/model"
	"github.com/lxn/walk"
)

func TestVirtualScreenModes(t *testing.T) {
	outer := walk.Rectangle{X: 10, Y: 20, Width: 640, Height: 360}
	for _, mode := range [][2]int{{1280, 1024}, {1152, 864}, {1024, 768}, {800, 600}, {1280, 720}, {1366, 768}, {1920, 1080}} {
		r := screenBounds(outer, mode[0], mode[1])
		if r.Width <= 0 || r.Height <= 0 || r.X < outer.X || r.Y < outer.Y || r.X+r.Width > outer.X+outer.Width || r.Y+r.Height > outer.Y+outer.Height {
			t.Fatal("screen outside preview", mode, r)
		}
		if math.Abs(float64(r.Width)/float64(r.Height)-float64(mode[0])/float64(mode[1])) > 0.01 {
			t.Fatal("wrong aspect ratio", mode, r)
		}
	}
}

func TestMonitorCadenceAndEmptyData(t *testing.T) {
	if monitorDelay(model.State{Observing: true, FrameIntervalMS: 60000}) != time.Second || monitorDelay(model.State{Observing: true, Viewing: true, FrameIntervalMS: 100}) != 100*time.Millisecond || monitorDelay(model.State{Observing: true, Viewing: true, FrameIntervalMS: 2000}) != time.Second {
		t.Fatal("image and network cadence mixed")
	}
	if a := FormArgs(map[string]string{"enabled": "Начать наблюдение"}); a.Enabled == nil || !*a.Enabled {
		t.Fatal("monitor start form")
	}
	if ResultsTree("Ошибка", nil).Text == "Ошибка · действие выполнено" {
		t.Fatal("empty error data displayed as success")
	}
}
