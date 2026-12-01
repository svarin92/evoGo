// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package renderer

/* Exports */

// New Renderer creates a new Renderer with a grammar provider.
func NewRenderer(grammarProvider IGrammarProvider) IRenderer {
	return new(Renderer).Create(
		func() IGrammarProvider { return grammarProvider },
	)
}

// NewWebRenderer is the factory called by webui.NewServerRenderer. 
// 'delegate' can be nil (UI only) or the existing console renderer, 
// used to preserve stdout logs alongside the SSE stream.
func NewWebRenderer(
	grammarProvider IGrammarProvider,
	publish func(Event),
	delegate IRenderer,
) *WebRenderer {
	return new(WebRenderer).Create(
		func() IGrammarProvider { return grammarProvider }, 
		publish, 
		delegate,
	)
}