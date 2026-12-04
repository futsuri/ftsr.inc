package client

import (
	"complex/internal/model"
	"complex/internal/sandbox"
	"complex/internal/transport"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRegistryPersistenceDiscovery(t *testing.T) {
	directory := t.TempDir()
	c, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tokenPath := filepath.Join(directory, "token")
	token, err := transport.CreateToken(tokenPath)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	remote := model.New("Узел Юникод")
	remoteBox, err := sandbox.New(directory)
	if err != nil {
		t.Fatal(err)
	}
	remote.Attach(remoteBox, nil)
	defer remote.Close()
	go func() { done <- transport.New(l, token, remote.Execute).Serve(ctx) }()
	defer func() { cancel(); <-done }()
	n := Node{Name: "Узел Юникод", Address: l.Addr().String(), TokenFile: tokenPath}
	if err = c.Register(n); err != nil {
		t.Fatal(err)
	}
	if err = c.Register(n); err != nil {
		t.Fatal(err)
	}
	if len(c.Nodes()) != 1 {
		t.Fatal("duplicate")
	}
	if err = c.Register(Node{Name: "bad", Address: "8.8.8.8:1"}); err == nil {
		t.Fatal("external")
	}
	progress := 0
	if err = c.Scan(ctx, "127.0.0.1", "127.0.0.2", func(i, total int) { progress = i }); err != nil {
		t.Fatal(err)
	}
	if progress != 1 || !c.Nodes()[0].Online || c.Nodes()[0].State.Name != "Узел Юникод" {
		t.Fatal("missing result")
	}
	if len(c.Events("доступен")) != 1 {
		t.Fatal("event missing")
	}
	c.Sound = true
	if err = c.Save(); err != nil {
		t.Fatal(err)
	}
	c2, err := New(directory)
	if err == nil {
		defer c2.Close()
	}
	if err != nil || !c2.Sound || len(c2.Nodes()) != 1 || len(c2.Events("доступен")) != 1 {
		t.Fatalf("reload %v", err)
	}

	out, err := c.Action(ctx, n.Address, "F20", model.Args{Path: "samples/пример.txt", To: "empty/copy.txt"})
	if err != nil || !out.OK {
		t.Fatal("download", out.Error, err)
	}
	content, err := c.box.Read("empty/copy.txt")
	if err != nil || !strings.Contains(content, "Синтетический") && !strings.Contains(content, "синтетический") {
		t.Fatal("copied bytes", err)
	}
	out, err = c.Action(ctx, n.Address, "F20", model.Args{Path: "samples/пример.txt", To: "empty/copy.txt"})
	if err != nil || out.OK {
		t.Fatal("download conflict", err)
	}
	b, err := os.ReadFile(filepath.Join(directory, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), token) {
		t.Fatal("secret persisted")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if err = c.Scan(canceled, "", "", nil); err == nil {
		t.Fatal("cancel ignored")
	}
	if _, _, err = Range("127.0.0.3", "127.0.0.1"); err == nil {
		t.Fatal("reverse range")
	}
	if _, _, err = Range("x", "127.0.0.1"); err == nil {
		t.Fatal("invalid range")
	}
	pollCtx, stopPoll := context.WithTimeout(ctx, 250*time.Millisecond)
	defer stopPoll()
	updates := 0
	err = c.Poll(pollCtx, 100*time.Millisecond, func() { updates++ })
	if err == nil || updates < 2 {
		t.Fatalf("poll %d %v", updates, err)
	}
	cancel()
	<-done
	done = make(chan error, 1)
	done <- nil
	if _, err = c.Action(context.Background(), n.Address, "N12", model.Args{}); err == nil {
		t.Fatal("offline accepted")
	}
	if c.Nodes()[0].Online || len(c.Events("потерян")) != 1 {
		t.Fatal("offline transition")
	}
}

func TestRegistryRejectsInvalidPortsAndRecoversLegacySettings(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "settings.json")
	settings := []byte(`{"Nodes":[
		{"Name":"Valid","Address":"127.0.0.1:65535","TokenFile":"valid.txt"},
		{"Name":"Legacy","Address":"127.0.0.1:99999","TokenFile":"legacy.txt"}
	],"Sound":true,"IntervalMS":2375}`)
	if err := os.WriteFile(path, settings, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if nodes := c.Nodes(); len(nodes) != 1 || nodes[0].Address != "127.0.0.1:65535" {
		t.Fatalf("loaded registry: %+v", nodes)
	}
	if sound, interval := c.Preferences(); !sound || interval != 2375 {
		t.Fatalf("loaded preferences: %v, %d", sound, interval)
	}
	if events := c.Events("ошибка настроек"); len(events) != 1 || !strings.Contains(events[0].Result, "неверным портом") {
		t.Fatalf("missing recovery event: %+v", events)
	}
	saved, err := os.ReadFile(path)
	if err != nil || string(saved) != string(settings) {
		t.Fatalf("loading rewrote settings: %v", err)
	}
	for _, port := range []string{"99999", "http", "-1", ""} {
		local := Node{Name: "Local", Address: "127.0.0.1:" + port, TokenFile: "test.txt"}
		lab := Node{Name: "Lab", Address: "192.168.56.11:" + port, TokenFile: "test.txt", Laboratory: &transport.Laboratory{}}
		for _, node := range []Node{local, lab} {
			if err := c.Register(node); !errors.Is(err, model.ErrInvalidPort) {
				t.Errorf("Register(%q) = %v, want invalid port", node.Address, err)
			}
		}
	}
	if len(c.Nodes()) != 1 {
		t.Fatal("invalid node modified registry")
	}
}

func TestLivePollingInterval(t *testing.T) {
	c, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetPreferences(false, 5000)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- c.WaitInterval(ctx) }()
	time.Sleep(50 * time.Millisecond)
	changed := time.Now()
	c.SetPreferences(false, 100)
	select {
	case err := <-done:
		if err != nil || time.Since(changed) > 500*time.Millisecond {
			t.Fatal("interval did not update", err)
		}
	case <-ctx.Done():
		t.Fatal("old interval still active")
	}
	c.SetPreferences(false, 5000)
	cancelled, stop := context.WithCancel(context.Background())
	stop()
	if err = c.WaitInterval(cancelled); err == nil {
		t.Fatal("wait cancellation ignored")
	}
}
func TestRejectNulProfiles(t *testing.T) {
	c, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, n := range []Node{{Name: "bad\x00name", Address: "127.0.0.1:1", TokenFile: "token"}, {Name: "name", Address: "127.0.0.1:1", TokenFile: "bad\x00token"}} {
		if err = c.Register(n); err == nil {
			t.Fatal("NUL profile accepted")
		}
	}
	if len(c.Nodes()) != 0 {
		t.Fatal("invalid profile registered")
	}
}

func TestJournalCorruptionVisible(t *testing.T) {
	directory := t.TempDir()
	valid, _ := json.Marshal(Event{time.Now().UTC(), "Узел", "N12", "успех"})
	nul, _ := json.Marshal(Event{time.Now().UTC(), "bad\x00node", "N12", "успех"})
	data := append([]byte("{broken}\n"), nul...)
	data = append(data, '\n')
	data = append(data, valid...)
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(directory, "events.jsonl"), data, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if len(c.Events("повреждённых")) != 1 || len(c.Events("Узел")) != 1 || len(c.Events("bad")) != 0 {
		t.Fatal("corruption hidden or unsafe text retained", c.Events(""))
	}
}
func TestOversizedJournalRejected(t *testing.T) {
	directory := t.TempDir()
	f, err := os.Create(filepath.Join(directory, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Truncate(2*1024*1024 + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if c, err := New(directory); err == nil {
		c.Close()
		t.Fatal("unbounded journal accepted")
	}
}

func TestCancelledProbeKeepsAvailability(t *testing.T) {
	directory := t.TempDir()
	c, err := New(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	tokenPath := filepath.Join(directory, "token")
	token, err := transport.CreateToken(tokenPath)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serverCtx, stopServer := context.WithCancel(context.Background())
	serverDone := make(chan error, 1)
	entered := make(chan struct{})
	release := make(chan struct{})
	var slow atomic.Bool
	engine := model.New("TEST")
	server := transport.New(listener, token, func(ctx context.Context, r model.Request) model.Response {
		if slow.Load() {
			close(entered)
			<-release
		}
		return engine.Execute(ctx, r)
	})
	go func() { serverDone <- server.Serve(serverCtx) }()
	defer func() { stopServer(); <-serverDone }()
	address := listener.Addr().String()
	if err = c.Register(Node{Name: "TEST", Address: address, TokenFile: tokenPath}); err != nil {
		t.Fatal(err)
	}
	if out, err := c.Action(context.Background(), address, "N12", model.Args{}); err != nil || !out.OK {
		t.Fatal(err)
	}
	before := c.Nodes()[0]
	slow.Store(true)
	requestCtx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := c.Action(requestCtx, address, "N12", model.Args{}); done <- err }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("probe did not start")
	}
	cancel()
	close(release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancellation ignored")
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled call leaked")
	}
	after := c.Nodes()[0]
	if !after.Online || !after.Updated.Equal(before.Updated) || len(c.Events("потерян")) != 0 || len(c.Events("отменено")) != 1 {
		t.Fatal("user cancellation became a false node-loss event")
	}
}
