package engine

import (
	"log-engine/core"
	"sync"
)

type StatsStore struct {
	mu    sync.RWMutex
	stats map[string]any
}

func StartEngine(channel <-chan core.LogLine, store *StatsStore) {
	for log := range channel {
		store.mu.Lock()

		store.stats[log]

		store.mu.Unlock()
	}
}
