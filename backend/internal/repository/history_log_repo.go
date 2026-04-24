package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

// SourceType represents the source of a history log entry
type SourceType string

const (
	SourceNode         SourceType = "NODE"
	SourceDynamicEvent SourceType = "DYNAMIC_EVENT"
	SourceAIFill       SourceType = "AI_FILL"
)

// HistoryLogEntry represents a single history log entry
type HistoryLogEntry struct {
	ID            int64          `db:"id" json:"id"`
	SessionID     int64          `db:"session_id" json:"sessionId"`
	SequenceOrder int            `db:"sequence_order" json:"sequenceOrder"`
	SourceType    SourceType     `db:"source_type" json:"sourceType"`
	Content       string         `db:"content" json:"content"`
	StateSnapshot json.RawMessage `db:"state_snapshot" json:"stateSnapshot,omitempty"`
}

// historyLogRow is used for scanning database rows
type historyLogRow struct {
	ID            int64
	SessionID     int64
	SequenceOrder int
	SourceType    string
	Content       string
	StateSnapshot string // JSON string from DB
}

func (r *historyLogRow) toDomain() *HistoryLogEntry {
	return &HistoryLogEntry{
		ID:            r.ID,
		SessionID:     r.SessionID,
		SequenceOrder: r.SequenceOrder,
		SourceType:    SourceType(r.SourceType),
		Content:       r.Content,
		StateSnapshot: json.RawMessage(r.StateSnapshot),
	}
}

// HistoryLogRepository defines operations on story_history_logs
type HistoryLogRepository interface {
	Append(sessionID int64, sourceType SourceType, content string, stateSnapshot *domain.NarrativeContext) error
	GetBySessionID(sessionID int64) ([]HistoryLogEntry, error)
	GetExportText(sessionID int64) (string, error)
	GetSequenceCount(sessionID int64) (int, error)
}

type historyLogRepository struct {
	db *sqlx.DB
}

// NewHistoryLogRepository creates a new HistoryLogRepository
func NewHistoryLogRepository(db *sqlx.DB) HistoryLogRepository {
	return &historyLogRepository{db: db}
}

func (r *historyLogRepository) Append(sessionID int64, sourceType SourceType, content string, stateSnapshot *domain.NarrativeContext) error {
	// Marshal the state snapshot to JSON
	var snapshotJSON []byte
	var err error
	if stateSnapshot != nil {
		snapshotJSON, err = json.Marshal(stateSnapshot)
		if err != nil {
			return fmt.Errorf("marshal state snapshot: %w", err)
		}
	} else {
		snapshotJSON = []byte("{}")
	}

	// Get the next sequence order using COALESCE to handle NULL case
	query := `INSERT INTO story_history_logs (session_id, sequence_order, source_type, content, state_snapshot)
		VALUES (?, (SELECT COALESCE(MAX(sequence_order), 0) + 1 FROM (SELECT sequence_order FROM story_history_logs WHERE session_id = ?) AS t), ?, ?, ?)`

	result, err := r.db.Exec(query, sessionID, sessionID, sourceType, content, string(snapshotJSON))
	if err != nil {
		return fmt.Errorf("insert history log: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}
	if id == 0 {
		return fmt.Errorf("failed to insert history log: last insert id is 0")
	}

	return nil
}

func (r *historyLogRepository) GetBySessionID(sessionID int64) ([]HistoryLogEntry, error) {
	query := `SELECT id, session_id, sequence_order, source_type, content, state_snapshot
		FROM story_history_logs WHERE session_id = ? ORDER BY sequence_order ASC`

	var rows []historyLogRow
	if err := r.db.Select(&rows, query, sessionID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("select history logs: %w", err)
	}

	entries := make([]HistoryLogEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, *row.toDomain())
	}

	return entries, nil
}

func (r *historyLogRepository) GetExportText(sessionID int64) (string, error) {
	query := `SELECT content FROM story_history_logs WHERE session_id = ? ORDER BY sequence_order ASC`

	var contents []string
	if err := r.db.Select(&contents, query, sessionID); err != nil {
		return "", fmt.Errorf("select history logs for export: %w", err)
	}

	// Join contents with double newline separator
	exportText := ""
	for i, content := range contents {
		if i > 0 {
			exportText += "\n\n"
		}
		exportText += content
	}

	return exportText, nil
}

func (r *historyLogRepository) GetSequenceCount(sessionID int64) (int, error) {
	query := `SELECT COUNT(*) FROM story_history_logs WHERE session_id = ?`

	var count int
	if err := r.db.Get(&count, query, sessionID); err != nil {
		return 0, fmt.Errorf("count history logs: %w", err)
	}

	return count, nil
}
