package domain

import "time"

type StoryChoice struct {
	ID         int64     `db:"id" json:"id"`
	StoryID    int64     `db:"story_id" json:"storyId"`
	FromNodeID int64     `db:"from_node_id" json:"fromNodeId"`
	ToNodeID   int64     `db:"to_node_id" json:"toNodeId"`
	ChoiceText string    `db:"choice_text" json:"choiceText"`
	SortOrder  int       `db:"sort_order" json:"sortOrder"`
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
}
