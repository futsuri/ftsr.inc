package client

import (
	"bufio"
	"complex/internal/model"
	"complex/internal/transport"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Node — зарегистрированный узел; токен в настройках отсутствует.
type Node struct {
	Name      string
	Address   string
	TokenFile string
	Online    bool
	LatencyMS float64
	Updated   time.Time
	State     *model.State
}

// Event содержит только метаданные действия без секретов и содержимого сообщений.
type Event struct {
	Time   time.Time
	Node   string
	Action string
	Result string
}

// Controller владеет реестром и журналом администратора.
type Controller struct {
	mu         sync.Mutex
	nodes      []Node
	events     []Event
	directory  string
	Sound      bool
	IntervalMS int
}

// New читает ранее сохранённые настройки и ограниченный журнал.
func New(directory string) (*Controller, error) {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	c := &Controller{directory: directory, IntervalMS: 1000}
	b, err := os.ReadFile(filepath.Join(directory, "settings.json"))
	if err == nil {
		var conf struct {
			Nodes      []Node
			Sound      bool
			IntervalMS int
		}
		if len(b) > 65536 {
			return nil, errors.New("слишком большие настройки")
		}
		if err = json.Unmarshal(b, &conf); err != nil {
			return nil, err
		}
		for _, n := range conf.Nodes {
			if err = c.Register(n); err != nil {
				return nil, err
			}
		}
		c.Sound = conf.Sound
		if conf.IntervalMS >= 100 && conf.IntervalMS <= 60000 {
			c.IntervalMS = conf.IntervalMS
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	f, err := os.Open(filepath.Join(directory, "events.jsonl"))
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 4096), 65536)
		for sc.Scan() {
			var e Event
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				c.events = append(c.events, e)
				if len(c.events) > 500 {
					c.events = c.events[1:]
				}
			}
		}
		if err = sc.Err(); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return c, nil
}

// Register добавляет только явный локальный endpoint, не выполняя сетевой поиск.
func (c *Controller) Register(n Node) error {
	if err := model.ValidateAddress(n.Address); err != nil {
		return err
	}
	if len(n.Name) < 1 || len(n.Name) > 80 || len(n.TokenFile) > 1024 {
		return errors.New("неправильный профиль")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, old := range c.nodes {
		if old.Address == n.Address {
			return nil
		}
	}
	if len(c.nodes) >= 64 {
		return errors.New("лимит 64 узла")
	}
	n.State = nil
	n.Online = false
	c.nodes = append(c.nodes, n)
	return nil
}

// Nodes возвращает глубокую копию, не позволяя UI менять рабочее состояние.
func (c *Controller) Nodes() []Node {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.Marshal(c.nodes)
	var out []Node
	_ = json.Unmarshal(b, &out)
	return out
}

// Events фильтрует копию журнала по тексту метаданных.
func (c *Controller) Events(filter string) []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []Event{}
	for _, e := range c.events {
		if strings.Contains(strings.ToLower(e.Node+e.Action+e.Result), strings.ToLower(filter)) {
			out = append(out, e)
		}
	}
	return out
}
func (c *Controller) record(e Event) error {
	c.events = append(c.events, e)
	if len(c.events) > 500 {
		c.events = c.events[1:]
	}
	p := filepath.Join(c.directory, "events.jsonl")
	if st, err := os.Stat(p); err == nil && st.Size() > 1024*1024 {
		if err = os.Remove(p); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	b, err := json.Marshal(e)
	if err == nil {
		_, err = f.Write(append(b, '\n'))
	}
	ce := f.Close()
	if err != nil {
		return err
	}
	return ce
}

// Save записывает настройки атомарно; состояния/содержимое сообщений не сохраняются.
func (c *Controller) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	nodes := make([]Node, len(c.nodes))
	for i, n := range c.nodes {
		nodes[i] = Node{Name: n.Name, Address: n.Address, TokenFile: n.TokenFile}
	}
	b, err := json.MarshalIndent(struct {
		Nodes      []Node
		Sound      bool
		IntervalMS int
	}{nodes, c.Sound, c.IntervalMS}, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(c.directory, "settings-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(c.directory, "settings.json"))
}

// Action доставляет действие одному зарегистрированному узлу; результат журнала не содержит входных данных.
func (c *Controller) Action(ctx context.Context, address, op string, args model.Args) (model.Response, error) {
	var target *Node
	for _, n := range c.Nodes() {
		if n.Address == address {
			v := n
			target = &v
			break
		}
	}
	if target == nil {
		return model.Response{}, errors.New("узел не зарегистрирован")
	}
	token, err := transport.ReadToken(target.TokenFile)
	start := time.Now()
	var out model.Response
	if err == nil {
		out, err = transport.Call(ctx, address, token, op, args)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.nodes {
		if c.nodes[i].Address == address {
			n := &c.nodes[i]
			was := n.Online
			n.Online = err == nil && out.OK
			n.Updated = time.Now().UTC()
			n.LatencyMS = float64(time.Since(start).Microseconds()) / 1000
			if out.State != nil {
				n.State = out.State
			}
			if was != n.Online {
				status := "потерян"
				if n.Online {
					status = "доступен"
				}
				if e := c.record(Event{time.Now().UTC(), n.Name, "доступность", status}); e != nil {
					return out, e
				}
			}
			result := "успех"
			if err != nil || !out.OK {
				result = "ошибка"
			}
			if e := c.record(Event{time.Now().UTC(), n.Name, op, result}); e != nil {
				return out, e
			}
		}
	}
	return out, err
}

// Range проверяет IPv4-границы без перебора реальной сети.
func Range(start, end string) (netip.Addr, netip.Addr, error) {
	a, e1 := netip.ParseAddr(start)
	b, e2 := netip.ParseAddr(end)
	if e1 != nil || e2 != nil || !a.Is4() || !b.Is4() || a.Compare(b) > 0 {
		return a, b, errors.New("неправильный диапазон IPv4")
	}
	return a, b, nil
}

// Scan опрашивает только заранее зарегистрированные узлы; progress вызывается последовательно.
func (c *Controller) Scan(ctx context.Context, start, end string, progress func(int, int)) error {
	var a, b netip.Addr
	var err error
	if start != "" || end != "" {
		a, b, err = Range(start, end)
		if err != nil {
			return err
		}
	}
	nodes := c.Nodes()
	for i, n := range nodes {
		if err = ctx.Err(); err != nil {
			return err
		}
		host, _, _ := net.SplitHostPort(n.Address)
		ip, _ := netip.ParseAddr(host)
		if !a.IsValid() || (ip.Compare(a) >= 0 && ip.Compare(b) <= 0) {
			_, _ = c.Action(ctx, n.Address, "N12", model.Args{})
		}
		if progress != nil {
			progress(i+1, len(nodes))
		}
	}
	return ctx.Err()
}

// Poll прекращает опрос по отмене, не удерживая GUI.
func (c *Controller) Poll(ctx context.Context, interval time.Duration, update func()) error {
	if interval < 100*time.Millisecond || interval > time.Minute {
		return errors.New("интервал 100–60000 мс")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := c.Scan(ctx, "", "", nil); err != nil {
			return err
		}
		if update != nil {
			update()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
