// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

type ImmuneReport struct { 
	Generation int
	Template, Genome, Enzymes, Acquired, Treated, Exhausted int 
	BeforeAvg, AfterAvg float64
    Notable []IndividualFix 
}

type IndividualFix struct { 
	Phenotype string
	Before, After float64
    Mechanism string 
}

// IRenderer defines the contract for rendering.
type IRenderer = interface {
	DisplayIndividualDetails(provider IProductionHistoryProvider, generation int)
	ExportToDOT(provider IProductionHistoryProvider, filename string) error
	PrintGrammaticalDerivation(provider IProductionHistoryProvider)
	PrintOriginalRules()
	PrintImmuneReport(report ImmuneReport)	
	PrintStats(provider IPopulationStatsProvider, generation int, generationSize int)
	PrintSuccessfulProductions()
}

// RendererFactory is a function that provides an IRenderer.
type RendererFactory func() IRenderer