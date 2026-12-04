package model

import (
	"testing"
	"time"
)

func TestNetworkMonitoring(t *testing.T) {
	e := New("TEST")
	start := action(t, e, "F05", Args{Enabled: boolean(true)})
	before := start.State.NetworkRX
	base := time.Now().Add(2 * time.Second)
	e.Tick(base)
	sample := e.Snapshot()
	if sample.NetworkRX <= before || !sample.NetworkUpdated.Equal(base.UTC()) {
		t.Fatal("network sample did not advance")
	}
	action(t, e, "F04", Args{Enabled: boolean(true)})
	action(t, e, "A15", Args{Value: "100"})
	e.Tick(base.Add(100 * time.Millisecond))
	if e.Snapshot().NetworkRX != sample.NetworkRX {
		t.Fatal("image interval changed network cadence")
	}
	e.Tick(base.Add(time.Second))
	if e.Snapshot().NetworkRX <= sample.NetworkRX {
		t.Fatal("periodic sample stopped")
	}
	stop := action(t, e, "F05", Args{Enabled: boolean(false)})
	e.Tick(base.Add(5 * time.Second))
	after := e.Snapshot()
	if after.NetworkRX != stop.State.NetworkRX || after.Frame <= stop.State.Frame {
		t.Fatal("network stop not independent of image view")
	}
	if NetworkStats(after)[0]["rx_bytes"] != after.NetworkRX {
		t.Fatal("statistics differ from snapshot")
	}
}
