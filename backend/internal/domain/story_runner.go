package domain

import (
	"encoding/json"
	"fmt"
	"strings"
)

// NodeGraph represents the skeleton of a story: all nodes and the adjacency list
// built from story_choices. MatchAction finds the next node given the current action.
type NodeGraph struct {
	Nodes   []StoryNode
	Choices []StoryChoice
}

// MatchAction finds a skeleton node that matches the given action.
// It looks for a choice from the current node whose text matches the action content.
func (g *NodeGraph) MatchAction(action Action, ctx *NarrativeContext) *StoryNode {
	currentNodeID := int64(0)
	if ctx.CurrentNodeID != nil {
		currentNodeID = *ctx.CurrentNodeID
	}

	// Build a map from node ID to node for quick lookup
	nodeMap := make(map[int64]*StoryNode)
	for i := range g.Nodes {
		nodeMap[g.Nodes[i].ID] = &g.Nodes[i]
	}

	// If we have a current node, find choices leading out from it
	if currentNodeID > 0 {
		for _, c := range g.Choices {
			if c.FromNodeID == currentNodeID {
				// Check if this choice's text matches the action
				if c.ChoiceText != "" && action.Content != "" {
					// Simple substring match (case-insensitive)
					if strings.Contains(strings.ToLower(action.Content), strings.ToLower(c.ChoiceText)) ||
						strings.Contains(strings.ToLower(c.ChoiceText), strings.ToLower(action.Content)) {
						if node, ok := nodeMap[c.ToNodeID]; ok {
							return node
						}
					}
				}
			}
		}
	}

	// Fallback: scan all nodes for root node if no current node
	if currentNodeID == 0 {
		for i := range g.Nodes {
			if g.Nodes[i].IsRoot {
				return &g.Nodes[i]
			}
		}
	}

	// Last resort: return first node (should not happen in well-formed stories)
	if len(g.Nodes) > 0 {
		return &g.Nodes[0]
	}

	return nil
}

// isTerminal checks if a node has no outgoing choices (is an ending node).
func (g *NodeGraph) isTerminal(nodeID int64) bool {
	for _, c := range g.Choices {
		if c.FromNodeID == nodeID {
			return false
		}
	}
	return true
}

// StoryRunner orchestrates the skeleton (node graph) + flesh (DynamicEngine).
// It implements the interceptor pattern: death/aging checks run BEFORE skeleton node matching.
type StoryRunner struct {
	graph    *NodeGraph
	dynamics *DynamicEngine
	ctx      *NarrativeContext
	storyID  int64
}

// NewStoryRunner creates a new StoryRunner instance.
func NewStoryRunner(storyID int64, graph *NodeGraph, dynamics *DynamicEngine, initialCtx *NarrativeContext) *StoryRunner {
	return &StoryRunner{
		storyID:  storyID,
		graph:    graph,
		dynamics: dynamics,
		ctx:      initialCtx,
	}
}

// NextStep implements the interceptor pattern:
// 1. DEATH CHECK FIRST — death can strike before reaching any node
// 2. Age character (+1 day per step)
// 3. Check skeleton node match
// 4. Even on skeleton match, check tension (skeleton nodes can still inject sub-events)
// 5. Dynamic engine decision (no skeleton match)
func (s *StoryRunner) NextStep(action Action) (*NarrativeResult, error) {
	// 1. DEATH CHECK FIRST (before anything else)
	// This is the interceptor — death can strike before reaching any node
	if s.dynamics.evaluateDeath(s.ctx) {
		return s.triggerDeath()
	}

	// 2. Age character (micro-step: small increment)
	s.ageCharacter(1) // +1 day per step

	// 3. Check skeleton node match
	if node := s.graph.MatchAction(action, s.ctx); node != nil {
		// 4. Even on skeleton match, check tension — skeleton nodes can still inject sub-events
		needDrama, dramaType, err := s.dynamics.evaluateTension(s.ctx)
		if err == nil && needDrama {
			// Inject dramatic sub-event before executing the node
			if ev, narrative, err := s.dynamics.injectSubEvent(s.storyID, s.ctx, dramaType); err == nil && ev != nil {
				// Return the injected sub-event as a narrative result
				return &NarrativeResult{
					Content:       narrative,
					SourceType:    "DYNAMIC_EVENT",
					StateSnapshot: s.ctx,
					IsDeath:       false,
					IsEnd:         false,
				}, nil
			}
		}
		return s.executeNode(node)
	}

	// 5. Dynamic engine decision (no skeleton match)
	return s.dynamics.process(s.storyID, s.ctx, action)
}

// triggerDeath generates the death narrative and returns a death result.
func (s *StoryRunner) triggerDeath() (*NarrativeResult, error) {
	age := s.ctx.BioAge / 365
	narrative := fmt.Sprintf("在%d岁这一年，命运的齿轮终于停下了转动。你离开了这个世界，带着%s的遗憾。",
		age, s.ctx.Tags[0])

	// If we have an LLM, generate a more elaborate death scene
	if s.dynamics.llm != nil {
		prompt := fmt.Sprintf("角色在%d岁时去世，身上有标签：%v。请写一段死亡场景的叙述（3-5句），要有文学性和情感深度。使用中文。",
			age, s.ctx.Tags)
		if text, err := s.dynamics.llm.GenerateNodeNarrative(prompt); err == nil {
			narrative = text
		}
	}

	return &NarrativeResult{
		Content:    narrative,
		SourceType: "DYNAMIC_EVENT",
		IsDeath:    true,
		IsEnd:      true,
	}, nil
}

// executeNode executes a skeleton node and returns its narrative.
func (s *StoryRunner) executeNode(node *StoryNode) (*NarrativeResult, error) {
	// Update current node
	s.ctx.CurrentNodeID = &node.ID

	// Reset steps since conflict when reaching a milestone
	if node.IsMilestone {
		s.ctx.ResetStepsSinceConflict()
	} else {
		s.ctx.AddStepsSinceConflict(1)
	}

	// Get node content (narrative text)
	content := node.Narrative
	if content == "" && s.dynamics.llm != nil {
		// Try to get description from metadata
		var meta map[string]interface{}
		if err := json.Unmarshal(node.Metadata, &meta); err == nil {
			if desc, ok := meta["description"].(string); ok && desc != "" {
				prompt := fmt.Sprintf("节点场景：%s，角色状态：年龄%d岁，标签=%v。请生成节点叙述（2-3句）。",
					desc, s.ctx.BioAge/365, s.ctx.Tags)
				content, _ = s.dynamics.llm.GenerateNodeNarrative(prompt)
			}
		}
		// Fallback: generate from node key
		if content == "" {
			prompt := fmt.Sprintf("节点 key=%s，角色状态：年龄%d岁，标签=%v。请生成节点叙述（2-3句）。",
				node.NodeKey, s.ctx.BioAge/365, s.ctx.Tags)
			content, _ = s.dynamics.llm.GenerateNodeNarrative(prompt)
		}
	}

	// Determine if this is a terminal node (no outgoing choices)
	isEnd := s.graph.isTerminal(node.ID)

	return &NarrativeResult{
		Content:       content,
		SourceType:    "NODE",
		StateSnapshot: s.ctx,
		IsDeath:       false,
		IsEnd:         isEnd,
	}, nil
}

// ageCharacter adds days to the character's biological age.
func (s *StoryRunner) ageCharacter(days int) {
	s.ctx.BioAge += days
	s.ctx.ChronoAge += days
}

// GetContext returns the current blackboard state.
func (s *StoryRunner) GetContext() *NarrativeContext {
	return s.ctx
}