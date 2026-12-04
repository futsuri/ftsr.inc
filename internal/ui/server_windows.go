package ui

import (
	"complex/internal/model"
	"context"
	"time"

	"github.com/lxn/walk"
	d "github.com/lxn/walk/declarative"
)

type serverView struct {
	window      *walk.MainWindow
	panel       *walk.TabWidget
	status      *walk.TextLabel
	address     *walk.TextLabel
	token       *walk.LineEdit
	message     *walk.TextEdit
	detail      *walk.TextEdit
	frame       *walk.CustomWidget
	reset, stop *walk.PushButton
	snapshot    model.State
}

func newServerView(config Config, reset, stop func()) (*serverView, error) {
	view := &serverView{snapshot: config.Engine.Snapshot()}
	form := d.MainWindow{
		AssignTo: &view.window, Title: brand + " · Видимый учебный агент",
		Size: d.Size{Width: 820, Height: 650}, MinSize: d.Size{Width: 420, Height: 310},
		Font: uiFont, Background: surface, Layout: d.VBox{MarginsZero: true, Spacing: 0},
		Children: []d.Widget{
			brandHeader("Server · Локальный агент"),
			d.Composite{Layout: d.VBox{Margins: d.Margins{Left: 14, Right: 14, Top: 7, Bottom: 7}, Spacing: 4}, Children: []d.Widget{
				d.TextLabel{AssignTo: &view.address, Text: "Адрес · " + config.Address, NoPrefix: true,
					MinSize: d.Size{Width: 140}, Font: d.Font{Family: "Segoe UI", PointSize: 10, Bold: true}},
				d.TextLabel{AssignTo: &view.status, Text: "Агент запущен", TextColor: muted, MinSize: d.Size{Width: 100}},
			}},
			d.TabWidget{AssignTo: &view.panel, Pages: []d.TabPage{
				{Title: "Учебный экран", Layout: d.VBox{MarginsZero: true}, Children: []d.Widget{
					d.ScrollView{Layout: d.VBox{Spacing: 8}, Children: []d.Widget{
						d.TextLabel{Text: "Синтетический экран · действия изменяют только учебную модель.", MinSize: d.Size{Width: 100}, TextColor: muted},
						d.CustomWidget{AssignTo: &view.frame, MinSize: d.Size{Height: 150}, StretchFactor: 2, PaintMode: d.PaintBuffered, InvalidatesOnResize: true,
							Paint: func(canvas *walk.Canvas, _ walk.Rectangle) error {
								return paintPreview(canvas, view.frame, &view.snapshot)
							}},
						d.Label{Text: "Доставленное сообщение", Font: d.Font{Family: "Segoe UI", PointSize: 11, Bold: true}},
						d.TextEdit{AssignTo: &view.message, ReadOnly: true, VScroll: true, MinSize: d.Size{Height: 57}},
					}},
				}},
				{Title: "Сведения", Layout: d.VBox{}, Children: []d.Widget{
					d.Label{Text: "Файл локального доверия"},
					d.LineEdit{AssignTo: &view.token, Text: config.TokenFile, ReadOnly: true},
					d.TextEdit{AssignTo: &view.detail, ReadOnly: true, VScroll: true, MinSize: d.Size{Height: 85}, StretchFactor: 2},
				}},
			}},
			d.Composite{Layout: d.HBox{Margins: d.Margins{Left: 14, Right: 14, Top: 8, Bottom: 8}, Spacing: 8}, Children: []d.Widget{
				d.PushButton{AssignTo: &view.reset, Text: "Сбросить модель", OnClicked: reset},
				d.HSpacer{},
				d.PushButton{AssignTo: &view.stop, Text: "Остановить агент", OnClicked: stop},
			}},
		},
	}
	if err := form.Create(); err != nil {
		return nil, err
	}
	if err := fitWindow(view.window); err != nil {
		view.window.Dispose()
		return nil, err
	}
	view.refresh(view.snapshot)
	return view, nil
}

func (view *serverView) refresh(snapshot model.State) {
	view.snapshot = snapshot
	message := snapshot.Message
	if message == "" {
		message = "Сообщений пока нет."
	}
	if view.message.Text() != message {
		view.message.SetText(message)
	}
	detail := Summary(&view.snapshot)
	if view.detail.Text() != detail {
		view.detail.SetText(detail)
	}
	view.frame.Invalidate()
}

func runServer(config Config) error {
	view, err := openServerView(config)
	if err != nil {
		return err
	}
	defer view.window.Dispose()
	view.window.Run()
	return nil
}

func openServerView(config Config) (*serverView, error) {
	ctx, cancel := context.WithCancel(config.Context)
	var view *serverView
	var err error
	view, err = newServerView(config, func() {
		go func() {
			out := config.Engine.Execute(ctx, model.Request{Operation: "X04"})
			if ctx.Err() == nil {
				view.window.Synchronize(func() {
					if ctx.Err() != nil {
						return
					}
					if !out.OK {
						view.status.SetText(out.Error)
					} else {
						view.status.SetText("Учебное состояние сброшено")
					}
					view.refresh(config.Engine.Snapshot())
				})
			}
		}()
	}, func() { view.window.Close() })
	if err != nil {
		cancel()
		return nil, err
	}
	w := view.window
	w.Closing().Attach(func(*bool, walk.CloseReason) { cancel() })
	w.Disposing().Attach(func() { cancel() })
	go func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.Synchronize(func() {
					if ctx.Err() == nil && !w.IsDisposed() {
						view.refresh(config.Engine.Snapshot())
					}
				})
			}
		}
	}()
	return view, nil
}
