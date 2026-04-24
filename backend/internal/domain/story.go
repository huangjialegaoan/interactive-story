package domain

import "time"

type StoryStatus string

const (
	StoryStatusDraft      StoryStatus = "draft"
	StoryStatusGenerating StoryStatus = "generating"
	StoryStatusPublished  StoryStatus = "published"
	StoryStatusArchived   StoryStatus = "archived"
)

type Story struct {
	ID            int64       `db:"id" json:"id"`
	Title         string      `db:"title" json:"title"`
	Description   string      `db:"description" json:"description"`
	CoverImageURL string      `db:"cover_image_url" json:"coverImageUrl"`
	Status        StoryStatus `db:"status" json:"status"`
	CreatedAt     time.Time   `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time   `db:"updated_at" json:"updatedAt"`
}

type CreateStoryRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type UpdateStoryRequest struct {
	Title         *string `json:"title"`
	Description   *string `json:"description"`
	CoverImageURL *string `json:"coverImageUrl"`
	Status        *string `json:"status"`
}

type StoryWithGraph struct {
	Story   Story        `json:"story"`
	Nodes   []StoryNode  `json:"nodes"`
	Choices []StoryChoice `json:"choices"`
}
