package domain

import (
	"encoding/json"
	"time"
)

type PlaySession struct {
	ID            int64           `db:"id" json:"id"`
	StoryID       int64           `db:"story_id" json:"storyId"`
	SessionToken  string          `db:"session_token" json:"sessionToken"`
	CurrentNodeID *int64          `db:"current_node_id" json:"currentNodeId"`
	PathHistory   json.RawMessage `db:"path_history" json:"pathHistory"`
	StartedAt     time.Time       `db:"started_at" json:"startedAt"`
	CompletedAt   *time.Time      `db:"completed_at" json:"completedAt"`
}
