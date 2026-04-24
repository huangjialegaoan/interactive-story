package repository

import (
	"interactive-story/internal/domain"

	"github.com/jmoiron/sqlx"
)

type StoryRepository interface {
	Create(story *domain.Story) error
	GetByID(id int64) (*domain.Story, error)
	List(offset, limit int, status string) ([]domain.Story, int, error)
	Update(story *domain.Story) error
	Delete(id int64) error
}

type storyRepo struct {
	db *sqlx.DB
}

func NewStoryRepository(db *sqlx.DB) StoryRepository {
	return &storyRepo{db: db}
}

func (r *storyRepo) Create(s *domain.Story) error {
	result, err := r.db.Exec(
		`INSERT INTO stories (title, description, cover_image_url, status) VALUES (?, ?, ?, ?)`,
		s.Title, s.Description, s.CoverImageURL, s.Status,
	)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func (r *storyRepo) GetByID(id int64) (*domain.Story, error) {
	var s domain.Story
	err := r.db.Get(&s, `SELECT * FROM stories WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *storyRepo) List(offset, limit int, status string) ([]domain.Story, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM stories`
	args := []interface{}{}

	if status != "" {
		countQuery += ` WHERE status = ?`
		args = append(args, status)
	}
	if err := r.db.Get(&total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	query := `SELECT * FROM stories`
	if status != "" {
		query += ` WHERE status = ?`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`

	var stories []domain.Story
	var listArgs []interface{}
	if status != "" {
		listArgs = append(listArgs, status)
	}
	listArgs = append(listArgs, limit, offset)

	if err := r.db.Select(&stories, query, listArgs...); err != nil {
		return nil, 0, err
	}
	return stories, total, nil
}

func (r *storyRepo) Update(s *domain.Story) error {
	_, err := r.db.Exec(
		`UPDATE stories SET title=?, description=?, cover_image_url=?, status=? WHERE id=?`,
		s.Title, s.Description, s.CoverImageURL, s.Status, s.ID,
	)
	return err
}

func (r *storyRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM stories WHERE id = ?`, id)
	return err
}
