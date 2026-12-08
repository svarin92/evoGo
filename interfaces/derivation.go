// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

// interfaces/derivation.go — v1.3.0.
// One interfaces file per boundary: hybridization.go (the bridge, v1.2.0), 
// derivation.go (the Genomizer's reading monopoly, v1.3.0), morphology.go 
// (the morphology contract + its data, v1.3.0).

// IDerivationResolver surfaces the Genomizer's DERIVATION-READING competences 
// up to an external adapter WITHOUT importing the controller. It GENERALIZES 
// and REPLACES the former ITerminalResolver: the two questions belong to the 
// same family — "which terminals can this zone produce?" (TerminalsOf) and
// "which zone of this individual limps?" (WeakestNT) — and receive the same 
// architectural answer: derivation belongs to the Genomizer; the hook merely 
// ASKS for it. One contract, one injection: never two fields pointing at the 
// same object.
type IDerivationResolver interface {

	// TerminalsOf returns the terminals a non-terminal can produce — the raw 
	// material of zone filtering (ZoneSpec.Terminals).
	TerminalsOf(nonTerminal string) []string
	
	// WeakestNT returns the weakest non-terminal of an individual's derivation
	// — the raw material of graft targeting.
	WeakestNT(ind IIndividual) (string, bool)

	// SymbolTable returns the grammar as NATIVE data (v1.3.1): non-terminal → 
	// the symbol texts of its productions (the BNF hierarchy). The adapter 
	// pre-processes it (NewGrammarZoning): the tissue's topology derives from 
	// the grammar — evocell imports nothing of evoGo's models.
	SymbolTable() map[string][]string
}

// IHybridizationBinder is the OPTIONAL wiring contract through which evoGo 
// hands the Genomizer's competences to an external hook at attachment time 
// (Population.SetHybridizationHook): derivation reading (IDerivationResolver) 
// and morphological discovery (IMorphologicalPatterns). A hook that does not 
// need them simply does not implement this interface — evoGo never imports 
// the external module, it only type-asserts the contract.
type IHybridizationBinder interface {
	BindDerivationContext(resolver IDerivationResolver, patterns IMorphologicalPatterns)
}
