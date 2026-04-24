package repository

import (
	"interactive-story/internal/domain"

	"github.com/jmoiron/sqlx"
)

type GenerationRepository interface {
	Create(job *domain.GenerationJob) error
	GetByID(id int64) (*domain.GenerationJob, error)
	ListByStory(storyID int64) ([]domain.GenerationJob, error)
	Update(job *domain.GenerationJob) error
}

type generationRepo struct {
	db *sqlx.DB
}

func NewGenerationRepository(db *sqlx.DB) GenerationRepository {
	return &generationRepo{db: db}
}

func (r *generationRepo) Create(j *domain.GenerationJob) error {
	result, err := r.db.Exec(
		`INSERT INTO generation_jobs (story_id, node_id, job_type, status, prompt) VALUES (?, ?, ?, ?, ?)`,
		j.StoryID, j.NodeID, j.JobType, j.Status, j.Prompt,
	)
	if err != nil {
		return err
	}
	j.ID, err = result.LastInsertId()
	return err
}

func (r *generationRepo) GetByID(id int64) (*domain.GenerationJob, error) {
	var j domain.GenerationJob
	err := r.db.Get(&j, `SELECT * FROM generation_jobs WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *generationRepo) ListByStory(storyID int64) ([]domain.GenerationJob, error) {
	var jobs []domain.GenerationJob
	err := r.db.Select(&jobs, `SELECT * FROM generation_jobs WHERE story_id = ? ORDER BY created_at DESC`, storyID)
	return jobs, err
}

func (r *generationRepo) Update(j *domain.GenerationJob) error {
	_, err := r.db.Exec(
		`UPDATE generation_jobs SET status=?, result=?, error_msg=?, started_at=?, finished_at=? WHERE id=?`,
		j.Status, j.Result, j.ErrorMsg, j.StartedAt, j.FinishedAt, j.ID,
	)
	return err
}
