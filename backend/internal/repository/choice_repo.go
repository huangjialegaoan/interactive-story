package repository

import (
	"interactive-story/internal/domain"

	"github.com/jmoiron/sqlx"
)

type ChoiceRepository interface {
	Create(choice *domain.StoryChoice) error
	ListByStory(storyID int64) ([]domain.StoryChoice, error)
	ListByFromNode(fromNodeID int64) ([]domain.StoryChoice, error)
	Update(choice *domain.StoryChoice) error
	Delete(id int64) error
	BulkReplace(storyID int64, choices []domain.StoryChoice) error
}

type choiceRepo struct {
	db *sqlx.DB
}

func NewChoiceRepository(db *sqlx.DB) ChoiceRepository {
	return &choiceRepo{db: db}
}

func (r *choiceRepo) Create(c *domain.StoryChoice) error {
	result, err := r.db.Exec(
		`INSERT INTO story_choices (story_id, from_node_id, to_node_id, choice_text, sort_order) VALUES (?, ?, ?, ?, ?)`,
		c.StoryID, c.FromNodeID, c.ToNodeID, c.ChoiceText, c.SortOrder,
	)
	if err != nil {
		return err
	}
	c.ID, err = result.LastInsertId()
	return err
}

func (r *choiceRepo) ListByStory(storyID int64) ([]domain.StoryChoice, error) {
	var choices []domain.StoryChoice
	err := r.db.Select(&choices, `SELECT * FROM story_choices WHERE story_id = ? ORDER BY sort_order, id`, storyID)
	return choices, err
}

func (r *choiceRepo) ListByFromNode(fromNodeID int64) ([]domain.StoryChoice, error) {
	var choices []domain.StoryChoice
	err := r.db.Select(&choices, `SELECT * FROM story_choices WHERE from_node_id = ? ORDER BY sort_order, id`, fromNodeID)
	return choices, err
}

func (r *choiceRepo) Update(c *domain.StoryChoice) error {
	_, err := r.db.Exec(
		`UPDATE story_choices SET choice_text=?, sort_order=? WHERE id=?`,
		c.ChoiceText, c.SortOrder, c.ID,
	)
	return err
}

func (r *choiceRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM story_choices WHERE id = ?`, id)
	return err
}

func (r *choiceRepo) BulkReplace(storyID int64, choices []domain.StoryChoice) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete all existing choices for this story
	if _, err := tx.Exec(`DELETE FROM story_choices WHERE story_id = ?`, storyID); err != nil {
		return err
	}

	// Insert new choices
	for i := range choices {
		c := &choices[i]
		c.StoryID = storyID
		result, err := tx.Exec(
			`INSERT INTO story_choices (story_id, from_node_id, to_node_id, choice_text, sort_order) VALUES (?, ?, ?, ?, ?)`,
			storyID, c.FromNodeID, c.ToNodeID, c.ChoiceText, c.SortOrder,
		)
		if err != nil {
			return err
		}
		c.ID, err = result.LastInsertId()
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
