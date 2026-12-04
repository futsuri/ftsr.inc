package model

import (
	"errors"
	"strconv"
	"time"
)

func toggle(old bool, value *bool) bool {
	if value == nil {
		return !old
	}
	return *value
}
func (e *Engine) demonstrate(r Request) (any, error) {
	a := r.Args
	s := &e.state
	switch r.Operation {
	case "X05":
		s.Expanded = true
	case "X06":
		return map[string]string{"event": "В оригинальном пункте Настройки обработчик отсутствует", "result": "Новая модель использует отдельные параметры частоты дисплея A09 и интервала кадров A15"}, nil
	case "F04":
		if a.Enabled != nil {
			s.Viewing = *a.Enabled
		}
		s.Frame++
		return map[string]any{"frame": s.Frame, "source": "синтетический экран ftsr.inc", "width": s.Width, "height": s.Height}, nil
	case "F10":
		s.Monitor = false
	case "X01":
		s.Monitor = true
	case "F11":
		s.Keyboard = true
	case "F12":
		s.Mouse = true
	case "F13":
		s.CDTray = true
	case "F14":
		s.CDTray = false
	case "F30":
		s.Power = "сон"
	case "F31":
		s.Power = "выключен"
	case "F32":
		s.Power = "перезагрузка"
		e.rebootUntil = time.Now().Add(500 * time.Millisecond)
	case "F33":
		s.Width = 1280
		s.Height = 1024
	case "F34":
		s.Width = 1152
		s.Height = 864
	case "F35":
		s.Width = 1024
		s.Height = 768
	case "F36":
		s.Width = 800
		s.Height = 600
	case "F37":
		s.Locked = true
	case "F38":
		s.Cursor = true
	case "F39":
		s.Cursor = false
	case "F40":
		s.Keyboard = true
		s.Mouse = true
	case "F42":
		s.AntiManager = false
	case "F43":
		s.AntiManager = true
	case "F44":
		s.Keyboard = false
		s.Mouse = false
	case "F45":
		s.Load = []int{5, 35, 65, 20, 10}
	case "F46":
		s.PersistentLoad = toggle(s.PersistentLoad, a.Enabled)
		if !s.PersistentLoad {
			s.Load = nil
		}
	case "F47":
		return map[string]string{"event": "Учебное событие: неизвестная семантика оригинала", "result": "Безвредная демонстрация; ничего не передано и не исполнено"}, nil
	case "A02":
		s.Peripheral = toggle(s.Peripheral, a.Enabled)
	case "A03":
		s.StartMenu = true
	case "X02":
		s.StartMenu = false
	case "A04":
		s.Tray = toggle(s.Tray, a.Enabled)
	case "A05":
		s.Taskbar = toggle(s.Taskbar, a.Enabled)
	case "A06":
		s.Desktop = toggle(s.Desktop, a.Enabled)
	case "A07":
		s.Hotkeys = toggle(s.Hotkeys, a.Enabled)
	case "A08":
		s.Session = false
	case "A09":
		v, err := strconv.Atoi(a.Value)
		if err != nil || (v != 60 && v != 75 && v != 120 && v != 144) {
			return nil, errors.New("частота: 60, 75, 120 или 144 Гц")
		}
		s.RefreshHz = v
	case "A10":
		switch a.Value {
		case "1280x720":
			s.Width = 1280
			s.Height = 720
		case "1366x768":
			s.Width = 1366
			s.Height = 768
		case "1920x1080":
			s.Width = 1920
			s.Height = 1080
		default:
			return nil, errors.New("режим: 1280x720, 1366x768 или 1920x1080")
		}
	case "A14":
		s.Observing = toggle(s.Observing, a.Enabled)
	case "A15":
		v, err := strconv.Atoi(a.Value)
		if err != nil || v < 100 || v > 60000 {
			return nil, errors.New("интервал просмотра: 100–60000 мс")
		}
		s.FrameIntervalMS = v
	default:
		return nil, errors.New("операция не предназначена для агента")
	}
	return nil, nil
}

// Tick обновляет только виртуальные показатели по реальному таймеру приложения.
func (e *Engine) Tick(now time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := &e.state
	if !e.rebootUntil.IsZero() && !now.Before(e.rebootUntil) {
		s.Power = "включён"
		e.rebootUntil = time.Time{}
	}
	if s.Observing && now.Sub(e.lastNetwork) >= time.Second {
		e.sampleNetwork(now)
		s.Updated = now.UTC()
	}
	if (s.Viewing || s.PersistentLoad) && now.Sub(e.lastFrame) >= time.Duration(s.FrameIntervalMS)*time.Millisecond {
		e.lastFrame = now
		s.Frame++
		s.Updated = now.UTC()
		if s.PersistentLoad {
			s.Load = append(s.Load, int((s.Frame*17)%90)+5)
			if len(s.Load) > 40 {
				s.Load = s.Load[len(s.Load)-40:]
			}
		}
	}
}
