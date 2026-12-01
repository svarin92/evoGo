// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package webui

import (
	"github.com/svarin92/evoGo/interfaces"
	"github.com/svarin92/evoGo/renderer"
)

// Interfaces imported to ensure architectural consistency.
type (
	IGrammarProvider = renderer.IGrammarProvider
	IRenderer        = interfaces.IRenderer
)

// Aliases for concrete types.
type (
	Event            = renderer.Event
)