package domain

import (
	"encoding/json"
	"testing"
)

func TestNarrativeContext_AddTag(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddTag("adventure")
	if !nc.HasTag("adventure") {
		t.Errorf("expected tag 'adventure' to be present")
	}
}

func TestNarrativeContext_AddTag_Duplicate(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddTag("adventure")
	nc.AddTag("adventure") // add duplicate

	if len(nc.Tags) != 1 {
		t.Errorf("expected 1 tag, got %d", len(nc.Tags))
	}
}

func TestNarrativeContext_RemoveTag(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddTag("adventure")
	nc.AddTag("mystery")
	nc.RemoveTag("adventure")

	if nc.HasTag("adventure") {
		t.Errorf("expected tag 'adventure' to be removed")
	}
	if !nc.HasTag("mystery") {
		t.Errorf("expected tag 'mystery' to still be present")
	}
}

func TestNarrativeContext_RemoveTag_NotPresent(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddTag("adventure")
	nc.RemoveTag("nonexistent") // should not panic

	if len(nc.Tags) != 1 {
		t.Errorf("expected 1 tag, got %d", len(nc.Tags))
	}
}

func TestNarrativeContext_HasTag(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddTag("adventure")

	if !nc.HasTag("adventure") {
		t.Errorf("expected HasTag to return true for 'adventure'")
	}
	if nc.HasTag("nonexistent") {
		t.Errorf("expected HasTag to return false for 'nonexistent'")
	}
}

func TestNarrativeContext_ApplyAIUpdate(t *testing.T) {
	nc := NewNarrativeContext(1)
	nc.BioAge = 100
	nc.TensionScore = 50.0

	update := &AIStateUpdate{
		AddTags:      []string{"exciting", "dangerous"},
		RemoveTags:   []string{"boring"},
		AgeImpact:    5,
		TensionDelta: -10.0,
	}

	nc.ApplyAIUpdate(update)

	if !nc.HasTag("exciting") || !nc.HasTag("dangerous") {
		t.Errorf("expected tags 'exciting' and 'dangerous' to be added")
	}
	if nc.BioAge != 105 {
		t.Errorf("expected BioAge 105, got %d", nc.BioAge)
	}
	if nc.TensionScore != 40.0 {
		t.Errorf("expected TensionScore 40.0, got %f", nc.TensionScore)
	}
}

func TestNarrativeContext_ApplyAIUpdate_TensionFloor(t *testing.T) {
	nc := NewNarrativeContext(1)
	nc.TensionScore = 5.0

	update := &AIStateUpdate{
		TensionDelta: -20.0, // would go negative
	}

	nc.ApplyAIUpdate(update)

	if nc.TensionScore != 0 {
		t.Errorf("expected TensionScore to floor at 0, got %f", nc.TensionScore)
	}
}

func TestNarrativeContext_StepsSinceConflict(t *testing.T) {
	nc := NewNarrativeContext(1)

	nc.AddStepsSinceConflict(3)
	if nc.StepsSinceConflict != 3 {
		t.Errorf("expected StepsSinceConflict 3, got %d", nc.StepsSinceConflict)
	}

	nc.ResetStepsSinceConflict()
	if nc.StepsSinceConflict != 0 {
		t.Errorf("expected StepsSinceConflict 0 after reset, got %d", nc.StepsSinceConflict)
	}
}

func TestNarrativeContext_JSONSerialization(t *testing.T) {
	nc := NewNarrativeContext(1)
	nc.BioAge = 200
	nc.ChronoAge = 180
	nc.AddTag("hero")
	nc.AddTag("brave")

	data, err := json.Marshal(nc)
	if err != nil {
		t.Fatalf("failed to marshal NarrativeContext: %v", err)
	}

	var decoded NarrativeContext
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal NarrativeContext: %v", err)
	}

	if decoded.SessionID != 1 {
		t.Errorf("expected SessionID 1, got %d", decoded.SessionID)
	}
	if decoded.BioAge != 200 {
		t.Errorf("expected BioAge 200, got %d", decoded.BioAge)
	}
	if len(decoded.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(decoded.Tags))
	}
	if !decoded.HasTag("hero") || !decoded.HasTag("brave") {
		t.Errorf("expected tags 'hero' and 'brave'")
	}
}

func TestNarrativeContext_EmptyTags(t *testing.T) {
	nc := NewNarrativeContext(1)

	if nc.Tags == nil {
		t.Errorf("expected Tags to be initialized to empty slice, not nil")
	}
	if len(nc.Tags) != 0 {
		t.Errorf("expected 0 tags, got %d", len(nc.Tags))
	}
}

func TestAction_JSONSerialization(t *testing.T) {
	action := Action{
		Type:    "choice",
		Content: "Enter the dark cave",
		Params: map[string]interface{}{
			"nextNode": float64(42), // JSON numbers are float64
			"requires": "courage",
		},
	}

	data, err := json.Marshal(action)
	if err != nil {
		t.Fatalf("failed to marshal Action: %v", err)
	}

	var decoded Action
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal Action: %v", err)
	}

	if decoded.Type != "choice" {
		t.Errorf("expected Type 'choice', got '%s'", decoded.Type)
	}
	if decoded.Content != "Enter the dark cave" {
		t.Errorf("expected Content 'Enter the dark cave', got '%s'", decoded.Content)
	}
}

func TestAIStateUpdate_JSONSerialization(t *testing.T) {
	update := AIStateUpdate{
		AddTags:      []string{"exciting"},
		RemoveTags:   []string{"boring"},
		AgeImpact:    10,
		TensionDelta: 5.5,
		TriggerEvent: "dragon_appears",
	}

	data, err := json.Marshal(update)
	if err != nil {
		t.Fatalf("failed to marshal AIStateUpdate: %v", err)
	}

	var decoded AIStateUpdate
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal AIStateUpdate: %v", err)
	}

	if len(decoded.AddTags) != 1 || decoded.AddTags[0] != "exciting" {
		t.Errorf("expected AddTags ['exciting'], got %v", decoded.AddTags)
	}
	if decoded.AgeImpact != 10 {
		t.Errorf("expected AgeImpact 10, got %d", decoded.AgeImpact)
	}
	if decoded.TensionDelta != 5.5 {
		t.Errorf("expected TensionDelta 5.5, got %f", decoded.TensionDelta)
	}
	if decoded.TriggerEvent != "dragon_appears" {
		t.Errorf("expected TriggerEvent 'dragon_appears', got '%s'", decoded.TriggerEvent)
	}
}

func TestNarrativeResult_JSONSerialization(t *testing.T) {
	nc := NewNarrativeContext(1)
	nc.AddTag("test_tag")

	result := NarrativeResult{
		Content:    "You enter a mysterious forest...",
		SourceType: "NODE",
		StateSnapshot: &NarrativeContext{
			SessionID: 1,
			Tags:      []string{"test_tag"},
		},
		IsDeath: false,
		IsEnd:   false,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal NarrativeResult: %v", err)
	}

	var decoded NarrativeResult
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal NarrativeResult: %v", err)
	}

	if decoded.Content != "You enter a mysterious forest..." {
		t.Errorf("unexpected Content: %s", decoded.Content)
	}
	if decoded.SourceType != "NODE" {
		t.Errorf("expected SourceType 'NODE', got '%s'", decoded.SourceType)
	}
	if decoded.StateSnapshot == nil {
		t.Fatal("expected StateSnapshot to be non-nil")
	}
	if !decoded.StateSnapshot.HasTag("test_tag") {
		t.Errorf("expected StateSnapshot to have tag 'test_tag'")
	}
}

func TestNarrativeResult_NoStateSnapshot(t *testing.T) {
	result := NarrativeResult{
		Content:    "Brief narration",
		SourceType: "DYNAMIC_EVENT",
		IsDeath:    false,
		IsEnd:      false,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal NarrativeResult: %v", err)
	}

	var decoded NarrativeResult
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal NarrativeResult: %v", err)
	}

	if decoded.StateSnapshot != nil {
		t.Errorf("expected StateSnapshot to be nil")
	}
}
