package model

import (
	"complex/internal/sandbox"
	"context"
	"testing"
)

func fixture(t *testing.T) *Engine {
	t.Helper()
	b, err := sandbox.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := New("ТЕСТ")
	e.Attach(b, nil)
	t.Cleanup(func() {
		if err := e.Close(); err != nil {
			t.Error(err)
		}
	})
	return e
}
func action(t *testing.T, e *Engine, id string, a Args) Response {
	t.Helper()
	r := e.Execute(context.Background(), Request{ID: id, Operation: id, Args: a})
	if !r.OK {
		t.Fatalf("%s: %s", id, r.Error)
	}
	return r
}
func TestResourceFeatures(t *testing.T) {
	e := fixture(t)
	t.Run("N01", func(t *testing.T) {
		r := action(t, e, "N01", Args{})
		m := r.Data.(map[string]any)
		if m["name"] == "" || m["address"] != "127.0.0.1" {
			t.Fatal(m)
		}
	})
	t.Run("F01", func(t *testing.T) {
		r := action(t, e, "F01", Args{})
		if r.State.Shares["Образцы"] != "samples" {
			t.Fatal(r)
		}
	})
	t.Run("F03", func(t *testing.T) {
		r := action(t, e, "F03", Args{Name: "Учебный", Path: "empty"})
		if r.State.Shares["Учебный"] != "empty" {
			t.Fatal(r)
		}
		bad := e.Execute(context.Background(), Request{Operation: "F03", Args: Args{Name: "Учебный", Path: "empty"}})
		if bad.OK {
			t.Fatal("duplicate share")
		}
	})
	t.Run("X03", func(t *testing.T) {
		r := action(t, e, "X03", Args{Name: "Учебный"})
		if r.Data.(map[string]string)["path"] != "empty" {
			t.Fatal(r)
		}
	})
	t.Run("F02", func(t *testing.T) {
		r := action(t, e, "F02", Args{Name: "Учебный"})
		if _, ok := r.State.Shares["Учебный"]; ok {
			t.Fatal("not deleted")
		}
	})
	t.Run("F05", func(t *testing.T) {
		r := action(t, e, "F05", Args{})
		if r.Data.([]map[string]any)[0]["source"] != "синтетические счётчики" {
			t.Fatal(r)
		}
	})
	t.Run("F07", func(t *testing.T) {
		r := action(t, e, "F07", Args{})
		if len(r.Data.([]map[string]any)) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("F08", func(t *testing.T) {
		r := action(t, e, "F08", Args{})
		if r.State.OpenFiles["demo-1"] == "" {
			t.Fatal(r)
		}
	})
	t.Run("F09", func(t *testing.T) {
		r := action(t, e, "F09", Args{Name: "demo-1"})
		if len(r.State.OpenFiles) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("F15", func(t *testing.T) {
		r := action(t, e, "F15", Args{Text: "Привет, учебный узел!"})
		if r.State.Message != "Привет, учебный узел!" {
			t.Fatal(r)
		}
	})
	t.Run("F16", func(t *testing.T) {
		r := action(t, e, "F16", Args{})
		if len(r.State.Processes) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("F19", func(t *testing.T) {
		r := action(t, e, "F19", Args{})
		if len(r.Data.([]sandbox.Entry)) != 3 {
			t.Fatal(r)
		}
	})
	t.Run("F20", func(t *testing.T) {
		r := action(t, e, "F20", Args{Path: "samples/пример.txt"})
		if r.Data != sandbox.Content {
			t.Fatal(r)
		}
	})
	t.Run("F21", func(t *testing.T) {
		r := action(t, e, "F21", Args{Path: "empty"})
		if len(r.Data.([]sandbox.Entry)) != 0 {
			t.Fatal(r)
		}
	})
	t.Run("A01", func(t *testing.T) {
		action(t, e, "A01", Args{Path: "empty/upload.txt"})
		r := action(t, e, "F20", Args{Path: "empty/upload.txt"})
		if r.Data != sandbox.Content {
			t.Fatal(r)
		}
	})
	t.Run("F22", func(t *testing.T) {
		action(t, e, "F22", Args{Path: "empty/upload.txt", To: "empty/renamed.txt"})
		r := action(t, e, "F20", Args{Path: "empty/renamed.txt"})
		if r.Data != sandbox.Content {
			t.Fatal(r)
		}
	})
	t.Run("F23", func(t *testing.T) {
		action(t, e, "F23", Args{Path: "empty/renamed.txt"})
		if e.Execute(context.Background(), Request{Operation: "F20", Args: Args{Path: "empty/renamed.txt"}}).OK {
			t.Fatal("file still present")
		}
	})
	for _, id := range []string{"A11", "A12", "A13"} {
		t.Run(id, func(t *testing.T) {
			r := action(t, e, id, Args{})
			if r.Data == nil {
				t.Fatal("missing diagnostic data")
			}
		})
	}
	for _, r := range []Request{{Operation: "F17", Args: Args{Name: "system"}}, {Operation: "F18", Args: Args{Path: "cmd.exe"}}, {Operation: "A01", Args: Args{Path: "x.txt", Text: "arbitrary"}}, {Operation: "F03", Args: Args{Name: "bad", Path: "../"}}} {
		if e.Execute(context.Background(), r).OK {
			t.Fatalf("unsafe accepted %+v", r)
		}
	}
}

func TestRejectNulArguments(t *testing.T) {
	e := fixture(t)
	for _, r := range []Request{{Operation: "F15", Args: Args{Text: "bad\x00message"}}, {Operation: "F03", Args: Args{Name: "bad\x00share", Path: "empty"}}, {Operation: "A15", Args: Args{Value: "100\x00"}}} {
		out := e.Execute(context.Background(), r)
		if out.OK {
			t.Fatal("NUL argument accepted", r.Operation)
		}
	}
	s := e.Snapshot()
	if s.Message != "" || len(s.Shares) != 1 {
		t.Fatal("invalid input mutated state")
	}
}
