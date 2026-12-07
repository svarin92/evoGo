// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package controller

// controller/morphology.go — v1.3.0.
//
// Why this file and not genomizer.go: morphological discovery consumes
// PHENOTYPES (matter that the Genomizer produces but does not analyze as
// forms) and feeds the LinguisticPatternLibrary; it is a competence in its
// own right, not a method of the Genomizer. evocell, for its part, ships
// NOTHING of this file: it only receives the translation
// (DifferentiationSignal, immune imprints).

import (
	"sort"
	"strconv"
	"strings"

	"github.com/svarin92/evoGo/utils"
)

// UNIFYING PRINCIPLE (Saussure). Whatever the nature of the world's
// source (alphabetic, numeric, geometric, ontological), every
// regularity decomposes along two axes:
//
//   - SYNTAGMATIC AXIS (position): WHAT repeats WHERE. The "where"
//     is never a character index: it is a POSITION-SIGNATURE
//     (prefix / infix / suffix / period / progression), later
//     anchored in the BNF.
//   - PARADIGMATIC AXIS (substitution): WHO can occupy that position
//     without breaking the form. The class of interchangeable
//     instances IS the pattern.
//
// UNIVERSAL REGULARITY = (BNF anchor, position-signature, paradigm).
// This triple is agnostic of the alphabet's nature: the four sources
// are only interpretations that the host gives to the paradigm — at
// phenotype level, everything is already a string over an alphabet,
// and the host grammar acts as the metric ontology.
//
// PLACE OF LEVENSHTEIN: the distance function already exists in evoGo
// (utils/levenshtein.go) — Discover REUSES it, it does not rewrite it.
// It is the SYNTAGMATIC scout, never the general: at uniform cost it
// aligns sequences (suffixes, prefixes, templates), but it sees neither
// substitution classes (the paradigmatic), nor order relations
// (additive, periodic), nor the alphabet's structure. It aligns; the
// paradigm classifies.
//
// OPTIONS APPLIED in v1.3.0, among other possible ones:
//
//   - SUBSTITUTION MATRIX: UNIFORM (cost 1 everywhere, the native
//     behavior of utils/levenshtein.go). Deferred roadmap option:
//     a WEIGHTED matrix LEARNED BY EXPOSURE (acquired-immunity
//     mirror — the distance itself learns).
//   - RELATIONAL-PARADIGM RELATIONS: ADDITIVE (constant difference
//     between neighbors) and PERIODIC (repeated template) ship in
//     v1.3.0. Deferred to v1.4.0: MULTIPLICATIVE (constant ratio)
//     and SYMMETRIC (palindromes, mirrors).
//
// The gloss (glose) remains DERIVED FROM THE POSITION, never from an
// interpretation: final → "suffix", constant difference → "progression",
// repeated template → "period". This is the condition for four world
// natures to produce coherent glosses, and for Discover to never see
// the world's semantics.
//
// SELECTION: Discover never sees fitness — the hook fills
// recentPhenotypes ONLY with high-performing phenotypes (fitness ≥
// generation average, the same criterion as weakOn). Discovering
// shapes among the losers would be learning failure.

// MorphologicalPatterns implements the interfaces.IMorphologicalPatterns
// contract — the competence lives at the controller. The Genomizer is
// injected at the CONSTRUCTOR (controller-to-controller wiring, legal
// within evoGo: same package, no import cycle); the hook only ever sees
// the CONTRACT and remains ignorant of the injection.
type MorphologicalPatterns struct {
	genomizer *Genomizer  // reads the symbol table / anchors (BNF anchoring)
}

// NewMorphologicalPatterns builds the discovery engine wired to its
// Genomizer: BNF anchoring requires the Genomizer's matter (symbol
// table, TerminalsOf).
func NewMorphologicalPatterns(g *Genomizer) *MorphologicalPatterns {
	return &MorphologicalPatterns{genomizer: g}
}

var _ IMorphologicalPatterns = (*MorphologicalPatterns)(nil)

// place: the phase-A candidate location — the universal encoding 
// (position-signature, paradigm material) before BNF enrichment.
// Internal controller data: it accompanies NO contract.
type place struct {
	position      string    // position-signature: prefix | infix | suffix | period | progression
	segments      []string  // distinct repeated segments observed at this position
	anchorSymbols []string  // the material tested against the BNF (segments, unit runes, or observed values)
}

// Discover analyzes the generation's high-performing phenotypes and 
// proposes shape subcategories ATTACHED to a BNF non-terminal.
// INVARIANT (mirror of the evocell boundary): every discovered pattern 
// carries its host non-terminal — a subcategory without a BNF anchor is 
// REJECTED AT DISCOVERY, not downstream.
func (mp *MorphologicalPatterns) Discover(phenotypes []string, threshold float64) []MorphologicalPattern {
	
	if len(phenotypes) == 0 || mp.genomizer == nil {
		return nil
	}

	// --- PHASE A: SYNTAGMATIC (where it repeats) — no gloss, no decision.
	places := mp.repeatedSegments(phenotypes)

	// --- PHASE B: PARADIGMATIC (who substitutes there) ---
	patterns := make([]MorphologicalPattern, 0)
	
	for _, pl := range places {
		support := supportOf(pl, phenotypes)
	
		if support < threshold {
			continue  // pattern too rare: the hook will not re-graft on it
		}
	
		nt, ok := mp.anchorOf(pl)
	
		if !ok {
			continue  // INVARIANT: no BNF anchor → rejected at discovery
		}
	
		patterns = append(patterns, MorphologicalPattern{
			NonTerminal: nt,
			Profile:     glossOf(pl),
			Instances:   pl.segments,
			Support:     support,
		})
	}

	// Determinism: identical inputs → identical outputs, generation
	// after generation (a requirement of the gloses and the DOT render).
	sort.Slice(patterns, func(i, j int) bool {
	
		if patterns[i].NonTerminal != patterns[j].NonTerminal {
			return patterns[i].NonTerminal < patterns[j].NonTerminal
		}
	
		return patterns[i].Profile < patterns[j].Profile
	})
	
	return patterns
}

// repeatedSegments — PHASE A. Pure accumulation, mirror of the tissue:
// pairwise alignment of similar phenotypes via utils/levenshtein.go
// (uniform substitution matrix, v1.3.0), extraction of the repeated
// segments and of their position-signature, plus the two relational
// detectors of v1.3.0 (additive, periodic). No gloss, no decision.
func (mp *MorphologicalPatterns) repeatedSegments(phenotypes []string) []place {
	byPosition := map[string]map[string]bool{}
	anchorByPosition := map[string][]string{} // position → BNF anchor material
	addSegments := func(position string, segments ...string) {
		
		if byPosition[position] == nil {
			byPosition[position] = map[string]bool{}
		}
		
		for _, s := range segments {
			byPosition[position][s] = true
		}
	
	}

	for i := 0; i < len(phenotypes); i++ {
	
		for j := i + 1; j < len(phenotypes); j++ {
			a, b := phenotypes[i], phenotypes[j]
	
			if a == b || len(a) < 2 || len(b) < 2 {
				continue
			}
	
			maxLen := len(a)
	
			if len(b) > maxLen {
				maxLen = len(b)
			}
	
			// Similar pair scout: uniform matrix (v1.3.0).
			if utils.LevenshteinDistance(a, b) > maxLen/2 {
				continue
			}
	
			seg := longestCommonSubstring(a, b)
	
			if len(seg) < 2 {
				continue
			}
	
			pos := positionOf(seg, a)
			addSegments(pos, seg)
	
			// BNF anchor material: the segment's RUNES, not the string
			// itself. On a letter-level BNF (terminals = individual
			// letters), a multi-character segment ("gold", "en") is
			// NEVER a terminal: anchoring on the string would reject
			// every closed paradigm by construction. The runes
			// (g,o,l,d / e,n) anchor the pattern on the non-terminal
			// whose terminal set covers them — the natural BNF
			// ancestor of the zone. Mirror of the periodic detector's
			// treatment of its unit. On a word-level grammar, the full
			// segment should ALSO be tested (cf. roadmap); for evoGo's
			// current grammars, the runes suffice.
			for _, r := range seg {
				anchorByPosition[pos] = appendUnique(anchorByPosition[pos], string(r))
			}
	
		}
	
	}

	// Relational detectors (v1.3.0): periodic templates and additive
	// progressions — regularities invisible to edit distance.
	for _, p := range phenotypes {
	
		if unit, factor := periodicUnit(p); factor >= 2 && len(unit) >= 1 {
	
			// PERIODIC: the instances are the repeated units; the BNF
			// anchor material is the unit's SYMBOLS (each rune).
			addSegments("period", unit)
	
			for _, r := range unit {
				anchorByPosition["period"] = appendUnique(anchorByPosition["period"], string(r))
			}
	
		}
	
		if deltas, values, ok := additiveProgression(p); ok {
			
			// ADDITIVE: the observed VALUES are the grammatical material 
			// (the deltas are the relation, not the terminals); the deltas 
			// gloss the pattern.
			addSegments("progression", values...)
			addSegments("progression", deltas...)
			anchorByPosition["progression"] = values
		}
	
	}

	places := make([]place, 0, len(byPosition))
	
	for position, segSet := range byPosition {
		segments := sortedKeys(segSet)
		anchor := segments
	
		if material, ok := anchorByPosition[position]; ok && len(material) > 0 {
			anchor = material
		}
	
		places = append(places, place{
			position:      position,
			segments:      segments,
			anchorSymbols: anchor,
		})
	
	}
	
	sort.Slice(places, func(i, j int) bool {
	
		if places[i].position != places[j].position {
			return places[i].position < places[j].position
		}
	
		return places[i].segments[0] < places[j].segments[0]
	})
	
	return places
}

// anchorOf — the BNF anchor of a place. CLOSED PARADIGM: every anchor
// symbol must be a terminal of the candidate zone (tested via
// Genomizer.TerminalsOf); the most specific zone (smallest terminal
// set covering all symbols) wins. The derivation belongs to the
// Genomizer — Discover never guesses the anchor.
func (mp *MorphologicalPatterns) anchorOf(pl place) (string, bool) {
	
	if len(pl.anchorSymbols) == 0 {
		return "", false
	}
	
	best, bestSize := "", 0
	
	for _, nt := range sortedKeys(mp.genomizerTerminalSets()) {
		terminals := mp.genomizer.TerminalsOf(nt)
		covered := true
	
		for _, sym := range pl.anchorSymbols {
			found := false
	
			for _, t := range terminals {
	
				if t == sym {
					found = true
					break
				}
	
			}
	
			if !found {
				covered = false
				break
			}
	
		}
	
		if covered && (best == "" || len(terminals) < bestSize) {
			best, bestSize = nt, len(terminals)
		}
	
	}
	
	if best == "" {
		return "", false
	}
	
	return best, true
}

// genomizerTerminalSets returns the symbol table's keys (the
// non-terminals) as a set — the anchor candidates.
func (mp *MorphologicalPatterns) genomizerTerminalSets() map[string]bool {
	set := map[string]bool{}
	
	for nt := range mp.genomizer.GetSymbols() {
		set[nt] = true
	}
	
	return set
}

// supportOf — the frequency of the place within the high-performing
// phenotypes: the fraction of phenotypes exhibiting at least one of
// the place's instances at its position.
func supportOf(pl place, phenotypes []string) float64 {
	hits := 0
	
	for _, p := range phenotypes {
	
		for _, seg := range pl.segments {
			matched := false
	
			switch pl.position {
			case "prefix":
				matched = strings.HasPrefix(p, seg)
			case "suffix":
				matched = strings.HasSuffix(p, seg)
			case "period":
				if unit, factor := periodicUnit(p); factor >= 2 {
					matched = unit == seg
				}
			case "progression":
				if _, _, ok := additiveProgression(p); ok {
					matched = true
				}
			default:  // infix and any future position
				matched = strings.Contains(p, seg)
			}
	
			if matched {
				hits++
				break
			}
	
		}
	
	}
	
	return float64(hits) / float64(len(phenotypes))
}

// glossOf — the LEGITIMATE host-side gloss: the name is DERIVED from
// the observed position (final → "suffix", initial → "prefix",
// constant difference → "progression", repeated template →
// "period"), never posited beforehand, never an interpretation of
// the world's content.
func glossOf(pl place) string {
	
	switch pl.position {
	case "prefix":
		return "prefix"
	case "infix":
		return "infix"
	case "suffix":
		return "suffix"
	case "period":
		return "period"
	case "progression":
		return "progression"
	default:
		return pl.position
	}

}

// longestCommonSubstring returns the longest common substring of two
// strings ("" if none). Deterministic: the first maximum found.
func longestCommonSubstring(a, b string) string {
	best := ""
	
	for i := 0; i < len(a); i++ {
	
		for j := i + 1; j <= len(a); j++ {
			candidate := a[i:j]
	
			if len(candidate) > len(best) && strings.Contains(b, candidate) {
				best = candidate
			}
	
		}
	
	}
	
	return best
}

// positionOf classifies a segment's position-signature within its
// phenotype: prefix, suffix or infix.
func positionOf(seg, phenotype string) string {
	
	switch {
	case strings.HasPrefix(phenotype, seg):
		return "prefix"
	case strings.HasSuffix(phenotype, seg):
		return "suffix"
	default:
		return "infix"
	}

}

// periodicUnit detects a periodic template: the smallest unit u such
// that the phenotype is u repeated factor ≥ 2 times (e.g. "abab" →
// "ab", 2). Returns ("", 1) when not periodic.
func periodicUnit(p string) (string, int) {
	n := len(p)

	for size := 1; size <= n/2; size++ {

		if n%size != 0 {
			continue
		}

		unit := p[:size]

		if strings.Repeat(unit, n/size) == p {
			return unit, n / size
		}

	}

	return "", 1
}

// additiveProgression detects an ADDITIVE relation (v1.3.0): the
// phenotype splits into numeric tokens whose consecutive differences
// are constant (e.g. "1 3 5 7" → deltas ["+2"], values [1 3 5 7]).
// Multiplicative and symmetric relations are deferred to v1.4.0.
func additiveProgression(p string) (deltas []string, values []string, ok bool) {
	tokens := strings.FieldsFunc(p, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '|'
	})

	if len(tokens) < 3 {
		return nil, nil, false
	}

	nums := make([]int, 0, len(tokens))

	for _, t := range tokens {
		v, err := strconv.Atoi(strings.TrimSpace(t))

		if err != nil {
			return nil, nil, false // not a numeric world: honest silence
		}

		nums = append(nums, v)
	}

	diff := nums[1] - nums[0]

	for i := 2; i < len(nums); i++ {

		if nums[i]-nums[i-1] != diff {
			return nil, nil, false
		}

	}

	delta := strconv.Itoa(diff)

	if diff >= 0 {
		delta = "+" + delta
	}

	vals := make([]string, 0, len(nums))

	for _, v := range nums {
		vals = append(vals, strconv.Itoa(v))
	}

	return []string{delta}, vals, true
}

// sortedKeys — deterministic set iteration everywhere.
func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))

	for k := range set {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	return keys
}

// appendUnique — append if not already present (order-preserving).
func appendUnique(list []string, s string) []string {

	for _, v := range list {

		if v == s {
			return list
		}

	}
	return append(list, s)
}
