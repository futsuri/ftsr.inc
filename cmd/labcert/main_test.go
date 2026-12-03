package main

import (
	"crypto/tls"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCertificateFilesOnly(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "lab")
	if err := generate(dir, "127.0.0.1", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := tls.LoadX509KeyPair(filepath.Join(dir, "server.pem"), filepath.Join(dir, "server-key.pem")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "pins.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pins map[string]string
	if err = json.Unmarshal(b, &pins); err != nil || len(pins["client_sha256"]) != 64 || pins["client_sha256"] == pins["server_sha256"] {
		t.Fatal("pins", err)
	}
	if err = generate(dir, "127.0.0.1", "127.0.0.1"); err == nil {
		t.Fatal("overwrote identity")
	}
	if err = generate(filepath.Join(t.TempDir(), "bad"), "8.8.8.8", "127.0.0.1"); err == nil {
		t.Fatal("public network accepted")
	}
}
