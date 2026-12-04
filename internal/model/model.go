package model

import (
	"complex/internal/helper"
	"complex/internal/sandbox"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Feature связывает стабильный ID с видимой границей реализации.
type Feature struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Mode     string `json:"mode"`
	Expected string `json:"expected"`
}

//go:embed catalog.json
var catalogData []byte

// Catalog возвращает независимый каталог для UI и проверок матрицы.
func Catalog() []Feature {
	var out []Feature
	if err := json.Unmarshal(catalogData, &out); err != nil {
		panic(err)
	}
	return out
}

// Lookup находит только явно утверждённые операции.
func Lookup(id string) (Feature, bool) {
	for _, f := range Catalog() {
		if f.ID == id {
			return f, true
		}
	}
	return Feature{}, false
}

// Args содержит фиксированные параметры безопасных операций; команды ОС здесь отсутствуют.
type Args struct {
	Name    string `json:"name,omitempty"`
	Path    string `json:"path,omitempty"`
	To      string `json:"to,omitempty"`
	Text    string `json:"text,omitempty"`
	Value   string `json:"value,omitempty"`
	Enabled *bool  `json:"enabled,omitempty"`
}

// Request — единственный тип запроса версии 1.
type Request struct {
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Token     string `json:"token"`
	Operation string `json:"operation"`
	Args      Args   `json:"args"`
}

// Response никогда не отражает токен или неограниченный входной текст.
type Response struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	Mode    string `json:"mode,omitempty"`
	Notice  string `json:"notice,omitempty"`
	State   *State `json:"state,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// State описывает исключительно учебную станцию; реальная ОС не изменяется.
type State struct {
	NetworkRX       uint64
	NetworkTX       uint64
	NetworkUpdated  time.Time
	Expanded        bool
	Viewing         bool
	CDTray          bool
	Name            string
	Address         string
	Source          string
	Updated         time.Time
	Message         string
	Power           string
	Monitor         bool
	Keyboard        bool
	Mouse           bool
	Tray            bool
	Taskbar         bool
	Desktop         bool
	StartMenu       bool
	Locked          bool
	Cursor          bool
	AntiManager     bool
	Peripheral      bool
	Hotkeys         bool
	Width           int
	Height          int
	RefreshHz       int
	FrameIntervalMS int
	Observing       bool
	Frame           uint64
	Load            []int
	PersistentLoad  bool
	Session         bool
	Shares          map[string]string
	OpenFiles       map[string]string
	Processes       map[string]string
}

// Engine владеет состоянием одного агента. Snapshot всегда возвращает копию.
type Engine struct {
	laboratory  bool
	mu          sync.Mutex
	state       State
	box         *sandbox.Box
	helper      *helper.Process
	lastFrame   time.Time
	lastNetwork time.Time
	rebootUntil time.Time
}

// New создаёт независимый экземпляр модели.
func New(name string) *Engine { e := &Engine{}; e.reset(name); return e }
func (e *Engine) reset(name string) {
	e.state = State{Name: name, Address: "127.0.0.1", Source: "Синтетический профиль", Updated: time.Now().UTC(), Power: "включён", Monitor: true, Tray: true, Taskbar: true, Desktop: true, Session: true, Width: 1280, Height: 720, RefreshHz: 60, FrameIntervalMS: 1000, Shares: map[string]string{"Образцы": "samples"}, OpenFiles: map[string]string{"demo-1": "samples/пример.txt"}, Processes: map[string]string{}}
	e.resetNetwork()
}
func (e *Engine) snapshot() State {
	b, _ := json.Marshal(e.state)
	var s State
	_ = json.Unmarshal(b, &s)
	return s
}

// Snapshot безопасен при одновременном опросе из GUI и транспорта.
func (e *Engine) Snapshot() State { e.mu.Lock(); defer e.mu.Unlock(); return e.snapshot() }

// Execute не выполняет произвольных команд и отклоняет не реализованные ID.
func (e *Engine) Execute(ctx context.Context, r Request) Response {
	if err := ctx.Err(); err != nil {
		return Response{Version: 1, ID: r.ID, Error: "отменено"}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if ctx.Err() != nil {
		return Response{Version: 1, ID: r.ID, Error: "отменено"}
	}
	out := Response{Version: 1, ID: r.ID}
	f, ok := Lookup(r.Operation)
	if !ok {
		out.Error = "неизвестная операция"
		return out
	}
	out.Mode = f.Mode
	if strings.ContainsAny(f.Mode, "DU") {
		out.Notice = "Учебная имитация; ОС не изменена"
	} else if strings.Contains(f.Mode, "L") {
		out.Notice = "Синтетические данные / выделенная учебная область"
	}
	for _, value := range []string{r.Args.Name, r.Args.Path, r.Args.To, r.Args.Text, r.Args.Value} {
		if strings.IndexByte(value, 0) >= 0 {
			out.Error = "нулевой символ в параметрах запрещён"
			return out
		}
	}
	switch r.Operation {
	case "N01":
		if e.laboratory {
			out.Error = "реальная диагностика недоступна по сети"
			return out
		}
		name, err := os.Hostname()
		if err != nil {
			out.Error = "имя узла недоступно"
			return out
		}
		out.Data = map[string]any{"name": name, "address": "127.0.0.1", "os": runtime.GOOS, "arch": runtime.GOARCH, "source": "локальная read-only диагностика"}
	case "N07", "N12":
	case "X04":
		if e.helper != nil {
			if err := e.helper.Stop(); err != nil {
				out.Error = "не удалось остановить помощник"
				return out
			}
		}
		e.reset(e.state.Name)
		e.rebootUntil = time.Time{}
		e.lastFrame = time.Time{}
	default:
		data, err := e.resources(r)
		if err != nil {
			out.Error = err.Error()
			return out
		}
		out.Data = data
	}
	e.state.Updated = time.Now().UTC()
	s := e.snapshot()
	out.State = &s
	out.OK = true
	return out
}

// ErrInvalidPort обозначает порт вне числового диапазона TCP.
var ErrInvalidPort = errors.New("порт должен быть числом от 0 до 65535")

// ValidatePort проверяет десятичный порт. Ноль оставлен для динамической привязки слушателя.
func ValidatePort(port string) error {
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return ErrInvalidPort
	}
	return nil
}

// ValidateAddress допускает числовой IPv4 loopback; имена не могут сменить адрес после DNS.
func ValidateAddress(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return errors.New("нужен IPv4:порт")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() || ip.To4() == nil {
		return errors.New("разрешён только IPv4 loopback")
	}
	return ValidatePort(port)
}

// Attach назначает принадлежащие экземпляру ресурсы до начала обслуживания.
func (e *Engine) Attach(box *sandbox.Box, h *helper.Process) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.box = box
	e.helper = h
}

// Close прекращает собственный помощник и освобождает собственную песочницу.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.helper != nil {
		if err := e.helper.Stop(); err != nil {
			return err
		}
	}
	if e.box != nil {
		return e.box.Close()
	}
	return nil
}

// SetLaboratory фиксирует ограничения процесса до начала обслуживания.
func (e *Engine) SetLaboratory() { e.mu.Lock(); defer e.mu.Unlock(); e.laboratory = true }
