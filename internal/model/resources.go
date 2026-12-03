package model

import (
	"complex/internal/sandbox"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"
)

func (e *Engine) resources(r Request) (any, error) {
	a := r.Args
	if len(a.Text) > 2048 || len(a.Name) > 80 || len(a.Path) > 240 || len(a.To) > 240 || len(a.Value) > 80 {
		return nil, errors.New("параметры превышают лимит")
	}
	switch r.Operation {
	case "F01":
		return maps.Clone(e.state.Shares), nil
	case "F02":
		if _, ok := e.state.Shares[a.Name]; !ok {
			return nil, errors.New("ресурс не найден")
		}
		delete(e.state.Shares, a.Name)
	case "F03":
		if e.box == nil {
			return nil, errors.New("учебная область недоступна")
		}
		if strings.TrimSpace(a.Name) == "" || strings.ContainsAny(a.Name, "/\\:") {
			return nil, errors.New("нужно уникальное имя ресурса")
		}
		if len(e.state.Shares) >= 16 {
			return nil, errors.New("лимит ресурсов")
		}
		if _, ok := e.state.Shares[a.Name]; ok {
			return nil, errors.New("ресурс уже существует")
		}
		if err := e.box.CheckDirectory(a.Path); err != nil {
			return nil, err
		}
		e.state.Shares[a.Name] = a.Path
	case "X03":
		v, ok := e.state.Shares[a.Name]
		if !ok {
			return nil, errors.New("ресурс не найден")
		}
		return map[string]string{"name": a.Name, "path": v, "source": "виртуальная публикация"}, nil
	case "F05":
		return []map[string]any{{"name": "DEMO-NET", "mac": "02:00:00:00:00:01", "rx_bytes": 1024 + e.state.Frame*64, "tx_bytes": 512 + e.state.Frame*32, "source": "синтетические счётчики", "updated": time.Now().UTC()}}, nil
	case "F07":
		return []map[string]any{{"computer": "DEMO-01", "user": "УЧЕБНЫЙ", "resources": len(e.state.OpenFiles), "active_seconds": 30, "idle_seconds": 0}}, nil
	case "F08":
		return maps.Clone(e.state.OpenFiles), nil
	case "F09":
		if _, ok := e.state.OpenFiles[a.Name]; !ok {
			return nil, errors.New("виртуальный дескриптор не найден")
		}
		delete(e.state.OpenFiles, a.Name)
	case "F15":
		if strings.TrimSpace(a.Text) == "" {
			return nil, errors.New("пустое сообщение")
		}
		e.state.Message = a.Text
		return map[string]string{"delivery": "доставлено в модель видимого агента"}, nil
	case "F16":
		if !e.laboratory && e.helper != nil && !e.helper.Running() {
			delete(e.state.Processes, "owned-helper")
		}
		return maps.Clone(e.state.Processes), nil
	case "F17":
		if e.laboratory {
			if a.Name != "owned-helper" {
				return nil, errors.New("чужой процесс недоступен")
			}
			delete(e.state.Processes, "owned-helper")
			return nil, nil
		}
		if a.Name != "owned-helper" {
			return nil, errors.New("чужой процесс недоступен")
		}
		if e.helper == nil || !e.helper.Running() {
			return nil, errors.New("свой помощник не запущен")
		}
		if err := e.helper.Stop(); err != nil {
			return nil, err
		}
		delete(e.state.Processes, "owned-helper")
	case "F18":
		if a != (Args{}) {
			return nil, errors.New("пути, команды и аргументы не принимаются")
		}
		if e.laboratory {
			e.state.Processes["owned-helper"] = "Виртуальный помощник · сетевой режим"
			return nil, nil
		}
		if e.helper == nil {
			return nil, errors.New("помощник недоступен")
		}
		pid, err := e.helper.Start()
		if err != nil {
			return nil, err
		}
		e.state.Processes["owned-helper"] = fmt.Sprintf("Встроенный учебный помощник · PID %d", pid)
	case "F19", "F20", "F21", "F22", "F23", "A01":
		if e.box == nil {
			return nil, errors.New("учебная область недоступна")
		}
		switch r.Operation {
		case "F19":
			p := a.Path
			if p == "" {
				p = "."
			}
			return e.box.Tree(p)
		case "F20":
			return e.box.Read(a.Path)
		case "F21":
			p := a.Path
			if p == "" {
				p = "."
			}
			return e.box.List(p)
		case "F22":
			return nil, e.box.Rename(a.Path, a.To)
		case "F23":
			return nil, e.box.Remove(a.Path)
		case "A01":
			if a.Text != "" && a.Text != sandbox.Content {
				return nil, errors.New("допустим только фиксированный синтетический файл")
			}
			return nil, e.box.Upload(a.Path)
		}
	case "A11":
		return map[string]any{"name": "DEMO Display", "width_mm": 530, "height_mm": 300, "source": "синтетический профиль"}, nil
	case "A12":
		return map[string]any{"os": "Учебная Windows", "arch": "amd64", "cpu": 4, "ram_bytes": 8589934592, "source": "синтетический профиль"}, nil
	case "A13":
		return []string{"DEMO Display", "DEMO Keyboard", "DEMO Network"}, nil
	default:
		return e.demonstrate(r)
	}
	return nil, nil
}
