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
