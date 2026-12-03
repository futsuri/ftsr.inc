package traceability

import (
	"bufio"
	"complex/internal/model"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestMatrixIntegrity(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	read := func(p string) []byte {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(p, err)
		}
		return b
	}
	var rows []struct {
		ID             string
		Mode           string
		Status         string
		Implementation string
		Tests          []string
		Evidence       string
		Source         []string
		BackendStatus  string   `json:"backend_status"`
		ProofTests     []string `json:"proof_tests"`
		BuildID        string   `json:"build_id"`
	}
	if err = json.Unmarshal(read("docs/features.json"), &rows); err != nil {
		t.Fatal(err)
	}
	expected := map[string]bool{}
	pattern := regexp.MustCompile(`(?m)^[|] ((?:N|F|A)[0-9]{2})(?: |[|])`)
	for _, match := range pattern.FindAllSubmatch(read("docs/requirements.md"), -1) {
		expected[string(match[1])] = true
	}
	for _, id := range []string{"X01", "X02", "X03", "X04", "X05", "X06"} {
		expected[id] = true
	}
	if len(expected) != 72 {
		t.Fatal("requirements unexpectedly changed", len(expected))
	}
	seen := map[string]bool{}
	validStatus := map[string]bool{"not_started": true, "implemented": true, "verified_local": true, "verified_two_vm": true, "blocked": true, "unsupported": true}
	passed := map[string]bool{}
	report, err := os.Open(filepath.Join(root, "docs/evidence/tests.jsonl"))
	if err == nil {
		defer report.Close()
		sc := bufio.NewScanner(report)
		sc.Buffer(make([]byte, 4096), 1024*1024)
		for sc.Scan() {
			var e struct{ Action, Package, Test string }
			if json.Unmarshal(sc.Bytes(), &e) == nil && e.Action == "pass" {
				passed[e.Package+"/"+e.Test] = true
			}
		}
		if err = sc.Err(); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range rows {
		if seen[row.ID] || !expected[row.ID] {
			t.Fatal("duplicate/unknown ID", row.ID)
		}
		seen[row.ID] = true
		f, ok := model.Lookup(row.ID)
		if !ok || f.Mode != row.Mode {
			t.Fatal("catalog differs", row.ID)
		}
		if !validStatus[row.Status] {
			t.Fatal("invalid status", row.ID)
		}
		if row.Implementation != "" {
			_ = read(row.Implementation)
		}
		for _, p := range row.Tests {
			_ = read(p)
		}
		for _, p := range row.Source {
			parts := strings.Split(p, ":")
			content := read(parts[0])
			if len(parts) > 1 {
				line, err := strconv.Atoi(parts[1])
				if err != nil || line < 1 || line > len(strings.Split(string(content), "\n")) {
					t.Fatal("invalid source line", row.ID, p)
				}
			}
		}
		if row.Status == "verified_local" || row.Status == "verified_two_vm" || row.BackendStatus == "verified_local" {
			if row.Evidence == "" || len(row.Tests) == 0 || row.BuildID == "" || len(row.ProofTests) == 0 {
				t.Fatal("missing proof", row.ID)
			}
			var validation struct {
				BuildID    string `json:"build_id"`
				SourceHash string `json:"source_sha256"`
			}
			if err = json.Unmarshal(read(row.Evidence), &validation); err != nil || validation.BuildID != row.BuildID || !strings.HasPrefix(validation.SourceHash, row.BuildID) {
				t.Fatal("wrong evidence build", row.ID, err)
			}
			for _, proof := range row.ProofTests {
				if !passed[proof] {
					t.Fatal("test proof not passed", row.ID, proof)
				}
			}
		}
	}
	if len(seen) != len(expected) {
		t.Fatal("lost requirements", len(seen), len(expected))
	}
}
