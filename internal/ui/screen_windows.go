package ui

import (
	"complex/internal/model"
	"fmt"
	"github.com/lxn/walk"
)

func paintScreen(canvas *walk.Canvas, bounds walk.Rectangle, font *walk.Font, s *model.State) error {
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return nil
	}
	dark := walk.RGB(17, 29, 48)
	blue := walk.RGB(25, 57, 81)
	mint := walk.RGB(48, 198, 167)
	white := walk.RGB(232, 241, 247)
	if s == nil {
		return canvas.GradientFillRectangle(dark, blue, walk.Vertical, bounds)
	}
	if err := canvas.GradientFillRectangle(dark, dark, walk.Vertical, bounds); err != nil {
		return err
	}
	bounds = screenBounds(bounds, s.Width, s.Height)
	if !s.Monitor {
		if err := canvas.GradientFillRectangle(dark, dark, walk.Vertical, bounds); err != nil {
			return err
		}
		return canvas.DrawText("УЧЕБНЫЙ ЭКРАН · монитор модели выключен", font, white, bounds, walk.TextCenter|walk.TextVCenter)
	}
	if err := canvas.GradientFillRectangle(dark, blue, walk.Vertical, bounds); err != nil {
		return err
	}
	fill := func(color walk.Color, rect walk.Rectangle) error {
		brush, err := walk.NewSolidColorBrush(color)
		if err != nil {
			return err
		}
		defer brush.Dispose()
		return canvas.FillRectangle(brush, rect)
	}
	heading := walk.Rectangle{X: bounds.X + 16, Y: bounds.Y + 12, Width: bounds.Width - 32, Height: 28}
	if err := canvas.DrawText("УЧЕБНЫЙ ЭКРАН · только синтетические данные", font, mint, heading, walk.TextLeft); err != nil {
		return err
	}
	if s.Desktop {
		for i, text := range []string{"Образцы", "Учебная сеть", "Сообщения"} {
			iconWidth := min(120, max(36, (bounds.Width-48)/3-12))
			r := walk.Rectangle{X: bounds.X + 24 + i*(iconWidth+12), Y: bounds.Y + 56, Width: iconWidth, Height: min(52, max(20, (bounds.Height-70)/2))}
			if err := fill(walk.RGB(39, 77, 101), r); err != nil {
				return err
			}
			if err := canvas.DrawText(text, font, white, r, walk.TextCenter|walk.TextVCenter); err != nil {
				return err
			}
		}
	}
	if s.Taskbar {
		r := walk.Rectangle{X: bounds.X, Y: bounds.Y + bounds.Height - 32, Width: bounds.Width, Height: 32}
		if err := fill(dark, r); err != nil {
			return err
		}
		label := "COMPLEX"
		if s.Tray {
			label += "     ·     Учебный трей"
		}
		if err := canvas.DrawText(label, font, mint, r, walk.TextCenter|walk.TextVCenter); err != nil {
			return err
		}
	}
	if s.StartMenu {
		r := walk.Rectangle{X: bounds.X + 16, Y: bounds.Y + min(120, bounds.Height/3), Width: min(200, max(32, bounds.Width-32)), Height: min(80, max(20, bounds.Height-70))}
		if err := fill(walk.RGB(40, 84, 108), r); err != nil {
			return err
		}
		if err := canvas.DrawText("МАКЕТ МЕНЮ ПУСК", font, white, r, walk.TextCenter|walk.TextVCenter); err != nil {
			return err
		}
	}
	if len(s.Load) > 1 {
		pen, err := walk.NewCosmeticPen(walk.PenSolid, mint)
		if err != nil {
			return err
		}
		defer pen.Dispose()
		for i := 1; i < len(s.Load); i++ {
			from := walk.Point{X: bounds.X + 20 + (i-1)*(bounds.Width-40)/40, Y: bounds.Y + bounds.Height - 50 - s.Load[i-1]}
			to := walk.Point{X: bounds.X + 20 + i*(bounds.Width-40)/40, Y: bounds.Y + bounds.Height - 50 - s.Load[i]}
			if err = canvas.DrawLine(pen, from, to); err != nil {
				return err
			}
		}
	}
	text := fmt.Sprintf("%d×%d · %d Гц · кадр %d · питание модели: %s", s.Width, s.Height, s.RefreshHz, s.Frame, s.Power)
	if s.Locked {
		text = "УЧЕБНАЯ БЛОКИРОВКА · локальный сброс всегда доступен"
	}
	if !s.Session {
		text = "Виртуальный сеанс завершён · реальная сессия не меняется"
	}
	return canvas.DrawText(text, font, white, walk.Rectangle{X: bounds.X + 16, Y: bounds.Y + bounds.Height - 70, Width: bounds.Width - 32, Height: 24}, walk.TextLeft)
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
