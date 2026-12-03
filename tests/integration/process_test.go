package integration

import (
	"complex/internal/model"
	"complex/internal/transport"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestSeparateProcesses(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	for _, name := range []string{"client", "server"} {
		cmd := exec.Command("go", "build", "-o", filepath.Join(bin, name+".exe"), "./cmd/"+name)
		cmd.Dir = root
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build: %s %v", b, err)
		}
	}
	addresses := []string{}
	tokens := []string{}
	for i := 0; i < 2; i++ {
		dir := t.TempDir()
		ready := filepath.Join(dir, "ready.json")
		tokenFile := filepath.Join(dir, "token")
		cmd := exec.Command(filepath.Join(bin, "server.exe"), "--headless", "--data", dir, "--ready", ready, "--token-file", tokenFile, "--lifetime", "20s")
		if err = cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
			}
			_ = cmd.Wait()
		})
		deadline := time.Now().Add(8 * time.Second)
		var info struct{ Address string }
		for time.Now().Before(deadline) {
			if b, e := os.ReadFile(ready); e == nil {
				if e = json.Unmarshal(b, &info); e != nil {
					t.Fatal(e)
				}
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if info.Address == "" {
			t.Fatal("server did not become ready")
		}
		addresses = append(addresses, info.Address)
		tokens = append(tokens, tokenFile)
	}
	for i, address := range addresses {
		cmd := exec.Command(filepath.Join(bin, "client.exe"), "--headless", "--address", address, "--token-file", tokens[i], "--operation", "N12")
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("client %s %v", b, err)
		}
		var out model.Response
		if err = json.Unmarshal(b, &out); err != nil || !out.OK || out.State == nil {
			t.Fatalf("%s %v", b, err)
		}
	}
	token, err := transport.ReadToken(tokens[0])
	if err != nil {
		t.Fatal(err)
	}
	out, err := transport.Call(context.Background(), addresses[1], token, "N12", model.Args{})
	if err != nil || out.OK {
		t.Fatal("cross-profile trust allowed")
	}
	token0, err := transport.ReadToken(tokens[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Run("F18", func(t *testing.T) {
		out, err := transport.Call(context.Background(), addresses[0], token0, "F18", model.Args{})
		if err != nil || !out.OK || out.State.Processes["owned-helper"] == "" {
			t.Fatalf("helper %+v %v", out, err)
		}
	})
	t.Run("F16", func(t *testing.T) {
		out, err := transport.Call(context.Background(), addresses[0], token0, "F16", model.Args{})
		if err != nil || !out.OK || out.State.Processes["owned-helper"] == "" {
			t.Fatalf("process list %+v %v", out, err)
		}
	})
	t.Run("F17", func(t *testing.T) {
		out, err := transport.Call(context.Background(), addresses[0], token0, "F17", model.Args{Name: "owned-helper"})
		if err != nil || !out.OK || len(out.State.Processes) != 0 {
			t.Fatalf("stop %+v %v", out, err)
		}
	})

}
