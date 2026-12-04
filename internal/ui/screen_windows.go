package ui

import (
	"complex/internal/model"
	"fmt"
	"github.com/lxn/walk"
)

// paintPreview использует DPI самого виджета, в том числе при отличии DPI холста буферизации.
func paintPreview(canvas *walk.Canvas, widget *walk.CustomWidget, state *model.State) error {
	bounds := widget.ClientBounds()
	dpi := widget.DPI()
	if dpi == canvas.DPI() {
		return paintScreen(canvas, bounds, widget.Font(), state)
	}
	size := widget.ClientBoundsPixels().Size()
	if size.Width <= 0 || size.Height <= 0 {
		return nil
	}
	bitmap, err := walk.NewBitmapForDPI(size, dpi)
	if err != nil {
		return err
	}
	defer bitmap.Dispose()
	buffer, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		return err
	}
	err = paintScreen(buffer, bounds, widget.Font(), state)
	buffer.Dispose()
	if err != nil {
		return err
	}
	return canvas.DrawImagePixels(bitmap, walk.Point{})
}

func paintScreen(canvas *walk.Canvas, bounds walk.Rectangle, font *walk.Font, s *model.State) error {
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return nil
	}
	if s == nil {
		return canvas.GradientFillRectangle(ink, ocean, walk.Vertical, bounds)
	}
	if err := canvas.GradientFillRectangle(ink, ink, walk.Vertical, bounds); err != nil {
		return err
	}
	bounds = screenBounds(bounds, s.Width, s.Height)
	if !s.Monitor {
		return canvas.DrawText("Монитор модели выключен", font, snow, bounds, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
	}
	if err := canvas.GradientFillRectangle(ocean, ink, walk.Vertical, bounds); err != nil {
		return err
	}
	fill := func(color walk.Color, rect walk.Rectangle) error {
		return canvas.GradientFillRectangle(color, color, walk.Vertical, rect)
	}
	if bounds.Width < 80 || bounds.Height < 48 {
		return nil
	}
	pad := min(16, bounds.Width/12)
	heading := walk.Rectangle{X: bounds.X + pad, Y: bounds.Y + 8, Width: bounds.Width - 2*pad, Height: 22}
	line := walk.TextSingleLine | walk.TextEndEllipsis | walk.TextVCenter
	if err := canvas.DrawText("СИНТЕТИЧЕСКИЙ ЭКРАН", font, mint, heading, line); err != nil {
		return err
	}
	tileY := bounds.Y + 38
	if s.Desktop && bounds.Height >= 112 && bounds.Width >= 188 {
		const gap = 6
		width := (bounds.Width - 2*pad - 2*gap) / 3
		for i, text := range []string{"Образцы", "Учебная сеть", "Сообщения"} {
			r := walk.Rectangle{X: bounds.X + pad + i*(width+gap), Y: tileY, Width: width, Height: min(44, bounds.Height-82)}
			if err := fill(walk.RGB(40, 77, 97), r); err != nil {
				return err
			}
			if err := canvas.DrawText(text, font, snow, r, walk.TextCenter|line); err != nil {
				return err
			}
		}
	}
	bottom := bounds.Y + bounds.Height
	if s.Taskbar && bounds.Height >= 84 {
		r := walk.Rectangle{X: bounds.X, Y: bottom - 25, Width: bounds.Width, Height: 25}
		if err := fill(ink, r); err != nil {
			return err
		}
		label := brand
		if s.Tray {
			label += "     ·     Учебный трей"
		}
		if err := canvas.DrawText(label, font, mint, r, walk.TextCenter|line); err != nil {
			return err
		}
		bottom -= 25
	}
	if s.StartMenu && bounds.Height >= 100 {
		r := walk.Rectangle{X: bounds.X + pad, Y: bounds.Y + bounds.Height/3, Width: min(190, bounds.Width-2*pad), Height: min(52, bounds.Height/3)}
		if err := fill(walk.RGB(40, 84, 108), r); err != nil {
			return err
		}
		if err := canvas.DrawText("МАКЕТ МЕНЮ ПУСК", font, snow, r, walk.TextCenter|line); err != nil {
			return err
		}
	}
	if len(s.Load) > 1 && bounds.Height >= 120 {
		pen, err := walk.NewCosmeticPen(walk.PenSolid, mint)
		if err != nil {
			return err
		}
		defer pen.Dispose()
		point := func(i int) walk.Point {
			return walk.Point{X: bounds.X + pad + i*(bounds.Width-2*pad)/(len(s.Load)-1), Y: bottom - 24 - max(0, min(100, s.Load[i]))*(bounds.Height/4)/100}
		}
		for i := 1; i < len(s.Load); i++ {
			from, to := point(i-1), point(i)
			if err = canvas.DrawLine(pen, from, to); err != nil {
				return err
			}
		}
	}
	text := fmt.Sprintf("%d×%d · %d Гц · кадр %d · %s", s.Width, s.Height, s.RefreshHz, s.Frame, s.Power)
	if s.Locked {
		text = "УЧЕБНАЯ БЛОКИРОВКА · локальный сброс всегда доступен"
	}
	if !s.Session {
		text = "Виртуальный сеанс завершён · реальная сессия не меняется"
	}
	return canvas.DrawText(text, font, snow, walk.Rectangle{X: bounds.X + pad, Y: bottom - 23, Width: bounds.Width - 2*pad, Height: 22}, line)
}

// screenBounds сохраняет пропорции виртуального режима без изменения физического дисплея.
func screenBounds(outer walk.Rectangle, width, height int) walk.Rectangle {
	if width <= 0 || height <= 0 || outer.Width <= 0 || outer.Height <= 0 {
		return outer
	}
	scale := min(float64(outer.Width)/float64(width), float64(outer.Height)/float64(height))
	w := max(1, int(float64(width)*scale))
	h := max(1, int(float64(height)*scale))
	return walk.Rectangle{X: outer.X + (outer.Width-w)/2, Y: outer.Y + (outer.Height-h)/2, Width: w, Height: h}
}
