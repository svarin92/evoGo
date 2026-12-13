// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package renderer

import (
	"github.com/svarin92/evoGo/interfaces"
)

// Aliases for functional types.
type (
	GrammarProviderFactory     = interfaces.GrammarProviderFactory
)

// Interfaces imported to ensure architectural consistency.
type (
	IGrammarProvider           = interfaces.IGrammarProvider
	IProductionHistoryProvider = interfaces.IProductionHistoryProvider
    IPopulationStatsProvider   = interfaces.IPopulationStatsProvider
 
	IRenderer                  = interfaces.IRenderer

	// v1.4.7: optional mirror contract for the cellular fragments.
	ICellularFragmentRenderer  = interfaces.ICellularFragmentRenderer

	IRuleModel                 = interfaces.IRuleModel
)

// Structures imported to ensure architectural consistency.
type (
	ImmuneReport               = interfaces.ImmuneReport
	ZoneFragments              = interfaces.ZoneFragments
)