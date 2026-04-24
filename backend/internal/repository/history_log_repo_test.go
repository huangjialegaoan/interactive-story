package repository

import (
	"encoding/json"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

func getTestDBHistoryLog(t *testing.T) *sqlx.DB {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "gsuser:Gs@db?>>@tcp(172.16.66.200:20000)/interactive_story?charset=utf8mb4&parseTime=True"
	}

	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		t.Skipf("Skipping test: cannot connect to test database: %v", err)
		return nil
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	return db
}

func setupHistoryLogTestTable(t *testing.T, db *sqlx.DB) {
	// Create the play_sessions table first (FK dependency)
	sessionSchema := `
	CREATE TABLE IF NOT EXISTS play_sessions (
		id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		story_id        BIGINT UNSIGNED NOT NULL,
		session_token   VARCHAR(128) NOT NULL,
		current_node_id BIGINT UNSIGNED NULL,
		path_history    JSONB NOT NULL DEFAULT '[]',
		completed_at    TIMESTAMP NULL,
		created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uk_token (session_token)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err := db.Exec(sessionSchema)
	if err != nil {
		t.Fatalf("Failed to create play_sessions table: %v", err)
	}

	// Create the story_history_logs table if it doesn't exist
	schema := `
	CREATE TABLE IF NOT EXISTS story_history_logs (
		id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		session_id     BIGINT UNSIGNED NOT NULL,
		sequence_order INT NOT NULL DEFAULT 0,
		source_type    ENUM('NODE', 'DYNAMIC_EVENT', 'AI_FILL') NOT NULL,
		content        TEXT NOT NULL,
		state_snapshot JSONB NOT NULL DEFAULT '{}',
		created_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (session_id) REFERENCES play_sessions(id) ON DELETE CASCADE,
		INDEX idx_session_order (session_id, sequence_order)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err = db.Exec(schema)
	if err != nil {
		t.Fatalf("Failed to create story_history_logs table: %v", err)
	}
}

func cleanupHistoryLogTestTable(t *testing.T, db *sqlx.DB) {
	_, _ = db.Exec("DELETE FROM story_history_logs")
	_, _ = db.Exec("DELETE FROM play_sessions")
}

func cleanupHistoryLogTestTableDrop(t *testing.T, db *sqlx.DB) {
	db.Exec("DROP TABLE IF EXISTS story_history_logs")
	db.Exec("DROP TABLE IF EXISTS play_sessions")
}

func TestHistoryLogRepository_Append(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create a session first
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-1')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-1'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	nodeID := int64(100)
	stateSnapshot := &domain.NarrativeContext{
		SessionID:          sessionID,
		CurrentNodeID:      &nodeID,
		BioAge:             3650,
		ChronoAge:          3650,
		Tags:               []string{"赌徒", "健康"},
		TensionScore:       5.5,
		StepsSinceConflict: 3,
		Metadata:           json.RawMessage(`{"wealth":"rich"}`),
	}

	err = repo.Append(sessionID, SourceNode, "First content", stateSnapshot)
	if err != nil {
		t.Fatalf("Append failed: %v", err)
	}

	// Append second entry
	err = repo.Append(sessionID, SourceAIFill, "Second content", stateSnapshot)
	if err != nil {
		t.Fatalf("Append second failed: %v", err)
	}

	// Verify by reading
	entries, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("Expected 2 entries, got %d", len(entries))
	}

	if entries[0].SourceType != SourceNode {
		t.Errorf("Expected first source type NODE, got %s", entries[0].SourceType)
	}
	if entries[0].Content != "First content" {
		t.Errorf("Expected first content 'First content', got '%s'", entries[0].Content)
	}
	if entries[0].SequenceOrder != 1 {
		t.Errorf("Expected first sequence_order 1, got %d", entries[0].SequenceOrder)
	}

	if entries[1].SourceType != SourceAIFill {
		t.Errorf("Expected second source type AI_FILL, got %s", entries[1].SourceType)
	}
	if entries[1].Content != "Second content" {
		t.Errorf("Expected second content 'Second content', got '%s'", entries[1].Content)
	}
	if entries[1].SequenceOrder != 2 {
		t.Errorf("Expected second sequence_order 2, got %d", entries[1].SequenceOrder)
	}

	// Verify state snapshot was stored
	var snapshot domain.NarrativeContext
	if err := json.Unmarshal(entries[0].StateSnapshot, &snapshot); err != nil {
		t.Fatalf("Failed to unmarshal state snapshot: %v", err)
	}
	if snapshot.BioAge != 3650 {
		t.Errorf("Expected bio_age 3650 in snapshot, got %d", snapshot.BioAge)
	}
	if len(snapshot.Tags) != 2 {
		t.Errorf("Expected 2 tags in snapshot, got %d", len(snapshot.Tags))
	}
}

func TestHistoryLogRepository_Append_NilStateSnapshot(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create a session first
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-2')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-2'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	// Append with nil state snapshot
	err = repo.Append(sessionID, SourceDynamicEvent, "Content with nil snapshot", nil)
	if err != nil {
		t.Fatalf("Append with nil snapshot failed: %v", err)
	}

	// Verify
	entries, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	if string(entries[0].StateSnapshot) != "{}" {
		t.Errorf("Expected empty JSON object for nil snapshot, got '%s'", string(entries[0].StateSnapshot))
	}
}

func TestHistoryLogRepository_GetBySessionID(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create sessions
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-3a')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}
	_, err = db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-3b')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID1, sessionID2 int64
	err = db.Get(&sessionID1, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-3a'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 1: %v", err)
	}
	err = db.Get(&sessionID2, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-3b'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 2: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	// Create history entries for session 1
	stateSnapshot := &domain.NarrativeContext{SessionID: sessionID1, BioAge: 1000}
	repo.Append(sessionID1, SourceNode, "Session 1 Entry 1", stateSnapshot)
	repo.Append(sessionID1, SourceNode, "Session 1 Entry 2", stateSnapshot)

	// Create history entries for session 2
	stateSnapshot2 := &domain.NarrativeContext{SessionID: sessionID2, BioAge: 2000}
	repo.Append(sessionID2, SourceAIFill, "Session 2 Entry 1", stateSnapshot2)

	// Test GetBySessionID for session 1
	entries1, err := repo.GetBySessionID(sessionID1)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries1) != 2 {
		t.Errorf("Expected 2 entries for session 1, got %d", len(entries1))
	}

	// Verify ordering
	if entries1[0].SequenceOrder != 1 || entries1[1].SequenceOrder != 2 {
		t.Error("Expected entries ordered by sequence_order")
	}

	// Test GetBySessionID for session 2
	entries2, err := repo.GetBySessionID(sessionID2)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries2) != 1 {
		t.Errorf("Expected 1 entry for session 2, got %d", len(entries2))
	}

	// Test GetBySessionID for non-existent session
	entries3, err := repo.GetBySessionID(9999)
	if err != nil {
		t.Fatalf("GetBySessionID failed for non-existent session: %v", err)
	}

	if len(entries3) != 0 {
		t.Errorf("Expected 0 entries for non-existent session, got %d", len(entries3))
	}
}

func TestHistoryLogRepository_GetExportText(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-4')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-4'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	// Create history entries
	stateSnapshot := &domain.NarrativeContext{SessionID: sessionID}
	repo.Append(sessionID, SourceNode, "First paragraph", stateSnapshot)
	repo.Append(sessionID, SourceDynamicEvent, "Second paragraph", stateSnapshot)
	repo.Append(sessionID, SourceAIFill, "Third paragraph", stateSnapshot)

	// Test GetExportText
	exportText, err := repo.GetExportText(sessionID)
	if err != nil {
		t.Fatalf("GetExportText failed: %v", err)
	}

	expected := "First paragraph\n\nSecond paragraph\n\nThird paragraph"
	if exportText != expected {
		t.Errorf("Expected export text '%s', got '%s'", expected, exportText)
	}

	// Test GetExportText for session with no entries
	_, err = db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-4b')`)
	if err != nil {
		t.Fatalf("Failed to create second test session: %v", err)
	}

	var sessionID2 int64
	err = db.Get(&sessionID2, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-4b'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 2: %v", err)
	}

	exportText2, err := repo.GetExportText(sessionID2)
	if err != nil {
		t.Fatalf("GetExportText failed for empty session: %v", err)
	}

	if exportText2 != "" {
		t.Errorf("Expected empty export text for empty session, got '%s'", exportText2)
	}
}

func TestHistoryLogRepository_GetSequenceCount(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create sessions
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-5a')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}
	_, err = db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-5b')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID1, sessionID2 int64
	err = db.Get(&sessionID1, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-5a'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 1: %v", err)
	}
	err = db.Get(&sessionID2, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-5b'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 2: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	// Create history entries for session 1
	stateSnapshot := &domain.NarrativeContext{SessionID: sessionID1}
	repo.Append(sessionID1, SourceNode, "Entry 1", stateSnapshot)
	repo.Append(sessionID1, SourceNode, "Entry 2", stateSnapshot)
	repo.Append(sessionID1, SourceDynamicEvent, "Entry 3", stateSnapshot)

	// Create history entry for session 2
	stateSnapshot2 := &domain.NarrativeContext{SessionID: sessionID2}
	repo.Append(sessionID2, SourceAIFill, "Entry A", stateSnapshot2)

	// Test GetSequenceCount for session 1
	count1, err := repo.GetSequenceCount(sessionID1)
	if err != nil {
		t.Fatalf("GetSequenceCount failed: %v", err)
	}

	if count1 != 3 {
		t.Errorf("Expected 3 entries for session 1, got %d", count1)
	}

	// Test GetSequenceCount for session 2
	count2, err := repo.GetSequenceCount(sessionID2)
	if err != nil {
		t.Fatalf("GetSequenceCount failed: %v", err)
	}

	if count2 != 1 {
		t.Errorf("Expected 1 entry for session 2, got %d", count2)
	}

	// Test GetSequenceCount for non-existent session
	count3, err := repo.GetSequenceCount(9999)
	if err != nil {
		t.Fatalf("GetSequenceCount failed for non-existent session: %v", err)
	}

	if count3 != 0 {
		t.Errorf("Expected 0 entries for non-existent session, got %d", count3)
	}
}

func TestHistoryLogRepository_SequenceOrderAutoIncrement(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-6')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-6'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	stateSnapshot := &domain.NarrativeContext{SessionID: sessionID}

	// Append 5 entries and verify sequence order auto-increments
	for i := 1; i <= 5; i++ {
		err = repo.Append(sessionID, SourceNode, "Entry content", stateSnapshot)
		if err != nil {
			t.Fatalf("Append %d failed: %v", i, err)
		}
	}

	// Verify sequence order is correct
	entries, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries) != 5 {
		t.Fatalf("Expected 5 entries, got %d", len(entries))
	}

	for i, entry := range entries {
		expectedOrder := i + 1
		if entry.SequenceOrder != expectedOrder {
			t.Errorf("Expected sequence_order %d, got %d", expectedOrder, entry.SequenceOrder)
		}
	}
}

func TestHistoryLogRepository_DifferentSourceTypes(t *testing.T) {
	db := getTestDBHistoryLog(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupHistoryLogTestTable(t, db)
	defer cleanupHistoryLogTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-history-7')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-history-7'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewHistoryLogRepository(db)

	stateSnapshot := &domain.NarrativeContext{SessionID: sessionID}

	// Append with different source types
	err = repo.Append(sessionID, SourceNode, "Node content", stateSnapshot)
	if err != nil {
		t.Fatalf("Append NODE failed: %v", err)
	}

	err = repo.Append(sessionID, SourceDynamicEvent, "Dynamic event content", stateSnapshot)
	if err != nil {
		t.Fatalf("Append DYNAMIC_EVENT failed: %v", err)
	}

	err = repo.Append(sessionID, SourceAIFill, "AI fill content", stateSnapshot)
	if err != nil {
		t.Fatalf("Append AI_FILL failed: %v", err)
	}

	// Verify
	entries, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if len(entries) != 3 {
		t.Fatalf("Expected 3 entries, got %d", len(entries))
	}

	if entries[0].SourceType != SourceNode {
		t.Errorf("Expected source type NODE, got %s", entries[0].SourceType)
	}
	if entries[1].SourceType != SourceDynamicEvent {
		t.Errorf("Expected source type DYNAMIC_EVENT, got %s", entries[1].SourceType)
	}
	if entries[2].SourceType != SourceAIFill {
		t.Errorf("Expected source type AI_FILL, got %s", entries[2].SourceType)
	}
}
