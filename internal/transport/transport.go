package transport

import (
	"bufio"
	"complex/internal/model"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const MaxMessage = 65536

// Handler принадлежит одному агенту и принимает уже проверенный запрос.
type Handler func(context.Context, model.Request) model.Response

// Server ограничивает параллелизм, время запроса и повторное исполнение.
type Server struct {
	listener net.Listener
	token    string
	handle   Handler
	mu       sync.Mutex
	seen     map[string]bool
	order    []string
	conns    map[net.Conn]bool
	wg       sync.WaitGroup
	slots    chan struct{}
}

// New принимает только уже созданный listener; по умолчанию вызывающий проверяет loopback.
func New(l net.Listener, token string, h Handler) *Server {
	return &Server{listener: l, token: token, handle: h, seen: map[string]bool{}, conns: map[net.Conn]bool{}, slots: make(chan struct{}, 16)}
}

// Serve завершается после отмены и закрытия всех принадлежащих ему соединений.
func (s *Server) Serve(ctx context.Context) error {
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			s.listener.Close()
			s.mu.Lock()
			for c := range s.conns {
				c.Close()
			}
			s.mu.Unlock()
		case <-done:
		}
	}()
	for {
		c, err := s.listener.Accept()
		if err != nil {
			s.wg.Wait()
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		select {
		case s.slots <- struct{}{}:
		default:
			c.Close()
			continue
		}
		s.mu.Lock()
		if ctx.Err() != nil {
			s.mu.Unlock()
			c.Close()
			<-s.slots
			continue
		}
		s.conns[c] = true
		s.mu.Unlock()
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer func() { s.mu.Lock(); delete(s.conns, c); s.mu.Unlock(); c.Close(); <-s.slots }()
			s.serveConn(ctx, c)
		}()
	}
}
func (s *Server) serveConn(ctx context.Context, c net.Conn) {
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	reader := bufio.NewReaderSize(io.LimitReader(c, MaxMessage+1), MaxMessage+1)
	line, err := reader.ReadBytes('\n')
	if err != nil || len(line) > MaxMessage {
		return
	}
	var r model.Request
	dec := json.NewDecoder(strings.NewReader(string(line)))
	dec.DisallowUnknownFields()
	out := model.Response{Version: 1}
	if err = dec.Decode(&r); err != nil {
		out.Error = "неправильное сообщение"
	} else {
		var extra any
		if dec.Decode(&extra) != io.EOF {
			out.Error = "лишние данные"
		}
	}
	out.ID = r.ID
	if out.Error == "" {
		switch {
		case r.Version != 1:
			out.Error = "неподдерживаемая версия"
		case len(r.ID) < 1 || len(r.ID) > 64:
			out.Error = "неправильный ID"
		case subtle.ConstantTimeCompare([]byte(r.Token), []byte(s.token)) != 1:
			out.Error = "недоверенный экземпляр"
		default:
			s.mu.Lock()
			replay := s.seen[r.ID]
			if !replay {
				s.seen[r.ID] = true
				s.order = append(s.order, r.ID)
				if len(s.order) > 256 {
					delete(s.seen, s.order[0])
					s.order = s.order[1:]
				}
			}
			s.mu.Unlock()
			if replay {
				out.Error = "повторный ID"
			} else {
				out = s.handle(ctx, r)
			}
		}
	}
	b, err := json.Marshal(out)
	if err != nil || len(b)+1 > MaxMessage {
		b = []byte(`{"version":1,"ok":false,"error":"ответ превышает лимит"}`)
	}
	_, _ = c.Write(append(b, '\n'))
}

// ReadToken не создаёт доверие автоматически и требует 32 случайных байта.
func ReadToken(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 67))
	if err != nil {
		return "", err
	}
	if len(b) > 66 {
		return "", errors.New("неправильный файл токена")
	}
	token := strings.TrimSpace(string(b))
	raw, err := hex.DecodeString(token)
	if err != nil || len(raw) != 32 {
		return "", errors.New("неправильный файл токена")
	}
	return token, nil
}

// CreateToken создаёт новый секрет, не перезаписывая существующий файл.
func CreateToken(file string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, werr := f.WriteString(token + "\n")
	cerr := f.Close()
	if werr != nil {
		return "", werr
	}
	return token, cerr
}

// Call проверяет endpoint до соединения; контекст отменяет и чтение ответа.
func Call(ctx context.Context, address, token, operation string, args model.Args) (model.Response, error) {
	if err := model.ValidateAddress(address); err != nil {
		return model.Response{}, err
	}
	r, err := newRequest(token, operation, args)
	if err != nil {
		return model.Response{}, err
	}
	return Send(ctx, address, r)
}
func newRequest(token, operation string, args model.Args) (model.Request, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return model.Request{}, err
	}
	r := model.Request{Version: 1, ID: hex.EncodeToString(id), Token: token, Operation: operation, Args: args}
	return r, nil
}

// Send используется также отрицательными интеграционными тестами.
func Send(ctx context.Context, address string, r model.Request) (model.Response, error) {
	if err := model.ValidateAddress(address); err != nil {
		return model.Response{}, err
	}
	return sendWith(ctx, address, r, func(ctx context.Context, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp4", address)
	})
}
func sendWith(ctx context.Context, address string, r model.Request, dial func(context.Context, string) (net.Conn, error)) (model.Response, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return model.Response{}, err
	}
	if len(b)+1 > MaxMessage {
		return model.Response{}, errors.New("запрос превышает лимит")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	c, err := dial(ctx, address)
	if err != nil {
		return model.Response{}, errors.New("узел недоступен")
	}
	defer c.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			c.Close()
		case <-done:
		}
	}()
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(deadline)
	}
	if _, err = c.Write(append(b, '\n')); err != nil {
		return model.Response{}, errors.New("ошибка отправки")
	}
	line, err := bufio.NewReaderSize(io.LimitReader(c, MaxMessage+1), MaxMessage+1).ReadBytes('\n')
	if err != nil || len(line) > MaxMessage {
		return model.Response{}, errors.New("ошибка или лимит ответа")
	}
	var out model.Response
	if err = json.Unmarshal(line, &out); err != nil {
		return out, errors.New("неправильный ответ")
	}
	if out.ID != r.ID || out.Version != 1 {
		return out, errors.New("ответ чужого запроса")
	}
	return out, nil
}
