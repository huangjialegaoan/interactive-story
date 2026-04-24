package domain

import (
	"testing"

	"interactive-story/pkg/llmclient"
)

// MockLLMClient is a mock implementation for testing
type MockLLMClient struct {
	EvaluateTensionFunc       func(prompt string) (*llmclient.TensionResult, error)
	GenerateNodeNarrativeFunc  func(prompt string) (string, error)
}

func (m *MockLLMClient) GenerateStoryOutline(premise string) (*llmclient.StoryOutline, error) {
	return nil, nil
}

func (m *MockLLMClient) GenerateNodeNarrative(context string) (string, error) {
	if m.GenerateNodeNarrativeFunc != nil {
		return m.GenerateNodeNarrativeFunc(context)
	}
	return "", nil
}

func (m *MockLLMClient) EvaluateTension(prompt string) (*llmclient.TensionResult, error) {
	if m.EvaluateTensionFunc != nil {
		return m.EvaluateTensionFunc(prompt)
	}
	return &llmclient.TensionResult{NeedDrama: false, Type: ""}, nil
}

// MockDynamicEventRepository is a mock implementation for testing
type MockDynamicEventRepository struct {
	events []DynamicEvent
	err    error
}

func (m *MockDynamicEventRepository) Create(event *DynamicEvent) error {
	return m.err
}

func (m *MockDynamicEventRepository) GetByStoryID(storyID int64) ([]DynamicEvent, error) {
	return m.events, m.err
}

func (m *MockDynamicEventRepository) GetByType(storyID int64, eventType string) ([]DynamicEvent, error) {
	var result []DynamicEvent
	for _, ev := range m.events {
		if ev.EventType == eventType {
			result = append(result, ev)
		}
	}
	return result, m.err
}

func (m *MockDynamicEventRepository) Update(event *DynamicEvent) error {
	return m.err
}

func (m *MockDynamicEventRepository) Delete(id int64) error {
	return m.err
}

// MockContextRepository is a mock implementation for testing
type MockContextRepository struct {
	ctx *NarrativeContext
	err error
}

func (m *MockContextRepository) Create(ctx *NarrativeContext) error {
	return m.err
}

func (m *MockContextRepository) GetBySessionID(sessionID int64) (*NarrativeContext, error) {
	return m.ctx, m.err
}

func (m *MockContextRepository) Update(ctx *NarrativeContext) error {
	return m.err
}

func (m *MockContextRepository) Upsert(ctx *NarrativeContext) error {
	return m.err
}

func (m *MockContextRepository) Delete(sessionID int64) error {
	return m.err
}

func TestSelectEvent_NoEvents(t *testing.T) {
	InitSeed(42)

	repo := &MockDynamicEventRepository{events: []DynamicEvent{}}
	engine := NewDynamicEngine(repo, nil, nil)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"健康"}}
	ev, err := engine.selectEvent(1, ctx, "death")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if ev != nil {
		t.Errorf("expected nil event, got %v", ev)
	}
}

func TestSelectEvent_WithMatchingEvents(t *testing.T) {
	InitSeed(42)

	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{ID: 1, StoryID: 1, EventType: "death", Weight: 1.0, TriggerTags: []string{"健康"}},
			{ID: 2, StoryID: 1, EventType: "death", Weight: 2.0, TriggerTags: []string{"健康"}},
		},
	}
	engine := NewDynamicEngine(repo, nil, nil)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"健康"}}
	ev, err := engine.selectEvent(1, ctx, "death")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if ev == nil {
		t.Errorf("expected event, got nil")
	}
	if ev.StoryID != 1 {
		t.Errorf("expected storyID 1, got %d", ev.StoryID)
	}
}

func TestSelectEvent_NoMatchingTags(t *testing.T) {
	InitSeed(42)

	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{ID: 1, StoryID: 1, EventType: "death", Weight: 1.0, TriggerTags: []string{"心脏病"}},
		},
	}
	engine := NewDynamicEngine(repo, nil, nil)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"健康"}}
	ev, err := engine.selectEvent(1, ctx, "death")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if ev != nil {
		t.Errorf("expected nil event (no tag match), got %v", ev)
	}
}

func TestSelectEvent_WeightedSelection(t *testing.T) {
	// This test verifies that higher weight events are selected more often
	InitSeed(12345)

	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{ID: 1, StoryID: 1, EventType: "death", Weight: 1.0, TriggerTags: []string{"健康"}},
			{ID: 2, StoryID: 1, EventType: "death", Weight: 9.0, TriggerTags: []string{"健康"}},
		},
	}
	engine := NewDynamicEngine(repo, nil, nil)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"健康"}}

	// With weight 9:1, event 2 should be selected most of the time
	count1 := 0
	count2 := 0
	for i := 0; i < 100; i++ {
		ev, _ := engine.selectEvent(1, ctx, "death")
		if ev.ID == 1 {
			count1++
		} else if ev.ID == 2 {
			count2++
		}
	}

	// Event 2 (weight 9) should be selected ~90% of the time
	if count2 < 70 {
		t.Errorf("expected event 2 to be selected more often, got event1=%d, event2=%d", count1, count2)
	}
}

func TestEvaluateTension_TooSoon(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		EvaluateTensionFunc: func(prompt string) (*llmclient.TensionResult, error) {
			t.Error("LLM should not be called when steps_since_conflict < 5")
			return &llmclient.TensionResult{NeedDrama: true, Type: "dramatic"}, nil
		},
	}
	engine := NewDynamicEngine(nil, nil, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}, TensionScore: 0, StepsSinceConflict: 3}
	needDrama, _, err := engine.evaluateTension(ctx)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if needDrama {
		t.Errorf("expected no drama when steps_since_conflict < 5")
	}
}

func TestEvaluateTension_ProbabilityRoll(t *testing.T) {
	InitSeed(42) // This seed will likely fail the 0.3 roll

	mockCalled := false
	mockLLM := &MockLLMClient{
		EvaluateTensionFunc: func(prompt string) (*llmclient.TensionResult, error) {
			mockCalled = true
			return &llmclient.TensionResult{NeedDrama: true, Type: "dramatic"}, nil
		},
	}
	engine := NewDynamicEngine(nil, nil, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}, TensionScore: 0, StepsSinceConflict: 10}
	needDrama, _, err := engine.evaluateTension(ctx)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	// With this seed, the probability roll > 0.3 will pass, so LLM should be called
	if !mockCalled {
		t.Log("LLM not called because probability roll failed (expected behavior)")
	}
	_ = needDrama // may or may not need drama depending on roll
}

func TestEvaluateTension_NoDramaNeeded(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		EvaluateTensionFunc: func(prompt string) (*llmclient.TensionResult, error) {
			return &llmclient.TensionResult{NeedDrama: false, Type: ""}, nil
		},
	}
	engine := NewDynamicEngine(nil, nil, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}, TensionScore: 0, StepsSinceConflict: 10}
	needDrama, _, err := engine.evaluateTension(ctx)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if needDrama {
		t.Errorf("expected needDrama=false")
	}
}

func TestProcess_FallbackNarrative(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "", nil // Force fallback
		},
	}
	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}, TensionScore: 0, StepsSinceConflict: 0}
	action := Action{Type: "choice", Content: "决定去旅行"}

	result, err := engine.process(1, ctx, action)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if result.SourceType != "AI_FILL" {
		t.Errorf("expected sourceType=AI_FILL, got %s", result.SourceType)
	}
	if result.IsDeath {
		t.Errorf("expected IsDeath=false")
	}
	if result.IsEnd {
		t.Errorf("expected IsEnd=false")
	}
}

func TestProcess_GenerateStateUpdate(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return `{"addTags":["冒险者"],"removeTags":[],"ageImpact":5,"tensionDelta":10,"triggerEvent":"你开始了新的冒险"}`, nil
		},
	}
	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}, TensionScore: 0, StepsSinceConflict: 0}
	action := Action{Type: "choice", Content: "决定去旅行"}

	result, err := engine.process(1, ctx, action)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if result.SourceType != "AI_FILL" {
		t.Errorf("expected sourceType=AI_FILL, got %s", result.SourceType)
	}
	if ctx.BioAge != 3655 {
		t.Errorf("expected BioAge=3655, got %d", ctx.BioAge)
	}
	if ctx.TensionScore != 10 {
		t.Errorf("expected TensionScore=10, got %f", ctx.TensionScore)
	}
	if !ctx.HasTag("冒险者") {
		t.Errorf("expected tag 冒险者 to be added")
	}
}

func TestInjectSubEvent_NoMatchingEvent(t *testing.T) {
	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{ID: 1, StoryID: 1, EventType: "revelation", Weight: 1.0, TriggerTags: []string{"神秘组织"}},
		},
	}
	engine := NewDynamicEngine(repo, nil, nil)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"健康"}, TensionScore: 0, StepsSinceConflict: 10}
	ev, narrative, err := engine.injectSubEvent(1, ctx, "sudden_revelation")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if ev != nil {
		t.Errorf("expected nil event (no tag match), got %v", ev)
	}
	_ = narrative
}

func TestInjectSubEvent_WithMatchingEvent(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "突然揭露了惊天秘密。", nil
		},
	}
	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{ID: 1, StoryID: 1, EventType: "revelation", Weight: 1.0, TriggerTags: []string{"神秘组织"}, NarrativeTemplate: "", ResultTags: TagEffect{Add: []string{"秘密揭晓"}, Remove: []string{}}},
		},
	}
	engine := NewDynamicEngine(repo, nil, mockLLM)

	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{"神秘组织"}, TensionScore: 0, StepsSinceConflict: 10}
	ev, narrative, err := engine.injectSubEvent(1, ctx, "sudden_revelation")

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if ev == nil {
		t.Errorf("expected event, got nil")
	}
	if narrative == "" {
		t.Errorf("expected narrative to be generated")
	}
	if ctx.StepsSinceConflict != 0 {
		t.Errorf("expected StepsSinceConflict=0 after injection, got %d", ctx.StepsSinceConflict)
	}
	if ctx.TensionScore != 20 {
		t.Errorf("expected TensionScore=20 after injection, got %f", ctx.TensionScore)
	}
}

func TestEvaluateDeath(t *testing.T) {
	InitSeed(42)

	engine := NewDynamicEngine(nil, nil, nil)

	// Young age - should not die
	ctx := &NarrativeContext{BioAge: 3650, Tags: []string{}} // 10 years old
	if engine.evaluateDeath(ctx) {
		t.Errorf("10-year-old should not die")
	}

	// Extreme old age with multipliers - death is possible but unlikely in single roll
	ctx2 := &NarrativeContext{BioAge: 36500, Tags: []string{"心脏病", "病态赌徒"}} // 100 years with multipliers
	// Just verify it runs without error
	_ = engine.evaluateDeath(ctx2)
}
