package transport

import (
	"complex/internal/model"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func start(t *testing.T) (string, string, context.CancelFunc, <-chan error) {
	t.Helper()
	token, err := CreateToken(filepath.Join(t.TempDir(), "token"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- New(l, token, model.New("TEST").Execute).Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("leaked server")
		}
	})
	return l.Addr().String(), token, cancel, done
}
func TestProtocol(t *testing.T) {
	addr, token, _, _ := start(t)
	r := model.Request{Version: 1, ID: "request-1", Token: token, Operation: "N12"}
	out, err := Send(context.Background(), addr, r)
	if err != nil || !out.OK || out.State.Name != "TEST" {
		t.Fatalf("%+v %v", out, err)
	}
	out, err = Send(context.Background(), addr, r)
	if err != nil || out.OK || out.Error != "повторный ID" {
		t.Fatalf("replay %+v %v", out, err)
	}
	for _, tc := range []struct {
		name, op, secret string
		version          int
	}{{"unknown", "shell", token, 1}, {"untrusted", "N12", "wrong", 1}, {"version", "N12", token, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			r.ID = tc.name
			r.Operation = tc.op
			r.Token = tc.secret
			r.Version = tc.version
			out, err := Send(context.Background(), addr, r)
			if err != nil || out.OK || out.Error == "" {
				t.Fatalf("%+v %v", out, err)
			}
		})
	}
}
func TestBoundsCancellation(t *testing.T) {
	addr, token, _, _ := start(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Call(ctx, addr, token, "N12", model.Args{}); err == nil {
		t.Fatal("cancel ignored")
	}
	if _, err := Call(context.Background(), "192.0.2.1:1234", token, "N12", model.Args{}); err == nil {
		t.Fatal("external endpoint")
	}
	if _, err := Call(context.Background(), addr, token, "N12", model.Args{Text: strings.Repeat("a", MaxMessage)}); err == nil {
		t.Fatal("limit ignored")
	}
	for _, payload := range []string{"{\n", `{"version":1,"id":"a","token":"x","operation":"N12","extra":1}` + "\n", strings.Repeat("a", MaxMessage+1) + "\n"} {
		c, err := net.DialTimeout("tcp4", addr, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		_ = c.SetDeadline(time.Now().Add(time.Second))
		_, _ = c.Write([]byte(payload))
		b := make([]byte, MaxMessage+1)
		n, _ := c.Read(b)
		c.Close()
		if strings.Contains(string(b[:n]), `"ok":true`) {
			t.Fatal("invalid accepted")
		}
	}
}
func TestTokenFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "token")
	token, err := CreateToken(file)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadToken(file)
	if err != nil || got != token {
		t.Fatal(err)
	}
	if _, err = CreateToken(file); err == nil {
		t.Fatal("overwrote token")
	}
	if err = os.WriteFile(file, []byte("short"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = ReadToken(file); err == nil {
		t.Fatal("bad token accepted")
	}
}
