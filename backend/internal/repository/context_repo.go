package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

// contextRow is used for scanning database rows with all columns
type contextRow struct {
	ID                 int64
	SessionID          int64
	CurrentNodeID      sql.NullInt64
	BioAge             int
	ChronoAge          int
	Tags               string // JSON string from DB
	TensionScore       float64
	StepsSinceConflict int
	Metadata           string // JSON string from DB
}

func (r *contextRow) toDomain() (*domain.NarrativeContext, error) {
	ctx := &domain.NarrativeContext{
		ID:                 r.ID,
		SessionID:          r.SessionID,
		BioAge:             r.BioAge,
		ChronoAge:          r.ChronoAge,
		TensionScore:       r.TensionScore,
		StepsSinceConflict: r.StepsSinceConflict,
	}

	if r.CurrentNodeID.Valid {
		ctx.CurrentNodeID = &r.CurrentNodeID.Int64
	}

	if err := json.Unmarshal([]byte(r.Tags), &ctx.Tags); err != nil {
		return nil, fmt.Errorf("unmarshal tags: %w", err)
	}

	ctx.Metadata = json.RawMessage(r.Metadata)

	return ctx, nil
}

// ContextRepository defines operations on user_narrative_context
type ContextRepository interface {
	Create(ctx *domain.NarrativeContext) error
	GetBySessionID(sessionID int64) (*domain.NarrativeContext, error)
	Update(ctx *domain.NarrativeContext) error
	Upsert(ctx *domain.NarrativeContext) error // insert or update
	Delete(sessionID int64) error
}

type contextRepository struct {
	db *sqlx.DB
}

// NewContextRepository creates a new ContextRepository
func NewContextRepository(db *sqlx.DB) ContextRepository {
	return &contextRepository{db: db}
}

func (r *contextRepository) Create(ctx *domain.NarrativeContext) error {
	tagsJSON, err := json.Marshal(ctx.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	var metadataJSON []byte
	if ctx.Metadata != nil {
		metadataJSON = ctx.Metadata
	} else {
		metadataJSON = []byte("{}")
	}

	var currentNodeID interface{}
	if ctx.CurrentNodeID != nil {
		currentNodeID = *ctx.CurrentNodeID
	}

	query := `INSERT INTO user_narrative_context (session_id, current_node_id, bio_age, chrono_age, tags, tension_score, steps_since_conflict, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query,
		ctx.SessionID,
		currentNodeID,
		ctx.BioAge,
		ctx.ChronoAge,
		string(tagsJSON),
		ctx.TensionScore,
		ctx.StepsSinceConflict,
		string(metadataJSON),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	ctx.ID = id

	return nil
}

func (r *contextRepository) GetBySessionID(sessionID int64) (*domain.NarrativeContext, error) {
	query := `SELECT id, session_id, current_node_id, bio_age, chrono_age, tags, tension_score, steps_since_conflict, metadata FROM user_narrative_context WHERE session_id = ?`

	var row contextRow
	if err := r.db.Get(&row, query, sessionID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return row.toDomain()
}

func (r *contextRepository) Update(ctx *domain.NarrativeContext) error {
	tagsJSON, err := json.Marshal(ctx.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	metadataJSON, err := json.Marshal(ctx.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	var currentNodeID interface{}
	if ctx.CurrentNodeID != nil {
		currentNodeID = *ctx.CurrentNodeID
	}

	query := `UPDATE user_narrative_context SET current_node_id=?, bio_age=?, chrono_age=?, tags=?, tension_score=?, steps_since_conflict=?, metadata=? WHERE id=?`
	_, err = r.db.Exec(query,
		currentNodeID,
		ctx.BioAge,
		ctx.ChronoAge,
		string(tagsJSON),
		ctx.TensionScore,
		ctx.StepsSinceConflict,
		string(metadataJSON),
		ctx.ID,
	)
	return err
}

func (r *contextRepository) Upsert(ctx *domain.NarrativeContext) error {
	tagsJSON, err := json.Marshal(ctx.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	metadataJSON, err := json.Marshal(ctx.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	var currentNodeID interface{}
	if ctx.CurrentNodeID != nil {
		currentNodeID = *ctx.CurrentNodeID
	}

	query := `INSERT INTO user_narrative_context (session_id, current_node_id, bio_age, chrono_age, tags, tension_score, steps_since_conflict, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE current_node_id=VALUES(current_node_id), bio_age=VALUES(bio_age), chrono_age=VALUES(chrono_age), tags=VALUES(tags), tension_score=VALUES(tension_score), steps_since_conflict=VALUES(steps_since_conflict), metadata=VALUES(metadata)`
	result, err := r.db.Exec(query,
		ctx.SessionID,
		currentNodeID,
		ctx.BioAge,
		ctx.ChronoAge,
		string(tagsJSON),
		ctx.TensionScore,
		ctx.StepsSinceConflict,
		string(metadataJSON),
	)
	if err != nil {
		return err
	}

	// If this was an insert, get the LastInsertId
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	if id > 0 {
		ctx.ID = id
	}

	return nil
}

func (r *contextRepository) Delete(sessionID int64) error {
	_, err := r.db.Exec(`DELETE FROM user_narrative_context WHERE session_id = ?`, sessionID)
	return err
}
