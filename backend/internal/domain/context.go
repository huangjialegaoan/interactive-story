package domain

import (
	"encoding/json"
)

// NarrativeContext represents the current state of a story session.
// It tracks all mutable narrative state including tags, tension, and progress.
type NarrativeContext struct {
	ID                 int64           `db:"id" json:"id"`
	SessionID          int64           `db:"session_id" json:"sessionId"`
	CurrentNodeID      *int64          `db:"current_node_id" json:"currentNodeId,omitempty"`
	BioAge             int             `db:"bio_age" json:"bioAge"` // in days
	ChronoAge          int             `db:"chrono_age" json:"chronoAge"`
	Tags               []string        `db:"tags" json:"tags"`
	TensionScore       float64         `db:"tension_score" json:"tensionScore"`
	StepsSinceConflict int             `db:"steps_since_conflict" json:"stepsSinceConflict"`
	Metadata           json.RawMessage `db:"metadata" json:"metadata,omitempty"`
}

// Action represents an available action or choice in the story.
type Action struct {
	Type    string                 `json:"type"` // 'choice', 'custom_input', 'auto'
	Content string                 `json:"content"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

// AIStateUpdate represents changes to narrative state computed by an AI.
type AIStateUpdate struct {
	AddTags      []string `json:"addTags"`
	RemoveTags   []string `json:"removeTags"`
	AgeImpact    int      `json:"ageImpact"` // days to add to bio_age
	TensionDelta float64  `json:"tensionDelta"`
	TriggerEvent string   `json:"triggerEvent,omitempty"`
}

// NarrativeResult is the result returned by StoryRunner.NextStep().
type NarrativeResult struct {
	Content       string           `json:"content"`
	SourceType    string           `json:"sourceType"` // "NODE", "DYNAMIC_EVENT", "AI_FILL"
	StateSnapshot *NarrativeContext `json:"stateSnapshot,omitempty"`
	IsDeath       bool             `json:"isDeath"`
	IsEnd         bool             `json:"isEnd"`
}

// NewNarrativeContext creates a new NarrativeContext with default values.
func NewNarrativeContext(sessionID int64) *NarrativeContext {
	return &NarrativeContext{
		SessionID:          sessionID,
		Tags:               []string{},
		TensionScore:       0.0,
		StepsSinceConflict: 0,
		Metadata:           json.RawMessage("{}"),
	}
}

// AddTag adds a tag to the context if it's not already present.
func (nc *NarrativeContext) AddTag(tag string) {
	for _, t := range nc.Tags {
		if t == tag {
			return
		}
	}
	nc.Tags = append(nc.Tags, tag)
}

// RemoveTag removes a tag from the context.
func (nc *NarrativeContext) RemoveTag(tag string) {
	newTags := make([]string, 0, len(nc.Tags))
	for _, t := range nc.Tags {
		if t != tag {
			newTags = append(newTags, t)
		}
	}
	nc.Tags = newTags
}

// HasTag checks if the context has a specific tag.
func (nc *NarrativeContext) HasTag(tag string) bool {
	for _, t := range nc.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// ApplyAIUpdate applies an AIStateUpdate to the narrative context.
func (nc *NarrativeContext) ApplyAIUpdate(update *AIStateUpdate) {
	for _, tag := range update.AddTags {
		nc.AddTag(tag)
	}
	for _, tag := range update.RemoveTags {
		nc.RemoveTag(tag)
	}
	nc.BioAge += update.AgeImpact
	nc.TensionScore += update.TensionDelta
	if nc.TensionScore < 0 {
		nc.TensionScore = 0
	}
}

// AddStepsSinceConflict increments the steps since last conflict.
func (nc *NarrativeContext) AddStepsSinceConflict(n int) {
	nc.StepsSinceConflict += n
}

// ResetStepsSinceConflict resets the conflict counter to zero.
func (nc *NarrativeContext) ResetStepsSinceConflict() {
	nc.StepsSinceConflict = 0
}
