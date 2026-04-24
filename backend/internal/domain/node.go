package domain

import (
	"encoding/json"
	"time"
)

type StoryNode struct {
	ID            int64           `db:"id" json:"id"`
	StoryID       int64           `db:"story_id" json:"storyId"`
	NodeKey       string          `db:"node_key" json:"nodeKey"`
	Narrative     string          `db:"narrative" json:"narrative"`
	ImageURL      string          `db:"image_url" json:"imageUrl"`
	ImagePrompt   string          `db:"image_prompt" json:"imagePrompt"`
	IsRoot        bool            `db:"is_root" json:"isRoot"`
	PositionX     int             `db:"position_x" json:"positionX"`
	PositionY     int             `db:"position_y" json:"positionY"`
	IsMilestone   bool            `db:"is_milestone" json:"isMilestone"`
	Requirements  json.RawMessage `db:"requirements" json:"requirements"`
	Metadata      json.RawMessage `db:"metadata" json:"metadata"`
	CreatedAt     time.Time       `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time       `db:"updated_at" json:"updatedAt"`
}
