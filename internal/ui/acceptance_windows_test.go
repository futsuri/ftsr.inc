package ui

import (
	"complex/internal/model"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lxn/walk"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

func TestScreenRasterAtScales(t *testing.T) {
	bounds := walk.Rectangle{Width: 360, Height: 206}
	for _, dpi := range []int{96, 120, 144, 168, 192} {
		t.Run(strconv.Itoa(dpi), func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			font, err := walk.NewFont("Segoe UI", 10, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer font.Dispose()
			state := model.New("Экран").Snapshot()
			enabled, err := screenPixel(bounds, dpi, font, &state)
			if err != nil {
				t.Fatal(err)
			}
			state.Monitor = false
			disabled, err := screenPixel(bounds, dpi, font, &state)
			if err != nil {
				t.Fatal(err)
			}
			if enabled == disabled {
				t.Fatalf("DPI %d: turning off the model monitor did not change its raster", dpi)
			}
		})
	}
}

func screenPixel(bounds walk.Rectangle, dpi int, font *walk.Font, state *model.State) (win.COLORREF, error) {
	bitmap, err := walk.NewBitmapForDPI(walk.SizeFrom96DPI(bounds.Size(), dpi), dpi)
	if err != nil {
		return 0, err
	}
	defer bitmap.Dispose()
	canvas, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		return 0, err
	}
	defer canvas.Dispose()
	if canvas.DPI() != dpi {
		return 0, fmt.Errorf("canvas DPI %d, want %d", canvas.DPI(), dpi)
	}
	if err := paintScreen(canvas, bounds, font, state); err != nil {
		return 0, err
	}
	x, y := int32(walk.IntFrom96DPI(14, dpi)), int32(walk.IntFrom96DPI(16, dpi))
	pixel := win.GetPixel(canvas.HDC(), x, y)
	if pixel == 0xffffffff {
		return 0, fmt.Errorf("не удалось прочитать пиксель при DPI %d", dpi)
	}
	return pixel, nil
}

func TestServerWindowAcceptance(t *testing.T) {
	evidence := os.Getenv("FTSR_GUI_TEST_DIR")
	if evidence == "" {
		t.Skip("запускается отдельно на интерактивном рабочем столе")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx := context.Background()
	engine := model.New("Учебный узел — Юникод")
	const address = "127.0.0.1:39795"
	const tokenPath = "data/локальный-токен.txt"
	const text = "Проверка окна Server · Юникод"
	view, err := openServerView(Config{Role: "Server", Address: address, TokenFile: tokenPath, Engine: engine, Context: ctx})
	if err != nil {
		t.Fatal(err)
	}
	defer view.window.Dispose()
	dpi := view.window.DPI()
	if expected := os.Getenv("FTSR_EXPECT_DPI"); expected != "" && expected != strconv.Itoa(dpi) {
		t.Fatalf("window DPI: %d, expected %s", dpi, expected)
	}
	result := make(chan error, 1)
	view.window.Starting().Attach(func() {
		go func() {
			checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			onWindow := func(f func() error) error {
				done := make(chan error, 1)
				view.window.Synchronize(func() { done <- f() })
				select {
				case err := <-done:
					return err
				case <-checkCtx.Done():
					return checkCtx.Err()
				}
			}
			waitFor := func(check func() error) error {
				for {
					err := onWindow(check)
					if err == nil || checkCtx.Err() != nil {
						return err
					}
					time.Sleep(50 * time.Millisecond)
				}
			}
			err := waitFor(func() error {
				if view.address.Text() != "Адрес · "+address || view.address.ClientBounds().Width < 180 || view.token.Text() != tokenPath ||
					!view.token.ReadOnly() || !view.message.ReadOnly() || !view.detail.ReadOnly() ||
					view.message.Text() != "Сообщений пока нет." || !strings.Contains(view.detail.Text(), "Учебный узел — Юникод") ||
					view.frame.ClientBounds().Height < 120 || !view.reset.Visible() || !view.stop.Visible() {
					return fmt.Errorf("обязательные элементы окна недоступны или содержат неверные данные")
				}
				return nil
			})
			if err == nil && !engine.Execute(ctx, model.Request{Operation: "F15", Args: model.Args{Text: text}}).OK {
				err = fmt.Errorf("сообщение отклонено")
			}
			if err == nil {
				err = waitFor(func() error {
					if view.message.Text() != text {
						return fmt.Errorf("окно не отобразило доставленное сообщение")
					}
					return nil
				})
			}
			if err == nil {
				err = onWindow(func() error {
					if err := writeServerEvidence(view, evidence, fmt.Sprintf("server-%d.png", dpi)); err != nil {
						return err
					}
					return view.panel.SetCurrentIndex(1)
				})
			}
			if err == nil {
				err = waitFor(func() error {
					if !view.detail.Visible() || !view.token.Visible() {
						return fmt.Errorf("сведения недоступны на своей вкладке")
					}
					return nil
				})
			}
			if err == nil {
				err = onWindow(func() error {
					if err := writeServerEvidence(view, evidence, fmt.Sprintf("server-details-%d.png", dpi)); err != nil {
						return err
					}
					notifyClick(view.reset)
					return view.panel.SetCurrentIndex(0)
				})
			}
			if err == nil {
				err = waitFor(func() error {
					if view.status.Text() != "Учебное состояние сброшено" || view.message.Text() != "Сообщений пока нет." ||
						engine.Snapshot().Message != "" {
						return fmt.Errorf("сброс: статус %q, поле %q, модель %q", view.status.Text(), view.message.Text(), engine.Snapshot().Message)
					}
					return nil
				})
			}
			result <- err
			view.window.Synchronize(func() {
				if err != nil {
					view.window.Close()
					return
				}
				notifyClick(view.stop)
			})
		}()
	})
	view.window.Run()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("окно завершилось до проверки кнопки остановки")
	}
	t.Logf("window DPI=%d; message, connection, accessible controls, reset and stop verified", dpi)
}

// notifyClick передаёт уведомление родителю кнопки в собственном тестовом окне.
func notifyClick(button *walk.PushButton) {
	controlID := win.GetWindowLong(button.Handle(), win.GWL_ID)
	button.Parent().SendMessage(win.WM_COMMAND, uintptr(uint16(controlID)), uintptr(button.Handle()))
}

func writeServerEvidence(view *serverView, directory, name string) error {
	bounds := view.window.BoundsPixels()
	bitmap, err := walk.NewBitmapForDPI(bounds.Size(), view.window.DPI())
	if err != nil {
		return err
	}
	defer bitmap.Dispose()
	canvas, err := walk.NewCanvasFromImage(bitmap)
	if err != nil {
		return err
	}
	defer canvas.Dispose()
	win.RedrawWindow(view.window.Handle(), nil, 0, win.RDW_INVALIDATE|win.RDW_ALLCHILDREN|win.RDW_UPDATENOW)
	printWindow := windows.NewLazySystemDLL("user32.dll").NewProc("PrintWindow")
	const renderFullContent = 2
	if result, _, err := printWindow.Call(uintptr(view.window.Handle()), uintptr(canvas.HDC()), renderFullContent); result == 0 {
		return fmt.Errorf("снимок тестового окна: %w", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, bounds.Width, bounds.Height))
	for y := 0; y < bounds.Height; y++ {
		for x := 0; x < bounds.Width; x++ {
			pixel := win.GetPixel(canvas.HDC(), int32(x), int32(y))
			img.SetRGBA(x, y, color.RGBA{R: uint8(pixel), G: uint8(pixel >> 8), B: uint8(pixel >> 16), A: 255})
		}
	}
	file, err := os.Create(filepath.Join(directory, name))
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
