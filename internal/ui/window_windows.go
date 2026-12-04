package ui

import (
	"complex/internal/client"
	"complex/internal/model"
	"complex/internal/transport"
	"context"
	"fmt"
	"github.com/lxn/walk"
	d "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
	"sync"
	"time"
)

// Config передаёт GUI только принадлежащие приложению модели и контекст.
type Config struct {
	Role       string
	Address    string
	TokenFile  string
	Controller *client.Controller
	Engine     *model.Engine
	Context    context.Context
	Laboratory bool
}

// Run открывает видимое окно; фоновый ввод-вывод не выполняется в GUI-потоке.
func Run(config Config) error {
	if config.Role == "Server" {
		return runServer(config)
	}
	return runClient(config)
}

type formRow struct {
	pane  *walk.Composite
	label *walk.Label
	edit  *walk.LineEdit
	combo *walk.ComboBox
}

func runClient(config Config) error {
	ctx, cancel := context.WithCancel(config.Context)
	defer cancel()
	c := config.Controller
	var workers sync.WaitGroup
	var w *walk.MainWindow
	var nodesView *walk.TableView
	var sectionCombo, actionCombo *walk.ComboBox
	var notice, status *walk.TextLabel
	var detail *walk.TextEdit
	var execute, scanButton *walk.PushButton
	var targetCount *walk.Label
	var frame *walk.CustomWidget
	var profileName, profileAddress, profileToken, startAddress, endAddress, filter *walk.LineEdit
	var discoveryMode *walk.ComboBox
	var periodic, sound *walk.CheckBox
	var interval *walk.NumberEdit
	var progress *walk.ProgressBar
	nodes := &nodeTable{checked: map[string]bool{}}
	results := &rowsTable{}
	journal := &rowsTable{}
	tree := &resultTree{}
	fields := map[string]*formRow{}
	fieldWidgets := []d.Widget{}
	for _, key := range []string{"name", "path", "to", "text", "value", "enabled"} {
		row := &formRow{}
		fields[key] = row
		widgets := []d.Widget{d.Label{AssignTo: &row.label, MinSize: d.Size{Width: 136}}}
		if key == "value" || key == "enabled" {
			widgets = append(widgets, d.ComboBox{AssignTo: &row.combo, Editable: key == "value", StretchFactor: 1})
		} else {
			widgets = append(widgets, d.LineEdit{AssignTo: &row.edit, MaxLength: 2048, StretchFactor: 1})
		}
		fieldWidgets = append(fieldWidgets, d.Composite{AssignTo: &row.pane, Layout: d.HBox{MarginsZero: true}, Children: widgets})
	}
	sections := Sections()
	sectionNames := []string{}
	for _, s := range sections {
		sectionNames = append(sectionNames, s.Name)
	}
	activeIDs := []string{}
	var scanCancel context.CancelFunc
	generation := 0
	busy := false
	notifications := newNotificationCursor(time.Now().UTC())
	currentID := func() string {
		if actionCombo == nil {
			return ""
		}
		i := actionCombo.CurrentIndex()
		if i < 0 || i >= len(activeIDs) {
			return ""
		}
		return activeIDs[i]
	}
	currentNode := func() *client.Node {
		if nodesView == nil {
			return nil
		}
		i := nodesView.CurrentIndex()
		if i < 0 || i >= len(nodes.rows) {
			return nil
		}
		n := nodes.rows[i]
		return &n
	}
	syncUI := func(fn func()) {
		if ctx.Err() == nil && w != nil {
			w.Synchronize(func() {
				if ctx.Err() == nil && !w.IsDisposed() {
					fn()
				}
			})
		}
	}
	updateAvailability := func() {
		if execute == nil {
			return
		}
		targets := nodes.targets(nodesView.CurrentIndex())
		targetCount.SetText(fmt.Sprintf("Выбрано станций: %d", len(targets)))
		enabled := !busy && len(targets) > 0 && currentID() != ""
		for _, n := range targets {
			enabled = enabled && n.Online
		}
		execute.SetEnabled(enabled)
	}
	showDetail := func() {
		if detail == nil {
			return
		}
		n := currentNode()
		if n == nil {
			detail.SetText(Summary(nil))
		} else {
			detail.SetText(fmt.Sprintf("%s · %s · %.1f мс\r\n", n.Name, n.Address, n.LatencyMS) + "Ошибка: " + n.LastError + "\r\n" + Summary(n.State))
		}
		if currentID() == "F05" && n != nil && n.State != nil {
			tree.reset([]*ValueNode{ResultsTree(n.Name, model.NetworkStats(*n.State))})
		}
		if frame != nil {
			frame.Invalidate()
		}
		updateAvailability()
	}
	refreshJournal := func() {
		if filter == nil {
			return
		}
		journal.rows = nil
		for _, e := range c.Events(filter.Text()) {
			journal.rows = append(journal.rows, []string{e.Time.Local().Format("02.01 15:04:05"), e.Node, e.Action, e.Result})
		}
		journal.PublishRowsReset()
	}
	refresh := func() {
		selected := ""
		if n := currentNode(); n != nil {
			selected = n.Address
		}
		nodes.rows = c.Nodes()
		nodes.PublishRowsReset()
		for i, n := range nodes.rows {
			if n.Address == selected {
				nodesView.SetCurrentIndex(i)
				break
			}
		}
		if nodesView.CurrentIndex() < 0 && len(nodes.rows) > 0 {
			nodesView.SetCurrentIndex(0)
		}
		showDetail()
		refreshJournal()

		if notifications.consumeEvents(c.Events(""), sound.Checked()) {
			win.MessageBeep(0x40)
		}

	}
	updateForm := func() {
		if notice == nil {
			return
		}
		spec := Spec(currentID())
		notice.SetText(spec.Notice + " · " + spec.Feature.Expected)
		for _, row := range fields {
			if row.pane != nil {
				row.pane.SetVisible(false)
			}
		}
		for _, f := range spec.Fields {
			row := fields[f.Key]
			row.label.SetText(f.Label)
			if row.edit != nil {
				row.edit.SetText(f.Default)
			} else {
				row.combo.SetModel(f.Options)
				row.combo.SetCurrentIndex(0)
				if row.combo.Editable() {
					row.combo.SetText(f.Default)
				}
			}
			row.pane.SetVisible(true)
		}
		updateAvailability()
	}
	setActions := func() {
		if sectionCombo == nil || actionCombo == nil {
			return
		}
		index := sectionCombo.CurrentIndex()
		if index < 0 || index >= len(sections) {
			return
		}
		activeIDs = nil
		names := []string{}
		for _, id := range sections[index].IDs {
			if id[0] == 'N' && id != "N01" && id != "N07" && id != "N12" {
				continue
			}
			f, _ := model.Lookup(id)
			activeIDs = append(activeIDs, id)
			names = append(names, f.Name)
		}
		actionCombo.SetModel(names)
		actionCombo.SetCurrentIndex(0)
		updateForm()
	}
	startScan := func() {
		if scanCancel != nil {
			scanCancel()
			scanCancel = nil
			generation++
			scanButton.SetText("Начать поиск")
			status.SetText("Поиск отменён")
			return
		}
		start, end := startAddress.Text(), endAddress.Text()
		if discoveryMode.CurrentIndex() == 0 {
			start = "0.0.0.0"
			end = "255.255.255.255"
		}
		if _, _, err := client.Range(start, end); err != nil {
			status.SetText(err.Error())
			return
		}
		c.SetPreferences(sound.Checked(), int(interval.Value()))
		repeat := periodic.Checked()
		scanCtx, stop := context.WithCancel(ctx)
		scanCancel = stop
		generation++
		version := generation
		scanButton.SetText("Остановить поиск")
		status.SetText("Опрос зарегистрированных узлов…")
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer stop()
			var err error
			for {
				err = c.Scan(scanCtx, start, end, func(done, total int) {
					syncUI(func() {
						if version == generation {
							progress.SetRange(0, total)
							progress.SetValue(done)
							refresh()
						}
					})
				})
				if err != nil || !repeat {
					break
				}
				err = c.WaitInterval(scanCtx)
				if err != nil {
					break
				}
			}
			syncUI(func() {
				if version != generation {
					return
				}
				scanCancel = nil
				scanButton.SetText("Начать поиск")
				if err != nil {
					status.SetText("Поиск остановлен")
				} else {
					status.SetText("Поиск завершён · только зарегистрированные узлы")
				}
				refresh()
			})
		}()
	}
	perform := func() {
		id := currentID()
		if id == "" {
			return
		}
		values := map[string]string{}
		for _, f := range Spec(id).Fields {
			row := fields[f.Key]
			if row.edit != nil {
				values[f.Key] = row.edit.Text()
			} else {
				values[f.Key] = row.combo.Text()
			}
		}
		args := FormArgs(values)
		targets := nodes.targets(nodesView.CurrentIndex())
		busy = true
		updateAvailability()
		status.SetText("Выполняется: " + Spec(id).Feature.Name)
		workers.Add(1)
		go func() {
			defer workers.Done()
			rows := [][]string{}
			trees := []*ValueNode{}
			var expanded *model.State
			for _, n := range targets {
				if ctx.Err() != nil {
					break
				}
				out, err := c.Action(ctx, n.Address, id, args)
				if id == "X05" && out.OK && expanded == nil {
					expanded = out.State
				}
				result := "Выполнено"
				if err != nil {
					result = err.Error()
				} else if !out.OK {
					result = out.Error
				}
				if out.Notice != "" {
					result += " · " + out.Notice
				}
				rows = append(rows, []string{n.Name, result, out.Mode})
				if id == "F19" || id == "F21" {
					trees = append(trees, FileResults(n.Name, out.Data))
				} else {
					trees = append(trees, ResultsTree(n.Name, out.Data))
				}
			}
			syncUI(func() {
				results.rows = rows
				results.PublishRowsReset()
				tree.reset(trees)
				busy = false
				status.SetText("Завершено · результаты по каждому узлу ниже")
				if expanded != nil {
					if err := showExpanded(w, expanded); err != nil {
						status.SetText("Не удалось открыть учебный экран: " + err.Error())
					}
				}
				refresh()
			})
		}()
	}
	savedSound, savedInterval := c.Preferences()
	registration := d.GroupBox{Title: "Зарегистрировать локальный узел", Layout: d.VBox{}, Children: []d.Widget{d.LineEdit{AssignTo: &profileName, Text: "Учебный узел", CueBanner: "Имя учебного узла", MaxLength: 80}, d.LineEdit{AssignTo: &profileAddress, CueBanner: "127.0.0.1:порт", MaxLength: 80}, d.LineEdit{AssignTo: &profileToken, CueBanner: "Путь к файлу токена Server", MaxLength: 1024}, d.PushButton{Text: "Добавить доверенный узел", OnClicked: func() {
		if _, err := transport.ReadToken(profileToken.Text()); err != nil {
			status.SetText("Файл доверия: " + err.Error())
			return
		}
		err := c.Register(client.Node{Name: profileName.Text(), Address: profileAddress.Text(), TokenFile: profileToken.Text()})
		if err == nil {
			err = c.Save()
		}
		if err != nil {
			status.SetText(err.Error())
		} else {
			status.SetText("Узел зарегистрирован. Выполните поиск.")
			refresh()
		}
	}}}}
	left := d.ScrollView{Layout: d.VBox{Spacing: 10}, Children: []d.Widget{
		d.Composite{Layout: d.HBox{MarginsZero: true}, Children: []d.Widget{
			d.PushButton{AssignTo: &scanButton, Text: "Начать поиск", OnClicked: startScan},
			d.ProgressBar{AssignTo: &progress, StretchFactor: 1},
		}},
		d.TableView{AssignTo: &nodesView, Model: nodes, CheckBoxes: true, AlternatingRowBG: true, LastColumnStretched: true, MinSize: d.Size{Height: 140}, OnCurrentIndexChanged: showDetail, Columns: []d.TableViewColumn{{Title: "Узел", Width: 132}, {Title: "Адрес", Width: 110}, {Title: "Связь", Width: 80}, {Title: "Отклик", Width: 65}}},
		d.TextLabel{Text: "Отметьте несколько узлов для группового действия.", MinSize: d.Size{Width: 100}, TextColor: muted},
		d.GroupBox{Title: "Поиск по учебному реестру", Layout: d.VBox{}, Children: []d.Widget{d.ComboBox{AssignTo: &discoveryMode, Model: []string{"Широковещательная модель: зарегистрированные узлы", "Поиск в учебном диапазоне IPv4"}, CurrentIndex: 0}, d.Label{Text: "Фильтр IPv4. Реальная сеть не перебирается."}, d.LineEdit{AssignTo: &startAddress, Text: "127.0.0.1"}, d.LineEdit{AssignTo: &endAddress, Text: "127.255.255.254"}, d.CheckBox{AssignTo: &periodic, Text: "Периодический поиск"},
			// Walk ожидает float64 в свойствах NumberEdit, даже если поле отображает целые числа.
			d.NumberEdit{AssignTo: &interval, MinValue: 100, MaxValue: 60000, Value: float64(savedInterval), Suffix: " мс"},
			d.CheckBox{AssignTo: &sound, Text: "Звук появления / потери узла", Checked: savedSound},
			d.PushButton{Text: "Сохранить настройки", OnClicked: func() {
				c.SetPreferences(sound.Checked(), int(interval.Value()))
				if err := c.Save(); err != nil {
					status.SetText(err.Error())
				} else {
					status.SetText("Настройки сохранены без содержимого токенов")
				}
			}}}},
	}}
	tabs := d.TabWidget{Pages: []d.TabPage{
		{Title: "Результаты", Layout: d.VBox{}, Children: []d.Widget{d.TableView{Model: results, AlternatingRowBG: true, MinSize: d.Size{Height: 110}, Columns: []d.TableViewColumn{{Title: "Узел", Width: 140}, {Title: "Результат / граница реализации", Width: 600}, {Title: "Режим", Width: 60}}}, d.TreeView{Model: tree, MinSize: d.Size{Height: 130}, StretchFactor: 2}}},
		{Title: "Сведения об узле", Layout: d.VBox{}, Children: []d.Widget{d.TextEdit{AssignTo: &detail, ReadOnly: true, VScroll: true}}},
		{Title: "Учебный экран", Layout: d.VBox{}, Children: []d.Widget{d.Label{Text: "Учебная имитация. Реальный рабочий стол не снимается."}, d.CustomWidget{AssignTo: &frame, MinSize: d.Size{Height: 230}, PaintMode: d.PaintBuffered, InvalidatesOnResize: true, Paint: func(canvas *walk.Canvas, bounds walk.Rectangle) error {
			var s *model.State
			if n := currentNode(); n != nil {
				s = n.State
			}
			return paintPreview(canvas, frame, s)
		}}}},
		{Title: "Журнал", Layout: d.VBox{}, Children: []d.Widget{d.LineEdit{AssignTo: &filter, CueBanner: "Фильтр событий", OnTextChanged: refreshJournal}, d.TableView{Model: journal, AlternatingRowBG: true, Columns: []d.TableViewColumn{{Title: "Время", Width: 115}, {Title: "Узел", Width: 130}, {Title: "Действие", Width: 140}, {Title: "Результат", Width: 160}}}}},
	}}
	right := d.ScrollView{Layout: d.VBox{Spacing: 10}, Children: []d.Widget{d.Label{AssignTo: &targetCount, Text: "Выбрано станций: 0", TextColor: muted}, d.ComboBox{AssignTo: &sectionCombo, Model: sectionNames, OnCurrentIndexChanged: setActions}, d.ComboBox{AssignTo: &actionCombo, OnCurrentIndexChanged: updateForm}, d.TextLabel{AssignTo: &notice, MinSize: d.Size{Width: 100}, TextColor: muted}, d.Composite{Layout: d.VBox{MarginsZero: true}, Children: fieldWidgets}, d.PushButton{AssignTo: &execute, Text: "Выполнить для выбранных узлов", Enabled: false, OnClicked: perform}, tabs}}
	configWindow := d.MainWindow{
		AssignTo: &w, Title: brand + " · Лаборатория станций", Size: d.Size{Width: 880, Height: 680},
		MinSize: d.Size{Width: 420, Height: 310}, Font: uiFont, Background: surface,
		Layout: d.VBox{MarginsZero: true, Spacing: 0},
		Children: []d.Widget{
			brandHeader("Client · Лаборатория станций"),
			d.TabWidget{Pages: []d.TabPage{
				{Title: "Станции", Layout: d.VBox{MarginsZero: true}, Children: []d.Widget{left}},
				{Title: "Действия", Layout: d.VBox{MarginsZero: true}, Children: []d.Widget{right}},
				{Title: "Доверие", Layout: d.VBox{}, Children: []d.Widget{registration, d.VSpacer{}}},
			}},
			d.Composite{Layout: d.VBox{Margins: d.Margins{Left: 14, Right: 14, Top: 7, Bottom: 7}}, Children: []d.Widget{
				d.TextLabel{AssignTo: &status, MinSize: d.Size{Width: 100}, TextColor: muted, Text: "Начните поиск или добавьте узел на вкладке «Доверие»."},
			}},
		},
	}
	if err := configWindow.Create(); err != nil {
		return err
	}
	defer w.Dispose()
	if err := fitWindow(w); err != nil {
		return err
	}
	w.Closing().Attach(func(canceled *bool, reason walk.CloseReason) {
		cancel()
		if scanCancel != nil {
			scanCancel()
		}
	})
	nodes.changed = updateAvailability
	updatePreferences := func() { c.SetPreferences(sound.Checked(), int(interval.Value())) }
	interval.ValueChanged().Attach(updatePreferences)
	sound.CheckedChanged().Attach(updatePreferences)
	sectionCombo.SetCurrentIndex(0)
	setActions()
	refresh()
	for _, event := range c.Events("") {
		if event.Action == "ошибка журнала" || event.Action == "ошибка настроек" {
			status.SetText("Пропущены некорректные записи; подробности на вкладке Журнал.")
			break
		}
	}

	workers.Add(1)
	go func() {
		defer workers.Done()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		last := map[string]time.Time{}
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				for _, n := range c.Nodes() {
					if n.State == nil || !(n.State.Viewing || n.State.Observing || n.State.PersistentLoad) {
						continue
					}
					if now.Sub(last[n.Address]) < monitorDelay(*n.State) {
						continue
					}
					last[n.Address] = now
					_, _ = c.Action(ctx, n.Address, "N12", model.Args{})
					syncUI(refresh)
				}
			}
		}
	}()
	w.Run()
	cancel()
	if scanCancel != nil {
		scanCancel()
	}
	workers.Wait()
	return nil
}

func showExpanded(owner walk.Form, state *model.State) error {
	var dialog *walk.Dialog
	var screen *walk.CustomWidget
	settings := d.Dialog{AssignTo: &dialog, Title: brand + " · Учебный экран", Size: d.Size{Width: 820, Height: 600}, MinSize: d.Size{Width: 360, Height: 260}, Layout: d.VBox{}, Children: []d.Widget{d.TextLabel{Text: "Синтетический кадр · " + state.Name, NoPrefix: true, MinSize: d.Size{Width: 100}}, d.CustomWidget{AssignTo: &screen, PaintMode: d.PaintBuffered, InvalidatesOnResize: true, MinSize: d.Size{Height: 140}, Paint: func(canvas *walk.Canvas, bounds walk.Rectangle) error {
		return paintPreview(canvas, screen, state)
	}}, d.PushButton{Text: "Закрыть просмотр", OnClicked: func() { dialog.Accept() }}}}
	_, err := settings.Run(owner)
	return err
}
