package domain

import (
	"encoding/json"
	"time"
)

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

type JobType string

const (
	JobTypeText     JobType = "text"
	JobTypeImage    JobType = "image"
	JobTypeFullNode JobType = "full_node"
)

type GenerationJob struct {
	ID         int64           `db:"id" json:"id"`
	StoryID    int64           `db:"story_id" json:"storyId"`
	NodeID     *int64          `db:"node_id" json:"nodeId"`
	JobType    JobType         `db:"job_type" json:"jobType"`
	Status     JobStatus       `db:"status" json:"status"`
	Prompt     string          `db:"prompt" json:"prompt"`
	Result     json.RawMessage `db:"result" json:"result"`
	ErrorMsg   string          `db:"error_msg" json:"errorMsg"`
	CreatedAt  time.Time       `db:"created_at" json:"createdAt"`
	StartedAt  *time.Time      `db:"started_at" json:"startedAt"`
	FinishedAt *time.Time      `db:"finished_at" json:"finishedAt"`
}
