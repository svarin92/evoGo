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