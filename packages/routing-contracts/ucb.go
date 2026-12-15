package routingcontracts

import (
	"math"
	"sync"
)

// UCBPolicy is a UCB1 model-selection policy: it balances exploration
// (trying untried or rarely tried models) with exploitation (preferring
// models with the highest observed mean reward).
//
// Ported from dylmarriner/scos-routing src/policy.rs (labelled LinUCB
// there; the algorithm is plain UCB1) ahead of archiving the Rust SCOS
// repos. State is in-memory only, as in the Rust original: counts and
// mean rewards do not survive a restart. Candidates are keyed by a
// stable model ID string rather than a display name.
//
// Score for a tried model:
//
//	meanReward + explorationFactor * sqrt(2 * ln(totalSelections) / count)
//
// An untried model scores +Inf, so it is always explored before any
// tried model. Ties (including among untried models) resolve to the
// earliest candidate in the slice; the Rust original left tie order
// arbitrary.
type UCBPolicy struct {
	mu                sync.Mutex
	explorationFactor float64
	counts            map[string]int
	meanRewards       map[string]float64
}

// NewUCBPolicy returns a policy with the given exploration factor.
// Higher values favour exploration; 1.0 matches the Rust tests.
func NewUCBPolicy(explorationFactor float64) *UCBPolicy {
	return &UCBPolicy{
		explorationFactor: explorationFactor,
		counts:            make(map[string]int),
		meanRewards:       make(map[string]float64),
	}
}

// Select returns the candidate model ID with the highest UCB score.
// The second result is false when candidates is empty.
func (p *UCBPolicy) Select(candidates []string) (string, bool) {
	if len(candidates) == 0 {
		return "", false
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	total := 0
	for _, count := range p.counts {
		total += count
	}

	best := candidates[0]
	bestScore := p.scoreLocked(best, total)
	for _, candidate := range candidates[1:] {
		if score := p.scoreLocked(candidate, total); score > bestScore {
			best, bestScore = candidate, score
		}
	}
	return best, true
}

// Score returns the current UCB score for one model ID. Untried models
// score +Inf.
func (p *UCBPolicy) Score(modelID string) float64 {
	p.mu.Lock()
	defer p.mu.Unlock()

	total := 0
	for _, count := range p.counts {
		total += count
	}
	return p.scoreLocked(modelID, total)
}

func (p *UCBPolicy) scoreLocked(modelID string, totalSelections int) float64 {
	count := p.counts[modelID]
	if count == 0 {
		return math.Inf(1) // Never tried: prioritise exploration.
	}
	explorationBonus := p.explorationFactor *
		math.Sqrt(2*math.Log(float64(totalSelections))/float64(count))
	return p.meanRewards[modelID] + explorationBonus
}

// Update records an observed reward for a model, maintaining its
// running mean reward.
func (p *UCBPolicy) Update(modelID string, reward float64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.counts[modelID]++
	count := float64(p.counts[modelID])
	p.meanRewards[modelID] = (p.meanRewards[modelID]*(count-1) + reward) / count
}
