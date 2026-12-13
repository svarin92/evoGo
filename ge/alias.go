// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package ge

import (
	"github.com/svarin92/evoGo/config"
	"github.com/svarin92/evoGo/interfaces"
	"github.com/svarin92/evoGo/model"
	"github.com/svarin92/evoGo/renderer"
)

// Aliases for functional types.
type (
	FitnessFunc        = interfaces.FitnessFunc
	ReplacementFunc    = interfaces.ReplacementFunc
	SelectionFunc      = interfaces.SelectionFunc
	TemplateFunc       = interfaces.TemplateFunc
)

// Interfaces imported to ensure architectural consistency.
type (
	IGrammar           = interfaces.IGrammar
	IGrammarProvider   = renderer.IGrammarProvider
	IIndividual        = interfaces.IIndividual
	IHybridizationHook = interfaces.IHybridizationHook
	IRuleModel         = interfaces.IRuleModel

	IGenomizer         = interfaces.IGenomizer
	IImmune            = interfaces.IImmune
	IRenderer          = renderer.IRenderer

	// v1.3.0: derivation reading surfaced to hybridized modules.
	IDerivationResolver  = interfaces.IDerivationResolver
	IHybridizationBinder  = interfaces.IHybridizationBinder
	IMorphologicalPatterns = interfaces.IMorphologicalPatterns

	// v1.4.0: acquired immunity (consolidated emerging profiles).
	IAcquiredProfileSource  = interfaces.IAcquiredProfileSource
	IAcquiredImmunityBinder = interfaces.IAcquiredImmunityBinder

	// v1.4.7: cellular fragments (healthy vs toxic motifs, per zone).
	ICellularFragmentSource   = interfaces.ICellularFragmentSource
	ICellularFragmentRenderer = interfaces.ICellularFragmentRenderer
)

// Structures imported to ensure architectural consistency.
type (
	ImmuneReport       = interfaces.ImmuneReport
	IndividualFix      = interfaces.IndividualFix
	ZoneFragments      = interfaces.ZoneFragments
)

// Alias ​​for concrete types.
type (
	Individual         = model.Individual
)

const (
	CODONS_SIZE          = config.CODONS_SIZE
	GENERATION_SIZE      = config.GENERATION_SIZE
	MUTATION_PROBABILITY = config.MUTATION_PROBABILITY
)