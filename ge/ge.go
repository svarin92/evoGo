// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package ge

import (
	"fmt"
	"log"
	"math/rand"
	"sort"

	"github.com/svarin92/evoGo/evaluator"
	"github.com/svarin92/evoGo/model"
	"github.com/svarin92/evoGo/operators"
	"github.com/svarin92/evoGo/renderer"
	"github.com/svarin92/evoGo/utils"
)

// Evaluate initial population.
func EvaluateFitness(
	population *Population,
	fitnessFunction FitnessFunc,
) error {

	// Scan each individual in the population.
	for _, ind := range population.individuals {

		if ind.GetPhenotype() != nil && ind.GetPhenotype() != "" {

			// Assess the individual's fitness.
			if err := ind.Evaluate(fitnessFunction); err != nil {
				return fmt.Errorf("error during Evaluate: %w", err)
			}

		}

		// If the fitness level is below a threshold, mark the productions as 
		// failed.
		if ind.GetFitness() < 0.2 {

    		for _, production := range ind.GetProductionHistory() {
        		population.AddToFailedProductions(production, ind.GetFitness())
    		}
		
		}

	}

	// Update successful productions for the current population.
    population.UpdateSuccessfulProductions(population.GetIndividuals())

	return nil
}

// SearchLoop executes the grammatical evolution (GE) loop to find an optimal 
// individual that matches the target.
//
// Parameters:
// - maxGenerations: Maximum number of generations to simulate.
// - populationSize: Population size at each generation.
// - grammar: Grammar used to generate phenotypes.
// - target: Target to reach (e.g., a string like "golden").
// - replacementFunc: Function to replace individuals between generations 
//   (e.g., GenerationalReplacement).
// - selectionFunc: Function to select parents (e.g., TournamentSelection).
// - fitnessFunction: Function to evaluate the fitness of individuals.
// Returns:
// - IIndividual: The best individual found after evolution.
// - error: An error if evolution fails (e.g., empty population, invalid 
//   grammar).
func SearchLoop(
	maxGenerations int,
	populationSize int,
	grammar IGrammar,
	target any,
	replacementFunc ReplacementFunc,
	  // func([]IIndividual, []IIndividual, int) []IIndividual
	selectionFunc  SelectionFunc,
	  // func([]IIndividual, int) []IIndividual
	fitnessFunction FitnessFunc,
	opts ...SearchOption,
	  // Variadic parameter, optional
) (IIndividual, error) {
	cfg := new(SearchConfig)
    for _, opt := range opts { opt(cfg) }

	// Create a template function. WithTemplate() (v1.4.8): the host
    // may replace the single-target coercion with a per-individual
    // template (multi-modal regimes) — the ncrna rung stays alive,
    // only its direction becomes plural.
    templateFunc := evaluator.NewTemplate(target)
	
    if cfg.templateOverride != nil {
        templateFunc = cfg.templateOverride
    }

	// Create the initial population.
    population, err := NewPopulation(populationSize, grammar)

    if err != nil {
        return nil, fmt.Errorf("failed to create population: %w", err)
    }

	// Injection immediately after creation: the hook is in place
	// BEFORE the first tick of the tissue.
    if cfg.hook != nil {
        population.SetHybridizationHook(cfg.hook)
    }	

	// Create a Renderer for the rendering functions.
    // renderer := renderer.NewRenderer(population.genomizer)

	// Renderer: the one injected via WithRendererFor; defaults to console.
    rendererFor := cfg.rendererFor

	if rendererFor == nil {
		rendererFor = func(grammarProvider IGrammarProvider) IRenderer {
			return renderer.NewRenderer(grammarProvider)
		}
	}

	r := rendererFor(population.genomizer)

	// Define the size of the elite and the tournament.
    eliteSize := max(int(float64(populationSize) * 0.1), 1)
    
	tournamentSize := 3

	// Evaluate initial population.
	if err := EvaluateFitness(population, fitnessFunction); err != nil {
		return nil, fmt.Errorf("failed to evaluate initial fitness: %w", err)
	}

	// Finding the best initial individual.
	bestEver := FindBestIndividual(population.individuals)
	bestGeneration := 1  // Initialize with the first generation

	// Sort a list of individuals in descending order (i.e., from highest 
	// to lowest).
	// individuals = sort.Sort(sort.Reverse(individuals))
	population.individuals = SortDescending(population.individuals)

	// Print statistics at the fisrt generation.
	r.PrintStats(population, 1, GENERATION_SIZE)

	// Iterate through generations using the step function to evolve 
	// populations, keeping track of the best individual found so far 
	// and printing statistics at each generation.
	var generation int = 2

	stepCfg := StepConfig{
		Elite:       eliteSize,
		Tournament:  tournamentSize,
		Renderer:    r,  // the renderer traverses down to the immune corrections

		// Template (v1.4.8): the built-in target template, or the host's
		// override (WithTemplate) — the ncrna rung stays alive in
		// every regime, only its direction may become plural.
		Template:    templateFunc,
		Replacement: replacementFunc,
		Selection:   selectionFunc,
		Fitness:     fitnessFunction,
		Hook:        cfg.hook,  // v1.4.7: the fragments assertion point reads it
	}

	for ; generation <= maxGenerations+1; generation++ {
		var err error
		var currentBestEver IIndividual

		stepCfg.Generation = generation  // seul champ variable de la boucle		

		// Hybridization hook (nil-safe, no-op without cellular module).
		population.genomizer.NotifyGenerationStart(generation, population.individuals)
		
		population, currentBestEver, err = Step(
			population, 
			grammar, 
			bestEver,
			stepCfg,
		)

		if err != nil {
			return nil, fmt.Errorf("failed at generation %d: %w", generation, err)
		}

		// Update bestEver and bestGeneration if a 	new best individual is 
		// found.
        if currentBestEver.GetFitness() > bestEver.GetFitness() {
            bestEver = currentBestEver
            bestGeneration = generation  // Update the generation of the best individual
        }

		// AFTER the evaluation, the module collects (HarvestByOrgan on the
		// evoCell side) the generation results, including bestEver.
		population.genomizer.NotifyGenerationEnd(generation, population.individuals)

		r.PrintStats(population, generation, GENERATION_SIZE)
	}

    // Display the best individual details.
    r.DisplayIndividualDetails(bestEver, bestGeneration)

    // Display the grammatical derivation.
    r.PrintGrammaticalDerivation(bestEver)

    // Export the derivation to DOT format.
    if err := r.ExportToDOT(bestEver, "best_ever.dot"); err != nil {

		// -- Error --
        log.Printf("Failed to export to DOT: %v", err)

    } else {
		log.Printf("Successfully exported derivation to best_individual.dot")
	}

	return bestEver, nil
}

// Perform some evolutionary computation steps (e.g., selection, Random
// matching, crossover, mutation). Step() first exploits good solutions 
// via crossover, then explores around these solutions via mutation.
//
// The crossover → mutation chain is a standard and relevant practice 
// in evolutionary algorithms (such as genetic algorithms or genetic 
// programming). Crossbreeding combines the characteristics of two parents 
// to produce children that inherit their "good" properties. But, it does 
// not create new genetic information, it simply rearranges what already 
// exists. Without mutation, the population could quickly stagnate (lack of
// diversity). 
// Mutation introduces new random variations into the genome. In nature, 
// mutations are random errors during DNA replication. While often neutral or 
// harmful, they are sometimes beneficial and enable evolution. Mutation allows 
// exploring new areas of the search space (avoiding local optima), maintaining 
// genetic diversity in the population, essential to avoid premature 
// convergence, and "repairing" solutions that might be stuck in a suboptimal
// state.
func Step(
	population *Population,
	grammar IGrammar,
	bestEver IIndividual,
	cfg StepConfig,
) (*Population, IIndividual, error) {

	// 1. Selection of parents.
	//
	// Selection creates a pool of potential parents from the current 
	// population (individuals). But, it does not yet randomly choose two 
	// specific parents from the parent pool to perform a cross. By randomly 
	// choosing pairs (matching) from this pool, the algorithm is allowed to 
	// explore different combinations of genomes, which is crucial for 
	// diversity.
	//
	// For each parent, we organize a tournament between 3 random individuals,
	// and we keep the best one. This creates moderate selection pressure,
	// favoring the best individuals without completely eliminating diversity.
	iParents := cfg.Selection(population.individuals, cfg.Tournament)  // tournamentSize = 3

	// Verification of the uniqueness of individuals in parents.
    if AreAllIndividualsIdentical(iParents) {
        
        // Return a copy of the current population.
        return population, bestEver, nil
    }

	// 2. Crossover parents and add to the new population.
	//
	// GENERATION_SIZE must be even (because each crossover produces two 
	// children).

	// Creation of the new population.
	newIndividuals := make([]IIndividual, 0, len(population.individuals))

	for len(newIndividuals) < GENERATION_SIZE {

		// Random matching.
		p0, p1 := iParents[rand.Intn(len(iParents))], iParents[rand.Intn(len(iParents))]

		// Avoid p0 == p1: we avoid crossing a parent with himself.
		for p0 == p1 {
			p1 = iParents[rand.Intn(len(iParents))]
		}

		// Crossover.
		child0, child1 := operators.OnePointCrossover(p0, p1, true)

		newIndividuals = append(newIndividuals, child0, child1)
	}

	// Truncation if necessary (if GENERATION_SIZE is odd).
	if len(newIndividuals) > GENERATION_SIZE {
		newIndividuals = newIndividuals[:GENERATION_SIZE]
	}

	// 3. Population mutation by codon.
	//
	// Each codon is mutated independently of the others. This allows for 
	// detailed exploration of the genome without disrupting the individual too
	// drastically. A typical probability is 0.01 to 0.1 (1% to 10%). Too high, 
	// it could destroy good solutions. Conversely, too low, it could slow down 
	// exploration.
	newIndividuals = operators.Mutate(newIndividuals, MUTATION_PROBABILITY)  // mutationProbability = 0.01
	
	// Repair after mutation (Context 1): the mutation can corrupt the genome 
	// Early repair prevents errors from being propagated to subsequent 
	// generations.
    for i := range newIndividuals {

        if err := newIndividuals[i].Repair(population.genomizer); err != nil {
            
			// -- Warning --
			log.Printf("Step: Repair impossible for individual %d after mutation: %v", i, err)
            
			// Option: replace with a new random individual.
            newIndividuals[i] = model.NewIndividual(GenerateRandomGenome())
        }

    }

    // 4. Generation of phenotypes of new individuals.
    for _, ind := range newIndividuals {

        if err := ind.GeneratePhenotype(population.genomizer); err != nil {
            return nil, nil, fmt.Errorf("failed to generate phenotype: %w", err)
        }

    }

	// 5. Evaluate the fitness of the new population.
	evalPop := &Population{
		individuals: newIndividuals,
		genomizer: population.genomizer,
		immuneSys:   population.immuneSys,
	}

	if err := EvaluateFitness(evalPop, cfg.Fitness); err != nil {
		return nil, nil, fmt.Errorf("failed to evaluate fitness: %w", err)
	}

	// 6. Correction of suboptimal genomes using linguistic patterns.

	// Calculate the average fitness of the population.
	var fitnessVals []float64
	
	for _, ind := range newIndividuals {
	
		if ind.GetPhenotype() != nil {
        	fitnessVals = append(fitnessVals, ind.GetFitness())
    	}
	
	}

	averageFitness := utils.Average(fitnessVals)

	// Accumulator initialization (structures in interfaces/renderer.go).
	report := ImmuneReport{Generation: cfg.Generation}
	var treatedSum float64
	var treatedCount float64

    for i, ind := range newIndividuals {

		if ind.GetFitness() < 1.0 {
   
            concreteInd, isIndividual := ind.(*Individual)

			// ← immune report: capture taken BEFORE any treatment of the 
			// individual. 'beforeFitness' will be used for calculating the 
			// deltas for 'Notable' entries.
			beforeFitness := 0.0

            if isIndividual && !concreteInd.GetExhausted() && concreteInd.GetFitness() > 0.0 {
				report.Treated++
				beforeFitness = concreteInd.GetFitness()
				treatedSum += beforeFitness
				treatedCount++
			}

			// Apply the corrections in order.
			if isIndividual && !concreteInd.GetExhausted() && concreteInd.GetFitness() > 0.0 {  // All "sick" individuals are treated
			
				// (Non-coding RNAs): Rapid and adaptive response (such as
				// ncRNAs that regulate gene expression in real time).
				// NIL-SAFE GUARD (v1.4.8): a nil Template must never
				// panic the cascade — the rung is skipped and the
				// remaining rungs proceed. In practice the template is
				// ALWAYS alive: the built-in target template, or the
				// host's WithTemplate override (plural antibody).
                if cfg.Template != nil {
                if ok, err := population.CorrectByTemplate(concreteInd, cfg.Template, cfg.Fitness); err != nil {
                    
					// -- Error --
					log.Printf("Template fix failure:: %v", err)

					// Repair after failure (Context 2): if a correction (e.g., 
					// CorrectByTemplate, CorrectGenome) fails or degrades 
					// fitness, the individual may be in an inconsistent state. 
					// A post-correction repair restores a valid state.
                	if repairErr := newIndividuals[i].Repair(population.genomizer); repairErr != nil {

						// -- Error --
                    	log.Printf("Failed to repair: %v", repairErr)
						
                	}

                } else if ok {
                    newIndividuals[i] = concreteInd
					report.Template++  // CorrectByTemplate (ARN non-codants)
					report.Notable = append(report.Notable, IndividualFix{
						Phenotype: fmt.Sprintf("%v", concreteInd.GetPhenotype()),
						Before:    beforeFitness,
						After:     concreteInd.GetFitness(),
						Mechanism: "ncrna",
					})
                
					if concreteInd.GetFitness() >= 1.0 { continue }  // Move to the next individual if the target is reached

				}

                } // end of the nil-safe template guard (v1.4.8)

			// -- Debug --
        	// log.Printf("RepairIndividual: individual.dynamicRules after CorrectByTemplate: %v", concreteInd.GetDynamicRules())
        	// log.Printf("RepairIndividual: individual.dynamicRuleStack after CorrectByTemplate: %v", concreteInd.GetDynamicRuleStack())

            }
			
            if isIndividual && !concreteInd.GetExhausted() && concreteInd.GetFitness() < 0.9 {

				// (lymphocytes B/T): A global and systemic response (such as 
				// lymphocytes eliminating entire cells if they are defective).
                if ok, err := population.CorrectByGenome(concreteInd, newIndividuals, 0.7, averageFitness, cfg.Fitness); err != nil {
            
					// -- Error --
					log.Printf("Step - After CorrectByGenome: Genome error: %v", err)

                } else if ok {
                    newIndividuals[i] = concreteInd
					report.Genome++  // CorrectByGenome (lymphocytes B/T)
					report.Notable = append(report.Notable, IndividualFix{
						Phenotype: fmt.Sprintf("%v", concreteInd.GetPhenotype()),
						Before:    beforeFitness,
						After:     concreteInd.GetFitness(),
						Mechanism: "lymphocyte",
					})

					if concreteInd.GetFitness() >= 1.0 { continue }  // Move to the next individual if the target is reached
				
				}

			// -- Debug --
        	// log.Printf("RepairIndividual: individual.dynamicRules after CorrectByGenome: %v", concreteInd.GetDynamicRules())
        	// log.Printf("RepairIndividual: individual.dynamicRuleStack after CorrectByGenome: %v", concreteInd.GetDynamicRuleStack())

            }
			
 			if isIndividual && !concreteInd.GetExhausted() && concreteInd.GetFitness() < 0.95 {

				// (repair enzymes): Localized and targeted response to 
				// structural motifs (such as site-specific DNA repair).
				if ok, err := population.CorrectByGrammaticalPaths(concreteInd, 0.8, cfg.Fitness); err != nil {

					// -- Error --
                    log.Printf("Step - After CorrectByGrammaticalPaths: Grammatical error: %v", err)
                
					concreteInd.SetExhausted(true)
				} else if ok {
                    newIndividuals[i] = concreteInd
					report.Enzymes++  // CorrectByGrammaticalPaths (repair enzymes)
					report.Notable = append(report.Notable, IndividualFix{
						Phenotype: fmt.Sprintf("%v", concreteInd.GetPhenotype()),
						Before:    beforeFitness,
						After:     concreteInd.GetFitness(),
						Mechanism: "enzyme",
					})
                }

			// -- Debug --
        	// log.Printf("RepairIndividual: individual.dynamicRules after CorrectByGenome: %v", concreteInd.GetDynamicRules())
        	// log.Printf("RepairIndividual: individual.dynamicRuleStack after CorrectByGenome: %v", concreteInd.GetDynamicRuleStack())

			}			

			// (acquired immunity): unlike the innate correctors above
			// (gated below 0.95), acquired refinement targets
			// NEAR-OPTIMAL individuals: its whole purpose is the last
			// few percent (e.g. a violated learned motif in an
			// otherwise perfect phenotype), so its gate is anything
			// short of perfect.
			if isIndividual && !concreteInd.GetExhausted() && concreteInd.GetFitness() < 1.0 {

				// (acquired immunity): a learned, localized response to the 
				// emerging profiles of the hybridization module (such as 
				// antibodies recognizing a previously encountered antigen). 
				// Innate repair (above) runs first; acquired knowledge 
				// refines what it left.
				if ok, err := population.CorrectByAcquiredProfile(concreteInd, cfg.Fitness); err != nil {

					// -- Error --
					log.Printf("Step - After CorrectByAcquiredProfile: Acquired error: %v", err)

				} else if ok {
					newIndividuals[i] = concreteInd
					report.Acquired++  // CorrectByAcquiredProfile (acquired immunity)
					report.Notable = append(report.Notable, IndividualFix{
						Phenotype: fmt.Sprintf("%v", concreteInd.GetPhenotype()),
						Before:    beforeFitness,
						After:     concreteInd.GetFitness(),
						Mechanism: "acquired",
					})
				}

			}

			if isIndividual && concreteInd.GetExhausted() {
				report.Exhausted++
			}
						
		}
    
	}

	// (acquired immunity, elites — v1.4.2): the living elites of the
	// CURRENT population are diagnosed here, BEFORE replacement.
	// Until now they escaped every corrector: GenerationalReplacement
	// re-injects them as copies AFTER the immune cascade, so the best
	// individual could carry a violated learned motif forever (e.g.
	// "go_den" staying at 0.99 while the consolidated profiles
	// diagnose it as "gol@initial"). The acquired corrector exists
	// exactly for these last few percent. The repair stays PARTIAL
	// (localized motif repair, strict improvement only): a full
	// rewrite still belongs to the evolutionary loop alone. Gate:
	// fitness < 1.0 (the exhausted flag is NOT gated here, cf. the
	// comment below).
	if cfg.Elite > 0 && len(population.individuals) > 0 {

		elites := make([]IIndividual, len(population.individuals))
		copy(elites, population.individuals)
		sort.Slice(elites, func(a, b int) bool {
			return elites[a].GetFitness() > elites[b].GetFitness()
		})

		for i := 0; i < cfg.Elite && i < len(elites); i++ {

			concreteInd, isIndividual := elites[i].(*Individual)

			// The exhausted flag is deliberately NOT gated here
			// (v1.4.3). Exhaustion is earned against the INNATE
			// correctors (template/genome/enzyme), whose repair
			// attempts posited intermediates the grammar could not
			// reduce — it says nothing about the acquired channel,
			// which reasons from a different knowledge base (the
			// learned profiles). An exhausted elite still carries a
			// VALID phenotype worth the last few percent (cf. the
			// "golnen" elite: 0.99 forever, exhausted at gen 2 while
			// the profiles diagnose it as one motif away). Safety is
			// unchanged: tryAcquiredCandidate restores the full state
			// (exhaustion included) on every failure, and a KEPT
			// repair means a fresh genome rebuilt from the candidate —
			// the chronic flag is obsolete, the elite is redeemed.
			if !isIndividual || concreteInd.GetFitness() >= 1.0 {
				continue
			}

			wasExhausted := concreteInd.GetExhausted()

			beforeElite := concreteInd.GetFitness()

			if fixed, err := population.CorrectByAcquiredProfile(concreteInd, cfg.Fitness); err != nil {

				// -- Error --
				log.Printf("Step - Elite acquired correction: Acquired error: %v", err)

			} else if fixed {
				concreteInd.SetExhausted(false)  // remission: the repair redeemed the elite
				report.Acquired++  // CorrectByAcquiredProfile (acquired immunity)
				if wasExhausted {
					log.Printf("Step - Elite acquired correction: exhausted elite redeemed (%v)", concreteInd.GetPhenotype())
				}
				report.Notable = append(report.Notable, IndividualFix{
					Phenotype: fmt.Sprintf("%v", concreteInd.GetPhenotype()),
					Before:    beforeElite,
					After:     concreteInd.GetFitness(),
					Mechanism: "acquired",
				})
			}
		}
	}

	// ← immune report: before/after averages. BeforeAvg: average fitness 
	// of individuals treated at the start; AfterAvg: average fitness of 
	// the population after the cascade (NaN-safe if no one was treated).
	report.BeforeAvg = 0
	
	if treatedCount > 0 {
		report.BeforeAvg = treatedSum / treatedCount
	}
	
	afterVals := make([]float64, 0, len(newIndividuals))
	
	for _, ind := range newIndividuals {
	
		if ind.GetPhenotype() != nil {
			afterVals = append(afterVals, ind.GetFitness())
		}
	
	}
	
	report.AfterAvg = utils.Average(afterVals)

	// ← immune report: sort "Notable" items by descending delta, truncate
	// to 3 (a "spectacular" threshold established at delta >= +0.2).
	sort.Slice(report.Notable, func(a, b int) bool {
		da := report.Notable[a].After - report.Notable[a].Before
		db := report.Notable[b].After - report.Notable[b].Before
		return da > db
	})
	
	kept := report.Notable
	
	if len(kept) > 3 {
		kept = kept[:3]
	}
	
	report.Notable = kept

	// Only one publication per generation.
	cfg.Renderer.PrintImmuneReport(report)

	// Cellular fragments (v1.4.7): the zone-by-zone split of the
	// module's knowledge into healthy (exported) and toxic (revoked)
	// motifs. OPTIONAL ON BOTH SIDES — the hook exposes the read
	// contract (ICellularFragmentSource), the renderer the mirror
	// contract (ICellularFragmentRenderer); absent either: silence,
	// no fallback, no behavior change. This assertion point is the
	// only place where the module's knowledge and the renderer meet:
	// the host never imports the module.
	if cfg.Hook != nil {
		if src, ok := cfg.Hook.(ICellularFragmentSource); ok {
			if rep, ok := cfg.Renderer.(ICellularFragmentRenderer); ok {
				rep.PrintCellularFragments(cfg.Generation, src.CellularFragments())
			}
		}
	}

	// 7. Updating meta-knowledge (before correction).
	population.UpdateSuccessfulProductions(newIndividuals)
    population.UpdatePatternLibrary(newIndividuals)

	// 8. Replace the sorted individuals with the new populations.
	population.individuals = cfg.Replacement(newIndividuals, population.individuals, cfg.Elite)  // eliteSize = 1

	// 9. Update best ever sample if needed.
	currentBest := FindBestIndividual(population.individuals)
    
	if currentBest.GetFitness() > bestEver.GetFitness() {
        bestEver = currentBest
    }

	return population, bestEver, nil
}