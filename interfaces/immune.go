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
