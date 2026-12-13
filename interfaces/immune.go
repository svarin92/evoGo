// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package interfaces

/* Acquired immunity (v1.4.0) */

// AcquiredProfile is one zone's consolidated emerging profile, exported by
// an external hybridization module (evoCell). Motifs is the learned,
// non-negotiable label: zero or more "seq@class" motifs joined by "|",
// where seq is a terminal sequence and class is an ordinal position class
// ("initial", "medial", "final") in the protocol shared with evoCell
// (PositionClasses). The host never translates or renames these classes:
// the protocol is the contract.
type AcquiredProfile struct {
	NonTerminal string  // the grammar zone that learned the profile
	Motifs      string  // "seq@class|seq@class|..."
	Support     float64 // mean relative support of the member motifs
}

// IAcquiredProfileSource is the read-only contract by which a
// hybridization hook exposes its consolidated emerging profiles. The
// profiles are the module's own knowledge: the host type-asserts the
// contract and never imports the module.
type IAcquiredProfileSource interface {
	AcquiredProfiles() []AcquiredProfile
}

// IAcquiredImmunityBinder is the optional mirror wiring contract,
// symmetric to IHybridizationBinder: at attachment time
// (Population.SetHybridizationHook), evoGo injects the profile source into
// the Genomizer. A Genomizer that does not implement it is simply not
// wired (no silent fallback anywhere).
type IAcquiredImmunityBinder interface {
	BindAcquiredProfiles(source IAcquiredProfileSource)
}

// IAcquiredImmunityReporter is the optional FEEDBACK contract of acquired
// immunity (v1.4.1): after every attempted repair, the corrector reports
// the outcome PER (zone, motif) — never per candidate string. This is
// the host's only honest channel to tell the learner how its knowledge
// performed: a source that implements it can build a toxicity memory
// (stop proposing candidates from motifs whose repairs systematically
// fail) and redeem motifs on success. kept=true: the repair strictly
// improved fitness and was kept; kept=false: the candidate was restored
// (no improvement, or a rebuild failure). A source that does not
// implement it simply receives no feedback (no behavior change).
type IAcquiredImmunityReporter interface {
	ReportRepairOutcome(zone, motif string, kept bool)
}

/* Cellular fragments (v1.4.7): healthy vs toxic knowledge, per zone */

// ZoneFragments is one grammar zone's immune knowledge, split by its
// PROMISE: Healthy is the exported profile (the motifs that still
// vouch for repairs, "seq@class" joined by "|"), Toxic lists the
// motifs whose repair promise is REVOKED (withdrawn from the export
// by the module's toxicity memory). The host renders both; it never
// interprets them (the same protocol as AcquiredProfile).
type ZoneFragments struct {
	NonTerminal string   // the grammar zone that learned the knowledge
	Healthy      string   // "seq@class|seq@class|..." — the exported profile
	Support      float64  // mean relative support of the exported members
	Toxic        []string // "seq@class" motifs withdrawn at the toxicity threshold
}

// ICellularFragmentSource is the optional READ contract by which a
// hybridization hook exposes its per-zone healthy and toxic motifs.
// The host type-asserts it (never imports the module): a hook that
// does not implement it has no toxicity memory to show — silence.
type ICellularFragmentSource interface {
	CellularFragments() []ZoneFragments
}

// ICellularFragmentRenderer is the optional mirror contract on the
// renderer side: a renderer that implements it receives the zone
// fragments once per generation (aggregated alongside the immune
// report). The console renderer stays silent by design — the pool
// CSV and the web UI carry this knowledge.
type ICellularFragmentRenderer interface {
	PrintCellularFragments(generation int, fragments []ZoneFragments)
}
