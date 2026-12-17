// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package ge

type SearchOption func(*SearchConfig)

// RendererFor constructs a renderer from the genomic provider, which 
// is available only after the population has been created in SearchLoop.
type RendererFor func(grammarProvider IGrammarProvider) IRenderer

type SearchConfig struct {
    hook IHybridizationHook
    rendererFor RendererFor  // factory called after NewPopulation

    // templateOverride (v1.4.8): replaces the BUILT-IN target template
    // with a host-supplied one. For SINGLE-TARGET regimes the built-in
    // template (coercion toward the target's shape) is the fastest rung
    // of the immune cascade; for MULTI-MODAL regimes (a fitness
    // landscape with thousands of optima, e.g. a lexicon) that single
    // shape is an INTENTION LEAK toward one optimum the landscape may
    // refuse to attest. The honest fix is NOT to disconnect the ncrna
    // rung (that amputates the cascade) but to give it a PLURAL
    // antibody: a per-individual template steered by the host — e.g.
    // toward the nearest real word of the world. The rung stays alive;
    // only its direction becomes multi-modal.
    templateOverride TemplateFunc
}

// WithHybridizationHook attaches an external module (e.g., evocell) to the 
// population created by SearchLoop — the ONLY injection point, since the 
// population is created inside the loop.
func WithHybridizationHook(hook IHybridizationHook) SearchOption {
    return func(c *SearchConfig) { c.hook = hook }
}

// WithRendererBuilder injects the renderer factory (console, web, or 
// hybrid) into SearchLoop. Without this option, the loop defaults to 
// the console renderer.
func WithRendererFor(f RendererFor) SearchOption {
    return func(cfg *SearchConfig) { cfg.rendererFor = f }
}

// WithTemplate replaces the built-in target template of the ncrna
// repair rung with a host-supplied TemplateFunc. For multi-modal
// regimes (a landscape with thousands of optima): the rung stays
// ALIVE, steered per individual by the host — never disconnected.
// Nil is ignored (the built-in target template applies).
func WithTemplate(f TemplateFunc) SearchOption {
    return func(cfg *SearchConfig) {

        if f != nil {
            cfg.templateOverride = f
        }
        
    }
}

/* StepConfig */

// StepConfig groups together the settings for an evolutionary step in Step.
// The evolutionary data (population, grammar, best individual) remain
// explicit parameters of Step: their nature changes with each iteration,
// whereas the settings do not.
type StepConfig struct {
	Elite        int              // elites retained per generation
	Tournament   int              // size of the selection tournament
	Generation   int              // number of the current generation
	Renderer     IRenderer        // output (stats, derivation, immunity)
	Template     TemplateFunc     // template function (non-coding RNA response)
	Replacement  ReplacementFunc  // generational replacement
	Selection    SelectionFunc    // parental selection
	Fitness      FitnessFunc      // evaluation of phenotypes

	// Hook (v1.4.7): the hybridization hook attached to the search —
	// nil-safe by contract. Step's cellular-fragments assertion point
	// reads it (ICellularFragmentSource): absent hook or absent
	// renderer contract: silence, no fallback. The SAME object the
	// genomizer holds (SetHybridizationHook): no copy of the module's
	// state, only the shared reference.
	Hook         IHybridizationHook
}