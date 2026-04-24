package repository

import (
	"interactive-story/internal/domain"

	"github.com/jmoiron/sqlx"
)

type SessionRepository interface {
	Create(session *domain.PlaySession) error
	GetByID(id int64) (*domain.PlaySession, error)
	GetByToken(token string) (*domain.PlaySession, error)
	Update(session *domain.PlaySession) error
}

type sessionRepo struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) SessionRepository {
	return &sessionRepo{db: db}
}

func (r *sessionRepo) Create(s *domain.PlaySession) error {
	result, err := r.db.Exec(
		`INSERT INTO play_sessions (story_id, session_token, current_node_id, path_history) VALUES (?, ?, ?, ?)`,
		s.StoryID, s.SessionToken, s.CurrentNodeID, s.PathHistory,
	)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func (r *sessionRepo) GetByID(id int64) (*domain.PlaySession, error) {
	var s domain.PlaySession
	err := r.db.Get(&s, `SELECT * FROM play_sessions WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *sessionRepo) GetByToken(token string) (*domain.PlaySession, error) {
	var s domain.PlaySession
	err := r.db.Get(&s, `SELECT * FROM play_sessions WHERE session_token = ?`, token)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *sessionRepo) Update(s *domain.PlaySession) error {
	_, err := r.db.Exec(
		`UPDATE play_sessions SET current_node_id=?, path_history=?, completed_at=? WHERE id=?`,
		s.CurrentNodeID, s.PathHistory, s.CompletedAt, s.ID,
	)
	return err
}
