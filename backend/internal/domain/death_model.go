package domain

import (
	"math"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// DeathModel calculates death probability based on Gompertz law.
// P(death) = baseRate * e^(k * bioAgeYears)
// Constants calibrated to feel realistic:
//   baseRate = 0.00001 (near-zero youth baseline)
//   k = 0.085 (exponential growth rate)
type DeathModel struct {
	baseRate float64
	k        float64
}

// NewDeathModel creates a new DeathModel with default Gompertz constants.
func NewDeathModel() *DeathModel {
	return &DeathModel{
		baseRate: 0.00001,
		k:        0.085,
	}
}

// DeathProbability returns probability of death given biological age in days.
// Applies tag multipliers from DeathTagMultipliers map.
func (d *DeathModel) DeathProbability(bioAgeDays int, tagMultipliers map[string]float64) float64 {
	years := float64(bioAgeDays) / 365.0
	p := d.baseRate * math.Exp(d.k*years)

	// Apply tag multipliers
	for _, mult := range tagMultipliers {
		p *= mult
	}
	if p > 1.0 {
		p = 1.0
	}
	return p
}

// GetTagMultipliers returns multipliers for all tags present in the context.
// This uses the DeathTagMultipliers map from event.go.
func (d *DeathModel) GetTagMultipliers(tags []string) map[string]float64 {
	multipliers := make(map[string]float64)
	for _, tag := range tags {
		if mult, ok := DeathTagMultipliers[tag]; ok {
			multipliers[tag] = mult
		}
	}
	return multipliers
}

// Evaluate checks if character dies based on current context.
// Rolls random float [0,1) and compares against death probability.
func (d *DeathModel) Evaluate(bioAgeDays int, tags []string) bool {
	multipliers := d.GetTagMultipliers(tags)
	p := d.DeathProbability(bioAgeDays, multipliers)
	return randomFloat(0, 1) < p
}

// randomFloat generates a random float in [min, max).
func randomFloat(min, max float64) float64 {
	return min + (max-min)*rand.Float64()
}
