// Package realtime broadcasts hints, never message contents. PostgreSQL owns history.
package realtime

import "sync"

type Hub struct {
	mu        sync.Mutex
	listeners map[chan struct{}]string
}

func New() *Hub { return &Hub{listeners: make(map[chan struct{}]string)} }

func (h *Hub) Subscribe(room string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	h.listeners[ch] = room
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.listeners, ch)
		h.mu.Unlock()
	}
}

func (h *Hub) Changed(room string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch, id := range h.listeners {
		if room == id {
			// One pending refresh covers any number of additional messages.
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}
