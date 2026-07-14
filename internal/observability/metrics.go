package observability

import "sync/atomic"

type Metrics struct {
	CommandsTotal     atomic.Uint64
	CommandsSucceeded atomic.Uint64
	CommandsFailed    atomic.Uint64
	ConnectionsActive atomic.Uint64
	BytesReceived     atomic.Uint64
	BytesSent         atomic.Uint64
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) RecordCommand(success bool) {
	m.CommandsTotal.Add(1)
	if success {
		m.CommandsSucceeded.Add(1)
	} else {
		m.CommandsFailed.Add(1)
	}
}
