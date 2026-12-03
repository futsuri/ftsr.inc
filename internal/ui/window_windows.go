package ui

import (
	"github.com/lxn/walk"
	d "github.com/lxn/walk/declarative"
)

// Run открывает видимое окно нового приложения.
func Run(role string) error {
	var window *walk.MainWindow
	config := d.MainWindow{AssignTo: &window, Title: "Complex · " + role, MinSize: d.Size{Width: 900, Height: 640}, Layout: d.VBox{}, Children: []d.Widget{
		d.Label{Text: "COMPLEX / УЧЕБНАЯ ЛАБОРАТОРИЯ", Font: d.Font{PointSize: 18, Bold: true}},
		d.Label{Text: "Видимый агент. Только разрешённые локальные сценарии."},
		d.PushButton{Text: "Закрыть", OnClicked: func() { window.Close() }},
	}}
	if err := config.Create(); err != nil {
		return err
	}
	window.Run()
	return nil
}
