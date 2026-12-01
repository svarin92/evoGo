// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

// MorphologicalPatterns discovers regularities in the form of
// high-performing phenotypes (e.g., "golden" = root + suffix; the
// -en/-ish/-ly endings found in English adjectives). This serves
// as an enhancement to the existing LinguisticPatternLibrary: while
// the library already learns patterns of PRODUCTION, it is now
// being extended to include patterns related to the FORM of the
// phenotype.
//
// Bio-inspiration: innate immunity recognizes generic motifs
// (such as bacterial LPS) without prior exposure, whereas acquired
// immunity refines this recognition through exposure. Morphological
// patterns represent a form of "linguistic acquired immunity"—
// learned through exposure to phenotypes that prove successful.

type IMorphologicalPatterns interface {

	// Discover analyzes high-performing phenotypes from the generation
	// and proposes subcategories (e.g., Profile{"root", ...}, 
	// Profile{"suffix", ...}) that are ATTACHED to a non-terminal in 
	// the BNF. Each discovered pattern carries its host non-terminal — 
	// a subcategory lacking a BNF anchor is rejected at the discovery 
	// stage, rather than later on.
	Discover(phenotypes []string, threshold float64) []MorphologicalPattern
}

type MorphologicalPattern struct {
	NonTerminal string  // BNF anchor (e.g., "string_tail") — mandatory
	Profile string      // subcategory (e.g., "suffix", "root")
	Instances []string  // e.g., ["en", "ish", "ly"] for the suffix
	Support float64     // frequency in high-performing phenotypes
}