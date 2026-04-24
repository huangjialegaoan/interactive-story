package domain

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"interactive-story/pkg/llmclient"
)

// DynamicEngine handles dynamic event injection and AI-driven narrative updates.
type DynamicEngine struct {
	eventRepo   DynamicEventRepository
	contextRepo ContextRepository
	llm         llmclient.LLMClient
	deathModel  *DeathModel
}

// NewDynamicEngine creates a new DynamicEngine instance.
func NewDynamicEngine(
	eventRepo DynamicEventRepository,
	contextRepo ContextRepository,
	llm llmclient.LLMClient,
) *DynamicEngine {
	return &DynamicEngine{
		eventRepo:   eventRepo,
		contextRepo: contextRepo,
		llm:         llm,
		deathModel:  NewDeathModel(),
	}
}

// evaluateDeath rolls against Gompertz probability to determine if character dies.
func (e *DynamicEngine) evaluateDeath(ctx *NarrativeContext) bool {
	return e.deathModel.Evaluate(ctx.BioAge, ctx.Tags)
}

// selectEvent selects a single event from matching events using weighted random.
// eventType is like "death", "financial", "health".
// Returns nil if no matching events.
func (e *DynamicEngine) selectEvent(storyID int64, ctx *NarrativeContext, eventType string) (*DynamicEvent, error) {
	events, err := e.eventRepo.GetByType(storyID, eventType)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, nil
	}

	// Filter events whose trigger_tags overlap with ctx.Tags
	var candidates []DynamicEvent
	for _, ev := range events {
		if len(ev.TriggerTags) == 0 {
			candidates = append(candidates, ev)
			continue
		}
		for _, tag := range ev.TriggerTags {
			if ctx.HasTag(tag) {
				candidates = append(candidates, ev)
				break
			}
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	// Compute weighted probability
	totalWeight := 0.0
	for _, ev := range candidates {
		mult := 1.0
		for _, tag := range ev.TriggerTags {
			if m, ok := DeathTagMultipliers[tag]; ok {
				mult *= m
			}
		}
		totalWeight += ev.Weight * mult
	}

	// Weighted random selection
	r := rand.Float64() * totalWeight
	cumulative := 0.0
	for _, ev := range candidates {
		mult := 1.0
		for _, tag := range ev.TriggerTags {
			if m, ok := DeathTagMultipliers[tag]; ok {
				mult *= m
			}
		}
		cumulative += ev.Weight * mult
		if r <= cumulative {
			return &ev, nil
		}
	}
	return &candidates[len(candidates)-1], nil
}

// evaluateTension checks if story is too flat and needs dramatic injection.
// Returns (needDrama, eventType, error)
func (e *DynamicEngine) evaluateTension(ctx *NarrativeContext) (bool, string, error) {
	// Three-tier check:
	// Tier 1: steps_since_conflict threshold
	if ctx.StepsSinceConflict < 5 {
		return false, "", nil
	}

	// Tier 2: probability roll
	if rand.Float64() > 0.3 {
		return false, "", nil
	}

	// Tier 3: lightweight AI evaluation
	prompt := fmt.Sprintf(`故事上下文：角色年龄=%d岁，标签=%v，张力得分=%.1f，距离上次冲突=%d步。
	故事目前是否过于平淡需要注入戏剧性事件？只返回JSON格式：{"need_drama": true/false, "type": "事件类型"}。
	事件类型可选：sudden_revelation（突然揭示）, accidental_encounter（意外遭遇）, internal_conflict（内心挣扎）, external_threat（外部威胁）。
	只回答JSON，不要其他内容。`,
		ctx.BioAge/365, ctx.Tags, ctx.TensionScore, ctx.StepsSinceConflict)

	result, err := e.llm.EvaluateTension(prompt)
	if err != nil {
		return false, "", err
	}
	return result.NeedDrama, result.Type, nil
}

// injectSubEvent picks a dramatic event and applies it to context.
func (e *DynamicEngine) injectSubEvent(storyID int64, ctx *NarrativeContext, tensionType string) (*DynamicEvent, string, error) {
	// Determine event type based on tensionType
	eventType := "dramatic"
	switch tensionType {
	case "sudden_revelation":
		eventType = "revelation"
	case "accidental_encounter":
		eventType = "encounter"
	case "internal_conflict":
		eventType = "internal"
	case "external_threat":
		eventType = "threat"
	default:
		eventType = "dramatic"
	}

	ev, err := e.selectEvent(storyID, ctx, eventType)
	if err != nil {
		return nil, "", err
	}
	if ev == nil {
		return nil, "", nil
	}

	// Generate narrative if no template
	narrative := ev.NarrativeTemplate
	if narrative == "" && e.llm != nil {
		prompt := fmt.Sprintf(`Given the story context: age=%d, tags=%v, event=%s, write a short dramatic scene (2-3 sentences) in Chinese.`,
			ctx.BioAge/365, ctx.Tags, ev.EventType)
		narrative, err = e.llm.GenerateNodeNarrative(prompt)
		if err != nil {
			narrative = fmt.Sprintf("突然，%s发生了。", ev.EventType)
		}
	}

	// Apply tag effects
	for _, tag := range ev.ResultTags.Remove {
		ctx.RemoveTag(tag)
	}
	for _, tag := range ev.ResultTags.Add {
		ctx.AddTag(tag)
	}

	ctx.StepsSinceConflict = 0 // reset
	ctx.TensionScore += 20

	return ev, narrative, nil
}

// Process handles a free-flow step (no skeleton match).
// Returns narrative result with state updates.
func (e *DynamicEngine) process(storyID int64, ctx *NarrativeContext, action Action) (*NarrativeResult, error) {
	// Generate narrative via AI with state update
	stateUpdate, err := e.generateStateUpdate(ctx, action)
	if err != nil {
		// Fallback to simple narrative
		narrative := fmt.Sprintf("你%s。", action.Content)
		return &NarrativeResult{
			Content:    narrative,
			SourceType: "AI_FILL",
			IsDeath:    false,
			IsEnd:      false,
		}, nil
	}

	// Apply state update
	ctx.ApplyAIUpdate(stateUpdate)

	// Build narrative from AI or action
	narrative := ""
	if stateUpdate.TriggerEvent != "" {
		narrative = stateUpdate.TriggerEvent
	} else {
		narrative = fmt.Sprintf("你%s。", action.Content)
	}

	return &NarrativeResult{
		Content:       narrative,
		SourceType:    "AI_FILL",
		StateSnapshot: ctx,
		IsDeath:       false,
		IsEnd:         false,
	}, nil
}

// generateStateUpdate calls AI to get state changes.
func (e *DynamicEngine) generateStateUpdate(ctx *NarrativeContext, action Action) (*AIStateUpdate, error) {
	prompt := fmt.Sprintf(`故事上下文：
- 角色年龄：%d岁（生理年龄）
- 当前标签：%v
- 张力得分：%.1f
- 距离上次冲突：%d步
- 当前行动：%s

根据上述上下文，生成状态更新。返回JSON格式：
{
  "addTags": ["新标签1"],
  "removeTags": ["要移除的标签"],
  "ageImpact": 5,
  "tensionDelta": 10.0,
  "triggerEvent": "事件描述（可选）"
}

规则：
- ageImpact表示天数（1年=365天），每次行动通常增加1-30天
- tensionDelta范围-20到+30
- 如果行动有重大发现或冲突，triggerEvent填写事件描述
- 只返回JSON，不要其他内容。`,
		ctx.BioAge/365, ctx.Tags, ctx.TensionScore, ctx.StepsSinceConflict, action.Content)

	resp, err := e.llm.GenerateNodeNarrative(prompt)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	var update AIStateUpdate
	// Try to extract JSON from response (handle potential markdown)
	text := resp
	if idx := strings.Index(text, "{"); idx >= 0 {
		text = text[idx:]
	}
	if idx := strings.LastIndex(text, "}"); idx >= 0 {
		text = text[:idx+1]
	}

	if err := json.Unmarshal([]byte(text), &update); err != nil {
		// Fallback: return minimal update
		return &AIStateUpdate{
			AgeImpact:    1,
			TensionDelta: 5.0,
		}, nil
	}
	return &update, nil
}

// InitSeed initializes the random seed for deterministic testing.
func InitSeed(seed int64) {
	rand.Seed(seed)
}
