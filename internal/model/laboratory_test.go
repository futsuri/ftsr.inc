package model

import (
	"context"
	"strings"
	"testing"
)

func TestLaboratoryRestrictions(t *testing.T) {
	e := New("LAB")
	e.SetLaboratory()
	if e.Execute(context.Background(), Request{Operation: "N01"}).OK {
		t.Fatal("real system data exposed")
	}
	out := action(t, e, "F18", Args{})
	if !strings.Contains(out.State.Processes["owned-helper"], "Виртуальный") {
		t.Fatal("real helper attempted")
	}
	out = action(t, e, "F16", Args{})
	if len(out.State.Processes) != 1 {
		t.Fatal("virtual helper disappeared")
	}
	action(t, e, "F17", Args{Name: "owned-helper"})
	if len(e.Snapshot().Processes) != 0 {
		t.Fatal("virtual helper remained")
	}
	if e.Execute(context.Background(), Request{Operation: "F18", Args: Args{Text: "anything"}}).OK {
		t.Fatal("arbitrary argument accepted")
	}
}
