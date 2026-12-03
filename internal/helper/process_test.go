package helper

import (
	"os"
	"testing"
	"time"
)

func TestOwnedHelperProcess(t *testing.T) {
	if os.Getenv("COMPLEX_HELPER_CHILD") != "1" {
		return
	}
	time.Sleep(time.Minute)
	os.Exit(0)
}
func TestOwnedLifecycle(t *testing.T) {
	t.Setenv("COMPLEX_HELPER_CHILD", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := &Process{executable: exe, args: []string{"-test.run=^TestOwnedHelperProcess$"}}
	defer p.Stop()
	if p.Running() {
		t.Fatal("not started")
	}
	pid, err := p.Start()
	if err != nil || pid <= 0 || !p.Running() {
		t.Fatalf("start %d %v", pid, err)
	}
	if _, err = p.Start(); err == nil {
		t.Fatal("duplicate helper")
	}
	if err = p.Stop(); err != nil || p.Running() {
		t.Fatal("stop", err)
	}
	if err = p.Stop(); err != nil {
		t.Fatal("idempotent stop", err)
	}
}
