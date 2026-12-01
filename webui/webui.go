// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package webui

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// ExportHistory writes the complete history of the run in JSON format: 
// an array of events —  the very same events that the SSE replay sends 
// to late-joining clients.
func ExportHistory(w io.Writer) error {

	if currentHub == nil {
		return fmt.Errorf("ExportHistory: no hub (web renderer not created)")
	}

	currentHub.mu.Lock()
	defer currentHub.mu.Unlock()
	data, err := json.Marshal(currentHub.history)

	if err != nil {
		return fmt.Errorf("ExportHistory: %w", err)
	}

	_, err = w.Write(data)
	return err
}

// The hub broadcasts events to all connected SSE clients.
type hub struct {
	mu sync.Mutex
	clients map[chan []byte]struct{}
	history []Event  // replay buffer for late-joining clients
}

func newHub() *hub {
	return &hub{clients: make(map[chan []byte]struct{})}
}

// publishEvent serializes a render event and broadcasts it to all clients.
func (h *hub) publishEvent(ev Event) {
	data, err := json.Marshal(ev)

	if err != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	h.history = append(h.history, ev)

	for ch := range h.clients {
		
		select {
		case ch <- data:
		default:
		}

	}

}

// replayHistory returns a frozen copy of the history; it is called before 
// entering the SSE loop in server.go.
func (h *hub) replayHistory() [][]byte {
    h.mu.Lock()
    defer h.mu.Unlock()
    out := make([][]byte, 0, len(h.history))
    
	for _, ev := range h.history {
    
		if data, err := json.Marshal(ev); err == nil {
            out = append(out, data)
        }
    
	}
    
	return out
}

func (h *hub) subscribe() chan []byte {
	ch := make(chan []byte, 64)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *hub) unsubscribe(ch chan []byte) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
	close(ch)
}