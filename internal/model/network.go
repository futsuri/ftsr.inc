package model

import "time"

func (e *Engine) resetNetwork() {
	e.state.NetworkRX = 1024
	e.state.NetworkTX = 512
	e.state.NetworkUpdated = e.state.Updated
	e.lastNetwork = time.Time{}
}

// NetworkStats возвращает синтетический интерфейс и счётчики из независимого снимка.
func NetworkStats(s State) []map[string]any {
	return []map[string]any{{"name": "DEMO-NET", "mac": "02:00:00:00:00:01", "rx_bytes": s.NetworkRX, "tx_bytes": s.NetworkTX, "source": "синтетические счётчики", "updated": s.NetworkUpdated}}
}

func (e *Engine) sampleNetwork(now time.Time) {
	e.state.NetworkRX += 64
	e.state.NetworkTX += 32
	e.state.NetworkUpdated = now.UTC()
	e.lastNetwork = now
}
