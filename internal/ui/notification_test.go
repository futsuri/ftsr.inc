package ui

import (
	"complex/internal/client"
	"testing"
	"time"
)

func TestNotificationCursor(t *testing.T) {
	start := time.Now()
	n := newNotificationCursor(start)
	if n.consume(start.Add(-time.Hour), true) {
		t.Fatal("historical event sounded")
	}
	first := start.Add(time.Second)
	if !n.consume(first, true) {
		t.Fatal("first arriving node did not sound")
	}
	if n.consume(first, true) {
		t.Fatal("duplicate alert")
	}
	muted := first.Add(time.Second)
	if n.consume(muted, false) {
		t.Fatal("mute ignored")
	}
	if n.consume(muted, true) {
		t.Fatal("muted history replayed")
	}
	if !n.consume(muted.Add(time.Second), true) {
		t.Fatal("new loss alert missed")
	}
}

func TestNotificationUsesEventType(t *testing.T) {
	start := time.Now()
	n := newNotificationCursor(start)
	events := []client.Event{{Time: start.Add(time.Second), Node: "доступность", Action: "N12", Result: "успех"}}
	if n.consumeEvents(events, true) {
		t.Fatal("node text mistaken for availability event")
	}
	events = append(events, client.Event{Time: start.Add(2 * time.Second), Node: "Узел", Action: "доступность", Result: "доступен"})
	if !n.consumeEvents(events, true) {
		t.Fatal("availability event missed")
	}
}
