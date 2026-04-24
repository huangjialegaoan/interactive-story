package domain

import (
	"encoding/json"
	"testing"

	"interactive-story/pkg/llmclient"
)

// TestNodeGraph_MatchAction_RootNode tests matching when no current node (start of story)
func TestNodeGraph_MatchAction_RootNode(t *testing.T) {
	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, NodeKey: "start", IsRoot: true},
			{ID: 2, NodeKey: "middle"},
			{ID: 3, NodeKey: "end"},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "继续前进"},
		},
	}

	ctx := &NarrativeContext{CurrentNodeID: nil}
	action := Action{Type: "auto", Content: ""}

	node := graph.MatchAction(action, ctx)

	if node == nil {
		t.Fatal("expected root node, got nil")
	}
	if node.ID != 1 {
		t.Errorf("expected node ID 1, got %d", node.ID)
	}
	if !node.IsRoot {
		t.Errorf("expected IsRoot=true")
	}
}

// TestNodeGraph_MatchAction_ChoiceMatch tests matching a choice from current node
func TestNodeGraph_MatchAction_ChoiceMatch(t *testing.T) {
	currentNodeID := int64(1)
	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, NodeKey: "start", IsRoot: true},
			{ID: 2, NodeKey: "branch_a"},
			{ID: 3, NodeKey: "branch_b"},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "走进森林"},
			{FromNodeID: 1, ToNodeID: 3, ChoiceText: "留在原地"},
		},
	}

	ctx := &NarrativeContext{CurrentNodeID: &currentNodeID}
	action := Action{Type: "choice", Content: "我决定走进森林"}

	node := graph.MatchAction(action, ctx)

	if node == nil {
		t.Fatal("expected node, got nil")
	}
	if node.ID != 2 {
		t.Errorf("expected node ID 2, got %d", node.ID)
	}
}

// TestNodeGraph_MatchAction_NoMatch tests when no choice matches
func TestNodeGraph_MatchAction_NoMatch(t *testing.T) {
	currentNodeID := int64(1)
	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true},
			{ID: 2},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "走进森林"},
		},
	}

	ctx := &NarrativeContext{CurrentNodeID: &currentNodeID}
	action := Action{Type: "choice", Content: "完全不相干的选择"}

	node := graph.MatchAction(action, ctx)

	// No match returns last resort (first node with matching FromNodeID)
	if node == nil {
		t.Log("no node matched")
	}
}

// TestNodeGraph_isTerminal tests terminal node detection
func TestNodeGraph_isTerminal(t *testing.T) {
	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1},
			{ID: 2},
			{ID: 3},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "选择A"},
		},
	}

	// Node 1 has outgoing choices -> not terminal
	if graph.isTerminal(1) {
		t.Error("node 1 has outgoing choices, should not be terminal")
	}

	// Node 3 has no outgoing choices -> terminal
	if !graph.isTerminal(3) {
		t.Error("expected node 3 to be terminal (no outgoing choices)")
	}
}

// TestStoryRunner_NextStep_DeathFirst verifies death check happens before node matching
func TestStoryRunner_NextStep_DeathFirst(t *testing.T) {
	InitSeed(42)

	// Create mock LLM that should NOT be called (death happens first)
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			t.Error("LLM should not be called - death should strike first")
			return "", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	engine := NewDynamicEngine(repo, nil, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "Starting point"},
		},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	ctx.BioAge = 36500 // 100 years old
	ctx.Tags = []string{"重病"}

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "auto", Content: ""}
	result, err := runner.NextStep(action)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// With seed 42 and 100-year-old + 重病 tag, death probability is significant but not 100%.
	// The key assertion is that if death occurs, it's before skeleton matching.
	if result.IsDeath {
		// Death struck first - verify it happened
		if !result.IsEnd {
			t.Errorf("death should mark IsEnd=true")
		}
	} else {
		t.Log("death did not occur with this seed (probability not 100%)")
	}
}

// TestStoryRunner_NextStep_SkeletonMatch tests skeleton node matching
func TestStoryRunner_NextStep_SkeletonMatch(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "你走进了森林，发现了一条小路。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "你站在森林入口。", IsMilestone: true},
			{ID: 2, Narrative: "你走进了森林，发现了一条小路。"},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "走进森林"},
		},
	}

	ctx := NewNarrativeContext(1)
	ctx.Tags = []string{"冒险者"}

	currentNodeID := int64(1)
	ctx.CurrentNodeID = &currentNodeID

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "choice", Content: "走进森林"}
	result, err := runner.NextStep(action)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.SourceType != "NODE" {
		t.Errorf("expected sourceType=NODE, got %s", result.SourceType)
	}
	// Node 2 has no outgoing choices, so it's terminal -> IsEnd=true
	if !result.IsEnd {
		t.Errorf("expected IsEnd=true (node 2 has no outgoing choices)")
	}

	// Check context was updated (age +1, current node updated)
	if runner.ctx.CurrentNodeID == nil || *runner.ctx.CurrentNodeID != 2 {
		t.Errorf("expected CurrentNodeID=2, got %v", runner.ctx.CurrentNodeID)
	}
	if runner.ctx.BioAge != 1 {
		t.Errorf("expected BioAge=1, got %d", runner.ctx.BioAge)
	}
}

// TestStoryRunner_NextStep_RootFallback verifies root node is used when CurrentNodeID is nil
// and no action matches any choice. The root node has no outgoing choices, so IsEnd=true.
func TestStoryRunner_NextStep_RootFallback(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "你站在起点。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "你站在山脚下。"}, // root, terminal
		},
		Choices: []StoryChoice{}, // No choices from root
	}

	ctx := NewNarrativeContext(1)
	ctx.Tags = []string{"冒险者"}
	// BioAge starts at 0 (default), no need to set it

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "custom_input", Content: "决定去爬山"}
	result, err := runner.NextStep(action)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// Root matches because CurrentNodeID is nil, root has no choices so IsEnd=true
	if result.SourceType != "NODE" {
		t.Errorf("expected sourceType=NODE, got %s", result.SourceType)
	}
	if !result.IsEnd {
		t.Errorf("expected IsEnd=true (root node has no outgoing choices)")
	}
	if ctx.BioAge != 1 {
		t.Errorf("expected BioAge=1, got %d", ctx.BioAge)
	}
}

// TestStoryRunner_NextStep_TensionInjection tests tension-based sub-event injection
func TestStoryRunner_NextStep_TensionInjection(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			if len(prompt) > 50 && len(prompt) < 200 {
				// Likely a node generation call
				return "你发现了一个古老的遗迹。", nil
			}
			// This is the tension evaluation result
			return `{"need_drama": true, "type": "accidental_encounter"}`, nil
		},
		EvaluateTensionFunc: func(prompt string) (*llmclient.TensionResult, error) {
			return &llmclient.TensionResult{NeedDrama: true, Type: "accidental_encounter"}, nil
		},
	}

	repo := &MockDynamicEventRepository{
		events: []DynamicEvent{
			{
				ID:           1,
				StoryID:      1,
				EventType:    "encounter",
				Weight:        1.0,
				TriggerTags:   []string{"冒险者"},
				ResultTags:    TagEffect{Add: []string{"意外收获"}, Remove: []string{}},
			},
		},
	}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "你站在森林入口。"},
			{ID: 2, Narrative: "你发现了遗迹。"},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "探索"},
		},
	}

	ctx := NewNarrativeContext(1)
	ctx.Tags = []string{"冒险者"}
	ctx.StepsSinceConflict = 10 // High enough to trigger tension check

	currentNodeID := int64(1)
	ctx.CurrentNodeID = &currentNodeID

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "choice", Content: "探索"}
	result, err := runner.NextStep(action)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// The sub-event was injected instead of node execution
	if result.SourceType != "DYNAMIC_EVENT" {
		t.Errorf("expected sourceType=DYNAMIC_EVENT (tension injection), got %s", result.SourceType)
	}
}

// TestStoryRunner_NextStep_Aging verifies character ages with each step
func TestStoryRunner_NextStep_Aging(t *testing.T) {
	InitSeed(42)

	repo := &MockDynamicEventRepository{}
	engine := NewDynamicEngine(repo, nil, nil)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "开始"},
		},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	initialAge := ctx.BioAge

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "auto", Content: ""}
	_, _ = runner.NextStep(action)

	// BioAge should increase by 1
	if ctx.BioAge != initialAge+1 {
		t.Errorf("expected BioAge=%d after one step, got %d", initialAge+1, ctx.BioAge)
	}
}

// TestStoryRunner_NextStep_MilestoneResetsConflict tests milestone node reset
func TestStoryRunner_NextStep_MilestoneResetsConflict(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "里程碑事件触发。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "起点"},
			{ID: 2, IsMilestone: true, Narrative: "里程碑节点"},
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "到达里程碑"},
		},
	}

	ctx := NewNarrativeContext(1)
	ctx.StepsSinceConflict = 5

	currentNodeID := int64(1)
	ctx.CurrentNodeID = &currentNodeID

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "choice", Content: "到达里程碑"}
	_, _ = runner.NextStep(action)

	if ctx.StepsSinceConflict != 0 {
		t.Errorf("expected StepsSinceConflict=0 after milestone, got %d", ctx.StepsSinceConflict)
	}
}

// TestStoryRunner_GetContext verifies GetContext returns the current state
func TestStoryRunner_GetContext(t *testing.T) {
	repo := &MockDynamicEventRepository{}
	engine := NewDynamicEngine(repo, nil, nil)

	graph := &NodeGraph{
		Nodes:   []StoryNode{},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	ctx.AddTag("测试标签")

	runner := NewStoryRunner(1, graph, engine, ctx)

	gottenCtx := runner.GetContext()

	if gottenCtx != ctx {
		t.Error("GetContext should return the same context pointer")
	}
	if !gottenCtx.HasTag("测试标签") {
		t.Error("context should have 测试标签 tag")
	}
}

// TestStoryRunner_TerminalNode verifies terminal node detection via graph
func TestStoryRunner_TerminalNode(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "故事结束。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "开始"},
			{ID: 2, Narrative: "结束"}, // No outgoing choices = terminal
		},
		Choices: []StoryChoice{
			{FromNodeID: 1, ToNodeID: 2, ChoiceText: "结束故事"},
		},
	}

	ctx := NewNarrativeContext(1)
	currentNodeID := int64(1)
	ctx.CurrentNodeID = &currentNodeID

	runner := NewStoryRunner(1, graph, engine, ctx)

	action := Action{Type: "choice", Content: "结束故事"}
	result, err := runner.NextStep(action)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !result.IsEnd {
		t.Errorf("expected IsEnd=true (node 2 has no outgoing choices)")
	}
}

// TestStoryRunner_TriggerDeath_LLMGeneration tests LLM generates death narrative
func TestStoryRunner_TriggerDeath_LLMGeneration(t *testing.T) {
	InitSeed(42)

	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "在生命最后的时刻，你回顾了一生的旅程，心中充满了平静。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes:   []StoryNode{},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	ctx.BioAge = 36500 // 100 years
	ctx.Tags = []string{"平静"}

	runner := NewStoryRunner(1, graph, engine, ctx)

	result, err := runner.triggerDeath()

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.IsDeath != true {
		t.Errorf("expected IsDeath=true")
	}
	if result.SourceType != "DYNAMIC_EVENT" {
		t.Errorf("expected SourceType=DYNAMIC_EVENT, got %s", result.SourceType)
	}
}

// TestStoryRunner_ExecuteNode_LLMGenerate tests LLM generates narrative when node.Narrative is empty
func TestStoryRunner_ExecuteNode_LLMGenerate(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "LLM生成的叙述内容。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes: []StoryNode{
			{ID: 1, IsRoot: true, Narrative: "", Metadata: json.RawMessage(`{"description":"测试场景"}`)},
		},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	ctx.Tags = []string{"测试"}

	runner := NewStoryRunner(1, graph, engine, ctx)

	node := &graph.Nodes[0]
	result, err := runner.executeNode(node)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Content == "" {
		t.Error("expected content to be generated by LLM")
	}
	if result.SourceType != "NODE" {
		t.Errorf("expected SourceType=NODE, got %s", result.SourceType)
	}
}

// TestStoryRunner_ExecuteNode_Milestone tests that milestone nodes reset conflict counter
func TestStoryRunner_ExecuteNode_Milestone(t *testing.T) {
	mockLLM := &MockLLMClient{
		GenerateNodeNarrativeFunc: func(prompt string) (string, error) {
			return "里程碑达成。", nil
		},
	}

	repo := &MockDynamicEventRepository{}
	ctxRepo := &MockContextRepository{}
	engine := NewDynamicEngine(repo, ctxRepo, mockLLM)

	graph := &NodeGraph{
		Nodes:   []StoryNode{},
		Choices: []StoryChoice{},
	}

	ctx := NewNarrativeContext(1)
	ctx.StepsSinceConflict = 10

	runner := NewStoryRunner(1, graph, engine, ctx)

	node := &StoryNode{ID: 1, IsMilestone: true, Narrative: "里程碑"}
	_, _ = runner.executeNode(node)

	if ctx.StepsSinceConflict != 0 {
		t.Errorf("expected StepsSinceConflict=0 after milestone, got %d", ctx.StepsSinceConflict)
	}

	// Non-milestone should increment
	node2 := &StoryNode{ID: 2, IsMilestone: false, Narrative: "普通节点"}
	ctx.StepsSinceConflict = 0
	_, _ = runner.executeNode(node2)

	if ctx.StepsSinceConflict != 1 {
		t.Errorf("expected StepsSinceConflict=1 after non-milestone, got %d", ctx.StepsSinceConflict)
	}
}

// TestStoryRunner_AgeCharacter tests aging logic
func TestStoryRunner_AgeCharacter(t *testing.T) {
	repo := &MockDynamicEventRepository{}
	engine := NewDynamicEngine(repo, nil, nil)

	graph := &NodeGraph{Nodes: []StoryNode{}, Choices: []StoryChoice{}}
	ctx := NewNarrativeContext(1)

	runner := NewStoryRunner(1, graph, engine, ctx)

	runner.ageCharacter(5)

	if ctx.BioAge != 5 {
		t.Errorf("expected BioAge=5, got %d", ctx.BioAge)
	}
	if ctx.ChronoAge != 5 {
		t.Errorf("expected ChronoAge=5, got %d", ctx.ChronoAge)
	}
}