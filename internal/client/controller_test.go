package client

import (
	"complex/internal/model"
	"complex/internal/sandbox"
	"complex/internal/transport"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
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
