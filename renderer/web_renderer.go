// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package renderer

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"
)

// An "Event" is a message pushed to the browser via SSE. The "Type" field is
// used on the JavaScript side to distinguish between different UI panels.
type Event struct {
	Timestamp time.Time `json:"ts"`
	Type      string    `json:"type"`
	Payload   any       `json:"payload"`
}

// Individual Details Payload: record for the best individual.
type IndividualDetailsPayload struct {
	Generation  int     `json:"generation"`
	Phenotype   string  `json:"phenotype"`
	Fitness     float64 `json:"fitness"`
	Genome      []int   `json:"genome"`
	UsedCodons  int     `json:"usedCodons"`
}

// DerivationStep: a production within the grammatical derivation path, along 
// with its fitness.
type DerivationStep struct {
	Index    int     `json:"index"`
	Symbol   string  `json:"symbol"`
	Terminal bool    `json:"terminal"`
	Fitness  float64 `json:"fitness"`
}

// StatsPayload: statistics for a generation.
type StatsPayload struct {
	Generation     int     `json:"generation"`
	GenerationSize int     `json:"generationSize"`
	BestFitness    float64 `json:"bestFitness"`
	AverageFitness float64 `json:"averageFitness"`
	StdDev         float64 `json:"stdDev"`
	Evals          int     `json:"evals"`
}

// ImmunePayload: an aggregated immune report for a generation.
type ImmunePayload struct {
	Generation int          `json:"generation"`
	Active     bool         `json:"active"`    // true if at least one correction
	Template   int          `json:"template"`  // Non-coding RNAs
	Genome     int          `json:"genome"`    // lymphocytes B/T
	Enzymes    int          `json:"enzymes"`   // repair enzymes
	Acquired   int          `json:"acquired"`  // acquired immunity (learned profiles)
	Treated    int          `json:"treated"`
	Exhausted  int          `json:"exhausted"`
	BeforeAvg  float64      `json:"beforeAvg"`
	AfterAvg   float64      `json:"afterAvg"`
	Notable    []NotableFix `json:"notable"`   // the most spectacular corrections
}

// NotableFix: a significant individual fix (before/after delta).
type NotableFix struct {
	Phenotype string  `json:"phenotype"`
	Before    float64 `json:"before"`
	After     float64 `json:"after"`
	Mechanism string  `json:"mechanism"` // "ncrna" | "lymphocyte" | "enzyme"
}

// FragmentRow: one grammar zone's immune knowledge, split by promise.
type FragmentRow struct {
	NonTerminal string   `json:"nonTerminal"` // the zone (a derivation symbol)
	Healthy     []string `json:"healthy"`     // exported motifs ("seq@class")
	Toxic       []string `json:"toxic"`       // withdrawn motifs (revoked promise)
	Support     float64  `json:"support"`
}

// FragmentsPayload: the cellular fragments of a generation, zone by zone.
type FragmentsPayload struct {
	Generation int           `json:"generation"`
	Rows       []FragmentRow `json:"rows"`
}

// PopulationRow: a population individual for the daisyUI table.
type PopulationRow struct {
	Phenotype string  `json:"phenotype"`
	Fitness   float64 `json:"fitness"`
	Status    string  `json:"status"`  // "elite" | “warn” | “low” (thresholds 0.8 / 0.5)
}

// PopulationPayload: entire population or sample.
type PopulationPayload struct {
	Generation   int             `json:"generation"`
	Rows         []PopulationRow `json:"rows"`
	Total        int             `json:"total"`
	StatusCounts StatusCounts    `json:"statusCounts"`
}

// StatusCounts : actual headcount by status, for the distribution bar.
type StatusCounts struct {
	Elite int `json:"elite"`
	Warn  int `json:"warn"`
	Low   int `json:"low"`
}

// Stratified sample sizes (to be adjusted according to the populations).
const (
	sampleTop = 10  // best fitness (the converging elite)
	sampleLow = 5   // weaker (stagnant genomes)
	sampleMid = 5   // randomly drawn from the middle
)

// populationSample limits the display to significant individuals: heads, 
// tail, and random middle. The display order becomes fitness descending 
// (the original genome order is lost in the display).
func populationSample(rows []PopulationRow) []PopulationRow {
	
	if len(rows) <= sampleTop+sampleLow+sampleMid {
		return rows
	}

	sort.Slice(rows, func(a, b int) bool { return rows[a].Fitness > rows[b].Fitness })
	out := append([]PopulationRow{}, rows[:sampleTop]...)
	mids := rows[sampleTop : len(rows)-sampleLow]
	
	for i := 0; i < sampleMid; i++ {
		out = append(out, mids[rand.Intn(len(mids))])
	}
	
	out = append(out, rows[len(rows)-sampleLow:]...)
	return out
}

// WebRenderer implements IRenderer by publishing JSON events.
type WebRenderer struct {
	grammarProvider IGrammarProvider
	publish         func(Event)  // connected to the SSE hub (webui package)
	delegate        IRenderer    // optional: existing console renderer
}

// Create initializes the WebRenderer with the same factory as Renderer.
func (w *WebRenderer) Create(
	grammarProvider GrammarProviderFactory,
	publish func(Event),
	delegate IRenderer,
) *WebRenderer {
	w.grammarProvider = grammarProvider()
	w.publish = publish
	w.delegate = delegate
	return w
}

// isTerminal delegates to the Genomizer via IGrammarProvider: a symbol that 
// is not present in the symbol table is a terminal.
func (w *WebRenderer) isTerminal(symbol string) bool {
	 return w.grammarProvider.IsTerminal(symbol)
}

// statusBadge replicates the color thresholds of the current renderer.
func statusBadge(fitness float64) string {
	
	switch {
	case fitness >= 0.8:
		return "elite"
	case fitness >= 0.5:
		return "warn"
	default:
		return "low"
	}

}

func (w *WebRenderer) emit(eventType string, payload any) {
	
	if w.publish == nil {
		return
	}
	
	w.publish(Event{Timestamp: time.Now(), Type: eventType, Payload: payload})
}

// Display Individual Details outputs the record for the best individual.
func (w *WebRenderer) DisplayIndividualDetails(provider IProductionHistoryProvider, generation int) {
	w.emit("individual", IndividualDetailsPayload{
		Generation: generation,
		Phenotype:  fmt.Sprintf("%v", provider.GetPhenotype()),
		Fitness:    provider.GetFitness(),
		Genome:     provider.GetGenome(),
		UsedCodons: provider.GetUsedCodons(),
	})
	
	if w.delegate != nil {
		w.delegate.DisplayIndividualDetails(provider, generation)
	}

}

// ExportToDOT generates the derivation graph (sequence of productions) in 
// Graphviz format; the delegate, if present, is still called in parallel 
// (intentional dual output: identical console and web files).
func (w *WebRenderer) ExportToDOT(provider IProductionHistoryProvider, filename string) error {
	var b strings.Builder
	b.WriteString("digraph derivation {\n  rankdir=LR;\n  node [shape=plaintext];\n")
	prev := -1

	for _, production := range provider.GetProductionHistory() {

		if len(production) == 0 {
			continue
		}

		parts := make([]string, 0, len(production))

		for _, sym := range production {
			t := strings.Trim(strings.TrimSpace(sym.GetText()), "'")
			parts = append(parts, t)
		}

		i := prev + 2  // 1-based node numbering
		fmt.Fprintf(&b, "  n%d [label=%q];\n", i, fmt.Sprintf("%d. %s", i, strings.Join(parts, " ")))

		if prev > 0 {
			fmt.Fprintf(&b, "  n%d -> n%d;\n", prev, i)
		}

		prev = i
	}

	b.WriteString("}\n")

	if err := os.WriteFile(filename, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("ExportToDOT: %w", err)
	}

	if w.delegate != nil {
		return w.delegate.ExportToDOT(provider, filename)
	}

	return nil
}

// PrintGrammaticalDerivation outputs the complete grammatical derivation path.
func (w *WebRenderer) PrintGrammaticalDerivation(provider IProductionHistoryProvider) {
	steps := make([]DerivationStep, 0)

	for _, production := range provider.GetProductionHistory() {

		if len(production) == 0 {
			continue
		}

		parts := make([]string, 0, len(production))

		for _, sym := range production {
			t := strings.Trim(strings.TrimSpace(sym.GetText()), "'")
			parts = append(parts, t)
		}
		
		steps = append(steps, DerivationStep{
			Index:    len(steps) + 1,
			Symbol:   strings.Join(parts, " "),
			Terminal: w.isTerminal(strings.TrimSpace(production[0].GetText())),
			Fitness:  w.grammarProvider.GetAverageFitness(production),
		})
	}

	w.emit("derivation", struct {
		Phenotype string           `json:"phenotype"`
		Fitness   float64          `json:"fitness"`
		Steps     []DerivationStep `json:"steps"`
	}{
		Phenotype: fmt.Sprintf("%v", provider.GetPhenotype()),
		Fitness:   provider.GetFitness(),
		Steps:     steps,
	})

	if w.delegate != nil {
		w.delegate.PrintGrammaticalDerivation(provider)
	}

}

// PrintImmuneReport outputs the aggregated immune report for the generation
// (active/resting status, count by mechanism, and before/after deltas).
func (w *WebRenderer) PrintImmuneReport(report ImmuneReport) {
	total := report.Template + report.Genome + report.Enzymes + report.Acquired
	notable := make([]NotableFix, 0, len(report.Notable))

	for _, f := range report.Notable {
		notable = append(notable, NotableFix{
			Phenotype: f.Phenotype, Before: f.Before, After: f.After, Mechanism: f.Mechanism,
		})
	}

	w.emit("immune", ImmunePayload{
		Generation: report.Generation,
		Active:     total > 0,
		Template:   report.Template,
		Genome:     report.Genome,
		Enzymes:    report.Enzymes,
		Acquired:   report.Acquired,
		Treated:    report.Treated,
		Exhausted:  report.Exhausted,
		BeforeAvg:  report.BeforeAvg,
		AfterAvg:   report.AfterAvg,
		Notable:    notable,
	})

	if w.delegate != nil {
		w.delegate.PrintImmuneReport(report)
	}

}

// PrintCellularFragments implements the optional ICellularFragmentRenderer
// contract (v1.4.7): it publishes the zone-by-zone split of the hybrid
// module's knowledge into healthy (exported) and toxic (revoked) motifs.
// The WebRenderer never interprets the motifs — "seq@class" is the shared
// protocol, the browser renders it verbatim.
func (w *WebRenderer) PrintCellularFragments(generation int, fragments []ZoneFragments) {

	if len(fragments) == 0 {
		return // honest silence: no knowledge, no event
	}

	rows := make([]FragmentRow, 0, len(fragments))

	for _, f := range fragments {
		rows = append(rows, FragmentRow{
			NonTerminal: f.NonTerminal,
			Healthy:     splitMotifs(f.Healthy),
			Toxic:       f.Toxic,
			Support:     f.Support,
		})
	}

	w.emit("fragments", FragmentsPayload{Generation: generation, Rows: rows})

	if w.delegate != nil {
		if rep, ok := w.delegate.(ICellularFragmentRenderer); ok {
			rep.PrintCellularFragments(generation, fragments)
		}
	}

}

// splitMotifs splits a "seq@class|seq@class" profile into its members,
// preserving the module's order. An empty profile yields an empty slice.
func splitMotifs(profile string) []string {

	if profile == "" {
		return nil
	}

	return strings.Split(profile, "|")
}

// PrintStats outputs the generation statistics (fitness curve).
func (w *WebRenderer) PrintStats(provider IPopulationStatsProvider, generation int, generationSize int) {
	rows := make([]PopulationRow, 0)
	var best, sum float64
	var bestPhenotype string
	individuals := provider.GetIndividuals()

	for _, ind := range individuals {
		f := ind.GetFitness()
		ph := fmt.Sprintf("%v", ind.GetPhenotype())
		rows = append(rows, PopulationRow{Phenotype: ph, Fitness: f, Status: statusBadge(f)})
		sum += f

		if f > best {
			best, bestPhenotype = f, ph
		}

	}

	n := float64(len(rows))
	stdDev := 0.0

	if n > 0 {
		mean := sum / n

		for _, r := range rows {
			stdDev += (r.Fitness - mean) * (r.Fitness - mean)
		}

		stdDev = sqrtOf(stdDev / n)
	}

	// Actual numbers per status, calculated on the COMPLETE population
	// before sampling (base of the UI distribution bar).
	counts := StatusCounts{}

	for _, row := range rows {
	
		switch row.Status {
		case "elite":
			counts.Elite++
		case "warn":
			counts.Warn++
		default:
			counts.Low++
		}
	
	}	

	w.emit("population", PopulationPayload{
		Generation:   generation, 
		Rows:         populationSample(rows),
		Total:        len(rows),
		StatusCounts: counts,
	})
	w.emit("stats", StatsPayload{
		Generation:     generation,
		GenerationSize: generationSize,
		BestFitness:    best,
		AverageFitness: sum / n,
		StdDev:         stdDev,
		Evals:          generationSize * (generation + 1),  // corrige l'approximation gen 0
	})
	_ = bestPhenotype

	if w.delegate != nil {
		w.delegate.PrintStats(provider, generation, generationSize)
	}

}

func sqrtOf(x float64) float64 { return math.Sqrt(x) }  // wrapper go:math

// PrintOriginalRules outputs the table of grammar rules.
func (w *WebRenderer) PrintOriginalRules() {
	w.emit("rules", w.grammarProvider.GetSymbols())
}

// PrintSuccessfulProductions publishes the successful productions.
func (w *WebRenderer) PrintSuccessfulProductions() {
	
	type successful struct {
		Production []string `json:"production"`
		Fitness    float64  `json:"fitness"`
		Frequency  int      `json:"frequency"`
	}
	
	out := make([]successful, 0)
	
	for _, sp := range w.grammarProvider.GetSuccessfulProductions() {
		syms := make([]string, 0)
	
		for _, rule := range sp.GetProduction() {
			syms = append(syms, rule.GetText())
		}
	
		out = append(out, successful{Production: syms, Fitness: sp.GetFitness(), Frequency: sp.GetFrequency()})
	}
	
	w.emit("successfulProductions", out)
}