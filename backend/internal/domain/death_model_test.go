package domain

import (
	"math"
	"testing"
)

func TestDeathProbability_YoungAge_LowProbability(t *testing.T) {
	dm := NewDeathModel()

	// 20 years old = 7300 days - should be near zero
	p := dm.DeathProbability(7300, nil)
	if p > 0.01 {
		t.Errorf("Expected very low death probability at age 20, got %f", p)
	}
}

func TestDeathProbability_OldAge_HighProbability(t *testing.T) {
	dm := NewDeathModel()

	// 80 years old = 29200 days - should be significantly higher
	p80 := dm.DeathProbability(29200, nil)
	// 40 years old = 14600 days
	p40 := dm.DeathProbability(14600, nil)

	if p80 <= p40 {
		t.Errorf("Death probability should increase with age: p(80)=%f, p(40)=%f", p80, p40)
	}
}

func TestDeathProbability_TagMultipliers_ApplyCorrectly(t *testing.T) {
	dm := NewDeathModel()

	// 50 years old, no tags
	pBase := dm.DeathProbability(18250, nil)

	// With gambling addiction multiplier (+15%)
	multipliers := map[string]float64{"Gambling_Addiction": 1.15}
	pGambling := dm.DeathProbability(18250, multipliers)

	if pGambling <= pBase {
		t.Errorf("Gambling multiplier should increase death probability")
	}
}

func TestDeathProbability_CapAtOne(t *testing.T) {
	dm := NewDeathModel()

	// Extreme age + extreme multipliers should still cap at 1.0
	multipliers := map[string]float64{
		"Gambling_Addiction": 100.0,
		"Chronic_Illness":    100.0,
		"心脏病":              100.0,
	}
	p := dm.DeathProbability(36500, multipliers) // 100 years

	if p > 1.0 {
		t.Errorf("Death probability should cap at 1.0, got %f", p)
	}
}

func TestDeathModel_GetTagMultipliers(t *testing.T) {
	dm := NewDeathModel()

	tags := []string{"Gambling_Addiction", "Healthy", "UnknownTag"}
	mults := dm.GetTagMultipliers(tags)

	if mults["Gambling_Addiction"] != 1.15 {
		t.Errorf("Expected Gambling_Addiction multiplier 1.15, got %f", mults["Gambling_Addiction"])
	}
	if mults["Healthy"] != 0.90 {
		t.Errorf("Expected Healthy multiplier 0.90, got %f", mults["Healthy"])
	}
	if _, ok := mults["UnknownTag"]; ok {
		t.Errorf("Unknown tag should not have multiplier")
	}
}

func TestDeathModel_Evaluate(t *testing.T) {
	dm := NewDeathModel()

	// Very young age - should almost never die (probability ~0)
	if dm.Evaluate(3650, []string{}) { // 10 years old
		t.Errorf("10-year-old should not die")
	}
}

func TestDeathProbability_GompertzFormula(t *testing.T) {
	dm := NewDeathModel()

	// Verify Gompertz formula: P = baseRate * e^(k * years)
	// At 0 years: P = 0.00001 * e^(0) = 0.00001
	p0 := dm.DeathProbability(0, nil)
	expected0 := 0.00001
	if math.Abs(p0-expected0) > 0.000001 {
		t.Errorf("At age 0, expected %f, got %f", expected0, p0)
	}

	// At 50 years: P = 0.00001 * e^(0.085 * 50) = 0.00001 * e^4.25
	p50 := dm.DeathProbability(18250, nil)
	expected50At50 := 0.00001 * math.Exp(0.085*50)
	if math.Abs(p50-expected50At50) > 0.000001 {
		t.Errorf("At age 50, expected %f, got %f", expected50At50, p50)
	}
}
