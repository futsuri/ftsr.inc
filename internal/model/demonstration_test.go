package model

import (
	"context"
	"strings"
	"testing"
	"time"
)

func boolean(v bool) *bool { return &v }
func TestDemonstrationFeatures(t *testing.T) {
	cases := []struct {
		id    string
		args  Args
		check func(State) bool
	}{
		{"F04", Args{}, func(s State) bool { return s.Frame > 0 }},
		{"F10", Args{}, func(s State) bool { return !s.Monitor }}, {"X01", Args{}, func(s State) bool { return s.Monitor }},
		{"F11", Args{}, func(s State) bool { return s.Keyboard }}, {"F12", Args{}, func(s State) bool { return s.Mouse }},
		{"F13", Args{}, func(s State) bool { return s.CDTray && !s.Peripheral }}, {"F14", Args{}, func(s State) bool { return !s.CDTray }},
		{"F30", Args{}, func(s State) bool { return s.Power == "сон" }}, {"F31", Args{}, func(s State) bool { return s.Power == "выключен" }},
		{"F32", Args{}, func(s State) bool { return s.Power == "перезагрузка" }},
		{"F33", Args{}, func(s State) bool { return s.Width == 1280 && s.Height == 1024 }}, {"F34", Args{}, func(s State) bool { return s.Width == 1152 && s.Height == 864 }},
		{"F35", Args{}, func(s State) bool { return s.Width == 1024 && s.Height == 768 }}, {"F36", Args{}, func(s State) bool { return s.Width == 800 && s.Height == 600 }},
		{"F37", Args{}, func(s State) bool { return s.Locked }}, {"F38", Args{}, func(s State) bool { return s.Cursor }}, {"F39", Args{}, func(s State) bool { return !s.Cursor }},
		{"F40", Args{}, func(s State) bool { return s.Keyboard && s.Mouse }}, {"F42", Args{}, func(s State) bool { return !s.AntiManager }}, {"F43", Args{}, func(s State) bool { return s.AntiManager }},
		{"F44", Args{}, func(s State) bool { return !s.Keyboard && !s.Mouse }}, {"F45", Args{}, func(s State) bool { return len(s.Load) == 5 && s.Load[2] == 65 }},
		{"F46", Args{Enabled: boolean(true)}, func(s State) bool { return s.PersistentLoad }},
		{"A02", Args{Enabled: boolean(true)}, func(s State) bool { return s.Peripheral }}, {"A03", Args{}, func(s State) bool { return s.StartMenu }}, {"X02", Args{}, func(s State) bool { return !s.StartMenu }},
		{"A04", Args{Enabled: boolean(false)}, func(s State) bool { return !s.Tray }}, {"A05", Args{Enabled: boolean(false)}, func(s State) bool { return !s.Taskbar }}, {"A06", Args{Enabled: boolean(false)}, func(s State) bool { return !s.Desktop }},
		{"A07", Args{Enabled: boolean(true)}, func(s State) bool { return s.Hotkeys }}, {"A08", Args{}, func(s State) bool { return !s.Session }}, {"A09", Args{Value: "120"}, func(s State) bool { return s.RefreshHz == 120 }},
		{"A14", Args{Enabled: boolean(true)}, func(s State) bool { return s.Observing }}, {"A15", Args{Value: "250"}, func(s State) bool { return s.FrameIntervalMS == 250 }},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			e := New("TEST")
			e.state.Keyboard = true
			e.state.Mouse = true
			e.state.Cursor = true
			e.state.AntiManager = true
			e.state.CDTray = true
			e.state.Monitor = false
			e.state.StartMenu = true
			r := action(t, e, tc.id, tc.args)
			if !tc.check(*r.State) {
				t.Fatalf("unexpected state %+v", r.State)
			}
			f, _ := Lookup(tc.id)
			if strings.ContainsAny(f.Mode, "DU") && !strings.Contains(r.Notice, "Учебная имитация") {
				t.Fatal("missing imitation marker")
			}
			reset := action(t, e, "X04", Args{})
			s := reset.State
			if s.Keyboard || s.Mouse || s.Cursor || s.AntiManager || s.CDTray || s.Peripheral || s.Hotkeys || s.Locked || s.StartMenu || s.PersistentLoad || s.Observing || s.Viewing || !s.Monitor || s.Power != "включён" || s.Width != 1280 || s.Height != 720 {
				t.Fatalf("reset %+v", s)
			}
		})
	}
	t.Run("A10", func(t *testing.T) {
		e := New("TEST")
		for _, tc := range []struct {
			v    string
			w, h int
		}{{"1280x720", 1280, 720}, {"1366x768", 1366, 768}, {"1920x1080", 1920, 1080}} {
			r := action(t, e, "A10", Args{Value: tc.v})
			if r.State.Width != tc.w || r.State.Height != tc.h {
				t.Fatal(r)
			}
		}
	})
	t.Run("F47", func(t *testing.T) {
		e := New("TEST")
		r := action(t, e, "F47", Args{})
		if !strings.Contains(r.Notice, "Учебная имитация") || r.Data.(map[string]string)["event"] == "" {
			t.Fatal(r)
		}
		if e.Snapshot().Power != "включён" {
			t.Fatal("changed machine")
		}
	})
	t.Run("X04", func(t *testing.T) {
		e := New("TEST")
		action(t, e, "F31", Args{})
		if action(t, e, "X04", Args{}).State.Power != "включён" {
			t.Fatal("reset failed")
		}
	})
}
func TestTimersAndNegativeValues(t *testing.T) {
	e := New("TEST")
	action(t, e, "F32", Args{})
	e.Tick(time.Now().Add(time.Second))
	if e.Snapshot().Power != "включён" {
		t.Fatal("reboot did not finish")
	}
	action(t, e, "F04", Args{Enabled: boolean(true)})
	action(t, e, "A15", Args{Value: "100"})
	action(t, e, "F46", Args{Enabled: boolean(true)})
	now := time.Now()
	for i := 0; i < 60; i++ {
		e.Tick(now.Add(time.Duration(i) * time.Second))
	}
	s := e.Snapshot()
	if s.Frame < 50 || len(s.Load) != 40 {
		t.Fatal("timer", s.Frame, len(s.Load))
	}
	action(t, e, "F04", Args{Enabled: boolean(false)})
	action(t, e, "F46", Args{Enabled: boolean(false)})
	before := e.Snapshot()
	e.Tick(now.Add(2 * time.Minute))
	if e.Snapshot().Frame != before.Frame || len(e.Snapshot().Load) != 0 {
		t.Fatal("timer did not stop")
	}
	for _, r := range []Request{{Operation: "A09", Args: Args{Value: "0"}}, {Operation: "A10", Args: Args{Value: "99999x99999"}}, {Operation: "A15", Args: Args{Value: "1"}}, {Operation: "F15", Args: Args{Text: strings.Repeat("x", 2049)}}, {Operation: "shell"}} {
		if e.Execute(context.Background(), r).OK {
			t.Fatal("bad input accepted", r.Operation)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e.Execute(ctx, Request{Operation: "F31"}).OK {
		t.Fatal("cancellation ignored")
	}
	// Returned snapshots and collection data must not expose mutable state.
	r := action(t, e, "F01", Args{})
	r.Data.(map[string]string)["injected"] = "x"
	r.State.Shares["injected2"] = "x"
	if len(e.Snapshot().Shares) != 1 {
		t.Fatal("mutable state escaped")
	}
}

func TestLegacyAdditionalViewItems(t *testing.T) {
	e := New("TEST")
	t.Run("X05", func(t *testing.T) {
		r := action(t, e, "X05", Args{})
		if !r.State.Expanded {
			t.Fatal("not expanded")
		}
		r = action(t, e, "X04", Args{})
		if r.State.Expanded {
			t.Fatal("not reset")
		}
	})
	t.Run("X06", func(t *testing.T) {
		r := action(t, e, "X06", Args{})
		if !strings.Contains(r.Notice, "Учебная имитация") || r.Data.(map[string]string)["event"] == "" {
			t.Fatal("unknown legacy semantics hidden")
		}
	})
}
