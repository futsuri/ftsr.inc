package ui

import (
	"complex/internal/model"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Field описывает только необходимые пользователю параметры действия.
type Field struct {
	Key, Label, Default string
	Options             []string
}

// ActionSpec задаёт видимые границы и форму действия до его выполнения.
type ActionSpec struct {
	Feature model.Feature
	Notice  string
	Fields  []Field
}

// Spec используется и GUI, и проверками полноты форм.
func Spec(id string) ActionSpec {
	f, _ := model.Lookup(id)
	s := ActionSpec{Feature: f, Notice: "Разрешённая локальная операция"}
	if strings.ContainsAny(f.Mode, "DU") {
		s.Notice = "Учебная имитация · состояние ОС не меняется"
	} else if strings.Contains(f.Mode, "L") {
		s.Notice = "Лабораторный сценарий · синтетические данные"
	}
	name := func(value string) {
		s.Fields = append(s.Fields, Field{"name", "Имя / идентификатор", value, nil})
	}
	p := func(value string) { s.Fields = append(s.Fields, Field{"path", "Учебный путь", value, nil}) }
	v := func(label string, values ...string) {
		s.Fields = append(s.Fields, Field{"value", label, values[0], values})
	}
	toggle := func(options ...string) {
		s.Fields = append(s.Fields, Field{"enabled", "Режим", options[0], options})
	}
	switch id {
	case "F05":
		toggle("Обновить один раз", "Начать наблюдение", "Остановить наблюдение")
	case "F02", "X03":
		name("Образцы")
	case "F03":
		name("Новый ресурс")
		p("empty")
	case "F09":
		name("demo-1")
	case "F15":
		s.Fields = append(s.Fields, Field{"text", "Сообщение в окне агента", "Здравствуйте, учебный узел!", nil})
	case "F17":
		name("owned-helper")
	case "F19", "F21":
		p(".")
	case "F20":
		p("samples/пример.txt")
		s.Fields = append(s.Fields, Field{"to", "Путь копии в учебной области Client", "empty/получен.txt", nil})
	case "F22":
		p("samples/пример.txt")
		s.Fields = append(s.Fields, Field{"to", "Новое учебное имя", "samples/переименован.txt", nil})
	case "F23":
		p("samples/переименован.txt")
	case "A01":
		p("empty/загрузка.txt")
	case "A09":
		v("Частота виртуального дисплея, Гц", "60", "75", "120", "144")
	case "A10":
		v("Разрешение виртуального дисплея", "1280x720", "1366x768", "1920x1080")
	case "A15":
		v("Интервал кадров, мс", "1000", "250", "500", "2000")
	case "F04":
		toggle("Один кадр", "Начать просмотр", "Остановить просмотр")
	case "A02", "A04", "A05", "A06", "A07", "A14", "F46":
		toggle("Переключить", "Включить", "Выключить")
	}
	return s
}

// FormArgs переводит ограниченную форму в типизированный контракт.
func FormArgs(values map[string]string) model.Args {
	a := model.Args{Name: values["name"], Path: values["path"], To: values["to"], Text: values["text"], Value: values["value"]}
	switch values["enabled"] {
	case "Включить", "Начать просмотр", "Начать наблюдение":
		b := true
		a.Enabled = &b
	case "Выключить", "Остановить просмотр", "Остановить наблюдение":
		b := false
		a.Enabled = &b
	}
	return a
}

// Summary формирует понятную карточку без технического JSON.
func Summary(s *model.State) string {
	if s == nil {
		return "Выберите доступный узел и обновите сведения."
	}
	return fmt.Sprintf("%s · %s\r\nИсточник: %s\r\nОбновлено: %s\r\nПитание модели: %s · экран: %d×%d, %d Гц\r\nКадр %d · интервал %d мс · просмотр %s · наблюдение %s\r\nВиртуальные ограничения: клавиатура %s · мышь %s · курсор %s · горячие клавиши %s\r\nВиртуальные состояния: лоток привода открыт %s · периферия ограничена %s · антидиспетчер %s\r\nРесурсов: %d · открытых учебных файлов: %d · своих процессов: %d", s.Name, s.Address, s.Source, s.Updated.Local().Format("15:04:05"), s.Power, s.Width, s.Height, s.RefreshHz, s.Frame, s.FrameIntervalMS, flagText(s.Viewing), flagText(s.Observing), flagText(s.Keyboard), flagText(s.Mouse), flagText(s.Cursor), flagText(s.Hotkeys), flagText(s.CDTray), flagText(s.Peripheral), flagText(s.AntiManager), len(s.Shares), len(s.OpenFiles), len(s.Processes))
}

// ValueNode — независимое дерево результатов, не выполняющее файлового ввода-вывода.
type ValueNode struct {
	Text     string
	Children []*ValueNode
}

var labels = map[string]string{"address": "Адрес", "mac": "MAC-адрес", "name": "Имя", "path": "Путь", "source": "Источник", "computer": "Компьютер", "user": "Учебный пользователь", "resources": "Ресурсы", "active_seconds": "Активность, с", "idle_seconds": "Бездействие, с", "rx_bytes": "Получено, байт", "tx_bytes": "Отправлено, байт", "updated": "Обновлено", "width_mm": "Ширина, мм", "height_mm": "Высота, мм", "ram_bytes": "Память, байт", "cpu": "Учебных ядер CPU", "arch": "Архитектура", "os": "ОС", "delivery": "Доставка", "event": "Событие", "result": "Результат", "frame": "Кадр", "width": "Ширина, px", "height": "Высота, px", "Directory": "Каталог", "Path": "Путь", "Size": "Размер, байт"}

// ResultsTree сохраняет Unicode, структуру и пустые состояния.
func ResultsTree(title string, value any) *ValueNode {
	b, err := json.Marshal(value)
	if err != nil {
		return &ValueNode{Text: title + ": ошибка отображения"}
	}
	var generic any
	if json.Unmarshal(b, &generic) != nil {
		return &ValueNode{Text: title + ": ошибка данных"}
	}
	return makeValueNode(title, generic)
}
func makeValueNode(title string, value any) *ValueNode {
	n := &ValueNode{Text: title}
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			label := labels[k]
			if label == "" {
				label = k
			}
			n.Children = append(n.Children, makeValueNode(label, v[k]))
		}
		if len(keys) == 0 {
			n.Text += " · пусто"
		}
	case []any:
		for i, item := range v {
			n.Children = append(n.Children, makeValueNode(fmt.Sprintf("Объект %d", i+1), item))
		}
		if len(v) == 0 {
			n.Text += " · пусто"
		}
	case bool:
		n.Text += ": " + flagText(v)
	case nil:
		n.Text += " · нет дополнительных данных"
	default:
		n.Text += ": " + fmt.Sprint(v)
	}
	return n
}

// FileResults показывает иерархию учебных каталогов без обращения к файловой системе GUI.
func FileResults(title string, value any) *ValueNode {
	b, err := json.Marshal(value)
	if err != nil {
		return ResultsTree(title, value)
	}
	var entries []struct {
		Path      string
		Directory bool
		Size      int64
	}
	if json.Unmarshal(b, &entries) != nil {
		return ResultsTree(title, value)
	}
	root := &ValueNode{Text: title}
	nodes := map[string]*ValueNode{"": root}
	for _, entry := range entries {
		parts := strings.Split(entry.Path, "/")
		current := ""
		parent := root
		for i, part := range parts {
			if current != "" {
				current += "/"
			}
			current += part
			n := nodes[current]
			if n == nil {
				label := part
				if i == len(parts)-1 && !entry.Directory {
					label += fmt.Sprintf(" · %d байт", entry.Size)
				}
				n = &ValueNode{Text: label}
				nodes[current] = n
				parent.Children = append(parent.Children, n)
			}
			parent = n
		}
	}
	if len(entries) == 0 {
		root.Text += " · пусто"
	}
	return root
}

func flagText(value bool) string {
	if value {
		return "да"
	}
	return "нет"
}

func monitorDelay(s model.State) time.Duration {
	delay := time.Duration(s.FrameIntervalMS) * time.Millisecond
	if delay < 100*time.Millisecond {
		delay = 100 * time.Millisecond
	}
	if !s.Viewing && !s.PersistentLoad {
		delay = time.Second
	}
	if s.Observing && delay > time.Second {
		delay = time.Second
	}
	return delay
}
