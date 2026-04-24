package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

// dynamicEventRow is used for scanning database rows with all columns
type dynamicEventRow struct {
	ID                int64
	StoryID           int64
	EventType         string
	TriggerTags       string // JSON string from DB
	Weight            float64
	NarrativeTemplate sql.NullString
	IsOptional        bool
	IsMandatory       bool
	ResultTags        string // JSON string from DB
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (r *dynamicEventRow) toDomain() (*domain.DynamicEvent, error) {
	e := &domain.DynamicEvent{
		ID:          r.ID,
		StoryID:     r.StoryID,
		EventType:   r.EventType,
		Weight:      r.Weight,
		IsOptional:  r.IsOptional,
		IsMandatory: r.IsMandatory,
	}

	if r.NarrativeTemplate.Valid {
		e.NarrativeTemplate = r.NarrativeTemplate.String
	}

	if err := json.Unmarshal([]byte(r.TriggerTags), &e.TriggerTags); err != nil {
		return nil, fmt.Errorf("unmarshal trigger_tags: %w", err)
	}

	if err := json.Unmarshal([]byte(r.ResultTags), &e.ResultTags); err != nil {
		return nil, fmt.Errorf("unmarshal result_tags: %w", err)
	}

	return e, nil
}

type DynamicEventRepository interface {
	Create(event *domain.DynamicEvent) error
	GetByStoryID(storyID int64) ([]domain.DynamicEvent, error)
	GetByType(storyID int64, eventType string) ([]domain.DynamicEvent, error)
	Update(event *domain.DynamicEvent) error
	Delete(id int64) error
}

type dynamicEventRepository struct {
	db *sqlx.DB
}

func NewDynamicEventRepository(db *sqlx.DB) DynamicEventRepository {
	return &dynamicEventRepository{db: db}
}

func (r *dynamicEventRepository) Create(event *domain.DynamicEvent) error {
	triggerTagsJSON, err := json.Marshal(event.TriggerTags)
	if err != nil {
		return fmt.Errorf("marshal trigger_tags: %w", err)
	}

	resultTagsJSON, err := json.Marshal(event.ResultTags)
	if err != nil {
		return fmt.Errorf("marshal result_tags: %w", err)
	}

	var narrativeTemplate interface{}
	if event.NarrativeTemplate != "" {
		narrativeTemplate = event.NarrativeTemplate
	}

	query := `INSERT INTO dynamic_events (story_id, event_type, trigger_tags, weight, narrative_template, is_optional, is_mandatory, result_tags) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query,
		event.StoryID,
		event.EventType,
		string(triggerTagsJSON),
		event.Weight,
		narrativeTemplate,
		event.IsOptional,
		event.IsMandatory,
		string(resultTagsJSON),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	event.ID = id

	return nil
}

func (r *dynamicEventRepository) GetByStoryID(storyID int64) ([]domain.DynamicEvent, error) {
	query := `SELECT id, story_id, event_type, trigger_tags, weight, narrative_template, is_optional, is_mandatory, result_tags, created_at, updated_at FROM dynamic_events WHERE story_id = ? ORDER BY id`

	rows, err := r.db.Queryx(query, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.DynamicEvent
	for rows.Next() {
		var row dynamicEventRow
		if err := rows.StructScan(&row); err != nil {
			return nil, err
		}
		e, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		events = append(events, *e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *dynamicEventRepository) GetByType(storyID int64, eventType string) ([]domain.DynamicEvent, error) {
	query := `SELECT id, story_id, event_type, trigger_tags, weight, narrative_template, is_optional, is_mandatory, result_tags, created_at, updated_at FROM dynamic_events WHERE story_id = ? AND event_type = ? ORDER BY id`

	rows, err := r.db.Queryx(query, storyID, eventType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.DynamicEvent
	for rows.Next() {
		var row dynamicEventRow
		if err := rows.StructScan(&row); err != nil {
			return nil, err
		}
		e, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		events = append(events, *e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *dynamicEventRepository) Update(event *domain.DynamicEvent) error {
	triggerTagsJSON, err := json.Marshal(event.TriggerTags)
	if err != nil {
		return fmt.Errorf("marshal trigger_tags: %w", err)
	}

	resultTagsJSON, err := json.Marshal(event.ResultTags)
	if err != nil {
		return fmt.Errorf("marshal result_tags: %w", err)
	}

	var narrativeTemplate interface{}
	if event.NarrativeTemplate != "" {
		narrativeTemplate = event.NarrativeTemplate
	}

	query := `UPDATE dynamic_events SET story_id=?, event_type=?, trigger_tags=?, weight=?, narrative_template=?, is_optional=?, is_mandatory=?, result_tags=? WHERE id=?`
	_, err = r.db.Exec(query,
		event.StoryID,
		event.EventType,
		string(triggerTagsJSON),
		event.Weight,
		narrativeTemplate,
		event.IsOptional,
		event.IsMandatory,
		string(resultTagsJSON),
		event.ID,
	)
	return err
}

func (r *dynamicEventRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM dynamic_events WHERE id = ?`, id)
	return err
}
