// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package webui

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed web/index.html web/app.js
var webFS embed.FS

// startServer launches the server in a goroutine. Stdlib only.
func startServer(h *hub, addr string) {
	mux := http.NewServeMux()

	// SSE endpoint consumed by app.js.
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, ok := w.(http.Flusher)

		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		ch := h.subscribe()
		defer h.unsubscribe(ch)
		fmt.Fprint(w, "event: connected\ndata: {}\n\n")
		flusher.Flush()

		// Replays the history for clients that connected late.
        for _, data := range h.replayHistory() {
            fmt.Fprintf(w, "event: evogo\ndata: %s\n\n", data)
            flusher.Flush()
        }

		for {

			select {
			case data := <-ch:
				fmt.Fprintf(w, "event: evogo\ndata: %s\n\n", data)
				flusher.Flush()
			case <-r.Context().Done():
				return
			}

		}

	})

	// Embedded static files (webui/web/index.html, app.js).
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))

	go func() { _ = http.ListenAndServe(addr, mux) }()
}