package domain

import (
	"testing"
)

func TestApplyMutexAndTier_MutexRemovesConflictingTag(t *testing.T) {
	// Test: mutex removes conflicting tag
	tags := []string{"正直", "健康"}
	newTags := []string{"邪恶"}

	result := ApplyMutexAndTier(tags, newTags)

	// "正直" should be removed because it's mutex with "邪恶"
	found := false
	for _, tag := range result {
		if tag == "正直" {
			found = true
			break
		}
	}
	if found {
		t.Errorf("ApplyMutexAndTier: expected '正直' to be removed, got %v", result)
	}

	// "邪恶" should be added
	found = false
	for _, tag := range result {
		if tag == "邪恶" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ApplyMutexAndTier: expected '邪恶' to be added, got %v", result)
	}
}

func TestApplyMutexAndTier_StackingUpgradesTagTier(t *testing.T) {
	// Test: stacking upgrades tag tier
	// If we have two "赌徒" tags, they should upgrade to "病态赌徒" (tier 2)
	tags := []string{"赌徒", "赌徒"}
	newTags := []string{}

	result := ApplyMutexAndTier(tags, newTags)

	// Should contain "病态赌徒" after upgrade
	found := false
	for _, tag := range result {
		if tag == "病态赌徒" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ApplyMutexAndTier: expected '病态赌徒' after stacking upgrade, got %v", result)
	}
}

func TestApplyMutexAndTier_HealthyAndSickMutex(t *testing.T) {
	// Test: "健康" and "病态" are mutex
	tags := []string{"健康"}
	newTags := []string{"病态"}

	result := ApplyMutexAndTier(tags, newTags)

	// "健康" should be removed
	found := false
	for _, tag := range result {
		if tag == "健康" {
			found = true
			break
		}
	}
	if found {
		t.Errorf("ApplyMutexAndTier: expected '健康' to be removed, got %v", result)
	}

	// "病态" should be added
	found = false
	for _, tag := range result {
		if tag == "病态" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ApplyMutexAndTier: expected '病态' to be added, got %v", result)
	}
}
