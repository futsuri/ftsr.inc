package ui

import (
	"complex/internal/client"
	"time"
)

// notificationCursor отделяет новые события от восстановленной истории и событий при выключенном звуке.
type notificationCursor struct{ after time.Time }

func newNotificationCursor(started time.Time) *notificationCursor {
	return &notificationCursor{after: started}
}
func (n *notificationCursor) consume(latest time.Time, enabled bool) bool {
	if !latest.After(n.after) {
		return false
	}
	n.after = latest
	return enabled
}

func (n *notificationCursor) consumeEvents(events []client.Event, enabled bool) bool {
	var latest time.Time
	for _, event := range events {
		if event.Action == "доступность" && event.Time.After(latest) {
			latest = event.Time
		}
	}
	return n.consume(latest, enabled)
}
