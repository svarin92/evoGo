// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package webui

import (
	"github.com/svarin92/evoGo/renderer"
)

// currentHub stores the hub from the current run for the demonstration export
// (static publication on GitHub Pages).
var currentHub *hub

// ServerRendererFor returns the factory to be passed to ge.WithRendererFor: 
// population.genomizer. Since this only exists during the first tick of 
// SearchLoop, this "factory of factories" is called from main.go without any 
// provider as an argument.
func ServerRendererFor(addr string) func(renderer.IGrammarProvider) renderer.IRenderer {
	return func(grammarProvider renderer.IGrammarProvider) renderer.IRenderer {
		h := newHub()
		currentHub = h  // for ExportHistory
		startServer(h, addr)
		return renderer.NewWebRenderer(
			grammarProvider,  
			h.publishEvent,
			nil,  // delegate console: nil to avoid duplicate stdout
		)
	}
}