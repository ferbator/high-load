package domain

import "sync"

type MetricsBuffer struct {
	mu       sync.RWMutex
	values   map[string][]float64
	window   int
	capacity int
}

func NewMetricsBuffer(window, capacity int) *MetricsBuffer {
	return &MetricsBuffer{
		values:   make(map[string][]float64),
		window:   window,
		capacity: capacity,
	}
}

func (b *MetricsBuffer) Add(deviceID string, value float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	buf := append(b.values[deviceID], value)
	if len(buf) > b.capacity {
		buf = buf[len(buf)-b.capacity:]
	}
	b.values[deviceID] = buf
}

func (b *MetricsBuffer) Window(deviceID string) []float64 {
	values := b.values[deviceID]
	if len(values) <= b.window {
		return values
	}
	return values[len(values)-b.window:]
}
