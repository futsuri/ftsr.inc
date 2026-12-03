package integration

import (
	"complex/internal/client"
	"complex/internal/model"
	"complex/internal/transport"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSeparateProcesses(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	source := os.Getenv("COMPLEX_BIN_DIR")
	for _, name := range []string{"client", "server"} {
		if source != "" {
			title := map[string]string{"client": "Client", "server": "Server"}[name]
			for _, suffix := range []string{".exe", ".exe.manifest"} {
				b, err := os.ReadFile(filepath.Join(source, title+suffix))
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(bin, name+suffix), b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(bin, name+".exe"), "./cmd/"+name)
		cmd.Dir = root
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build: %s %v", b, err)
		}
	}
	for _, name := range []string{"client", "server"} {
		cmd := exec.Command(filepath.Join(bin, name+".exe"), "--version")
		cmd.Dir = bin
		b, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(b)) == "" {
			t.Fatalf("version %s %v", b, err)
		}
		if source != "" {
			infoBytes, err := os.ReadFile(filepath.Join(source, "BUILD_INFO.json"))
			if err != nil {
				t.Fatal(err)
			}
			var info struct {
				BuildID string `json:"build_id"`
			}
			if err = json.Unmarshal(infoBytes, &info); err != nil || strings.TrimSpace(string(b)) != info.BuildID {
				t.Fatalf("wrong binary version %s %v", b, err)
			}
		}
	}
	addresses := []string{}
	tokens := []string{}
	for i := 0; i < 2; i++ {
		dir := t.TempDir()
		ready := filepath.Join(dir, "ready.json")
		tokenFile := filepath.Join(dir, "token")
		cmd := exec.Command(filepath.Join(bin, "server.exe"), "--headless", "--data", dir, "--ready", ready, "--token-file", tokenFile, "--lifetime", "20s", "--name", fmt.Sprintf("DEMO-%d", i+1))
		cmd.Dir = bin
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
		cmd.Dir = bin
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

	controller, err := client.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer controller.Close()
	for i, address := range addresses {
		if err = controller.Register(client.Node{Name: fmt.Sprintf("DEMO-%d", i+1), Address: address, TokenFile: tokens[i]}); err != nil {
			t.Fatal(err)
		}
	}
	if err = controller.Scan(context.Background(), "", "", nil); err != nil {
		t.Fatal(err)
	}
	for _, node := range controller.Nodes() {
		for j := 0; j < 3; j++ {
			message := fmt.Sprintf("Учебное сообщение %s / %d", node.Name, j)
			out, err := controller.Action(context.Background(), node.Address, "F15", model.Args{Text: message})
			if err != nil || !out.OK || out.State.Message != message || out.State.Name != node.Name {
				t.Fatalf("grouped isolation %+v %v", out, err)
			}
		}
	}
	out, err = controller.Action(context.Background(), addresses[0], "F20", model.Args{Path: "samples/пример.txt", To: "empty/process-copy.txt"})
	if err != nil || !out.OK {
		t.Fatalf("real transfer %+v %v", out, err)
	}

	t.Run("TLSProcessFlags", func(t *testing.T) {
		labDir := t.TempDir()
		certDir := filepath.Join(labDir, "certs")
		generate := exec.Command("go", "run", "./cmd/labcert", "--out", certDir)
		generate.Dir = root
		if b, err := generate.CombinedOutput(); err != nil {
			t.Fatalf("certificate files: %s %v", b, err)
		}
		pinsData, err := os.ReadFile(filepath.Join(certDir, "pins.json"))
		if err != nil {
			t.Fatal(err)
		}
		var pins map[string]string
		if err = json.Unmarshal(pinsData, &pins); err != nil {
			t.Fatal(err)
		}
		ready := filepath.Join(labDir, "ready.json")
		tokenPath := filepath.Join(labDir, "token")
		serverCmd := exec.Command(filepath.Join(bin, "server.exe"), "--headless", "--lab", "--address", "127.0.0.1:0", "--data", labDir, "--ready", ready, "--token-file", tokenPath, "--cert", filepath.Join(certDir, "server.pem"), "--key", filepath.Join(certDir, "server-key.pem"), "--ca", filepath.Join(certDir, "ca.pem"), "--peer-sha256", pins["client_sha256"], "--lifetime", "15s")
		serverCmd.Dir = bin
		if err = serverCmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = serverCmd.Process.Kill(); _ = serverCmd.Wait() }()
		var info struct{ Address string }
		deadline := time.Now().Add(5 * time.Second)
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
			t.Fatal("TLS agent not ready")
		}
		base := []string{"--headless", "--lab", "--address", info.Address, "--token-file", tokenPath, "--cert", filepath.Join(certDir, "client.pem"), "--key", filepath.Join(certDir, "client-key.pem"), "--ca", filepath.Join(certDir, "ca.pem"), "--peer-sha256", pins["server_sha256"]}
		run := func(operation string) (model.Response, error) {
			args := append(append([]string{}, base...), "--operation", operation)
			cmd := exec.Command(filepath.Join(bin, "client.exe"), args...)
			cmd.Dir = bin
			b, err := cmd.CombinedOutput()
			var out model.Response
			if err == nil {
				err = json.Unmarshal(b, &out)
			}
			return out, err
		}
		out, err := run("F18")
		if err != nil || !out.OK || !strings.Contains(out.State.Processes["owned-helper"], "Виртуальный") {
			t.Fatalf("TLS helper must remain virtual: %+v %v", out, err)
		}
		if _, err = run("N01"); err == nil {
			t.Fatal("real system diagnostics exposed over lab CLI")
		}
		base[len(base)-1] = strings.Repeat("0", 64)
		if _, err = run("N12"); err == nil {
			t.Fatal("wrong certificate pin accepted by CLI")
		}
	})

}
