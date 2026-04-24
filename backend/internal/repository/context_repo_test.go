package repository

import (
	"encoding/json"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

func getTestDBContext(t *testing.T) *sqlx.DB {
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

func setupContextTestTable(t *testing.T, db *sqlx.DB) {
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

	// Create the user_narrative_context table if it doesn't exist
	schema := `
	CREATE TABLE IF NOT EXISTS user_narrative_context (
		id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		session_id          BIGINT UNSIGNED NOT NULL,
		current_node_id     BIGINT UNSIGNED NULL,
		bio_age             INT NOT NULL DEFAULT 0,
		chrono_age          INT NOT NULL DEFAULT 0,
		tags                JSONB NOT NULL DEFAULT '[]',
		tension_score       FLOAT NOT NULL DEFAULT 0.0,
		steps_since_conflict INT NOT NULL DEFAULT 0,
		metadata            JSONB NOT NULL DEFAULT '{}',
		created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY (session_id) REFERENCES play_sessions(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err = db.Exec(schema)
	if err != nil {
		t.Fatalf("Failed to create user_narrative_context table: %v", err)
	}
}

func cleanupContextTestTable(t *testing.T, db *sqlx.DB) {
	_, _ = db.Exec("DELETE FROM user_narrative_context")
	_, _ = db.Exec("DELETE FROM play_sessions")
}

func cleanupContextTestTableDrop(t *testing.T, db *sqlx.DB) {
	db.Exec("DROP TABLE IF EXISTS user_narrative_context")
	db.Exec("DROP TABLE IF EXISTS play_sessions")
}

func TestContextRepository_Create(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create a session first
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-1')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-1'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewContextRepository(db)

	nodeID := int64(100)
	ctx := &domain.NarrativeContext{
		SessionID:          sessionID,
		CurrentNodeID:      &nodeID,
		BioAge:             3650, // 10 years in days
		ChronoAge:          3650,
		Tags:               []string{"赌徒", "健康"},
		TensionScore:       5.5,
		StepsSinceConflict: 3,
		Metadata:           json.RawMessage(`{"wealth":"rich"}`),
	}

	err = repo.Create(ctx)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if ctx.ID == 0 {
		t.Error("Expected context ID to be set after Create")
	}

	// Verify by reading
	result, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected context to be found")
	}

	if result.BioAge != 3650 {
		t.Errorf("Expected bio_age 3650, got %d", result.BioAge)
	}
	if result.TensionScore != 5.5 {
		t.Errorf("Expected tension_score 5.5, got %f", result.TensionScore)
	}
	if len(result.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(result.Tags))
	}
	if result.CurrentNodeID == nil || *result.CurrentNodeID != 100 {
		t.Error("Expected current_node_id to be 100")
	}
}

func TestContextRepository_GetBySessionID(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create sessions
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-2a')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}
	_, err = db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-2b')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID1, sessionID2 int64
	err = db.Get(&sessionID1, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-2a'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 1: %v", err)
	}
	err = db.Get(&sessionID2, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-2b'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 2: %v", err)
	}

	repo := NewContextRepository(db)

	nodeID := int64(200)
	ctx1 := &domain.NarrativeContext{
		SessionID:          sessionID1,
		CurrentNodeID:      &nodeID,
		BioAge:             1000,
		ChronoAge:          1100,
		Tags:               []string{"Tag1"},
		TensionScore:       1.0,
		StepsSinceConflict: 0,
		Metadata:           json.RawMessage(`{}`),
	}

	ctx2 := &domain.NarrativeContext{
		SessionID:          sessionID2,
		BioAge:             2000,
		ChronoAge:          2100,
		Tags:               []string{"Tag2", "Tag3"},
		TensionScore:       2.0,
		StepsSinceConflict: 5,
		Metadata:           json.RawMessage(`{"key":"value"}`),
	}

	if err := repo.Create(ctx1); err != nil {
		t.Fatalf("Create ctx1 failed: %v", err)
	}
	if err := repo.Create(ctx2); err != nil {
		t.Fatalf("Create ctx2 failed: %v", err)
	}

	// Test GetBySessionID for session 1
	result1, err := repo.GetBySessionID(sessionID1)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result1 == nil {
		t.Fatal("Expected context to be found for session 1")
	}
	if result1.BioAge != 1000 {
		t.Errorf("Expected bio_age 1000 for session 1, got %d", result1.BioAge)
	}
	if len(result1.Tags) != 1 {
		t.Errorf("Expected 1 tag for session 1, got %d", len(result1.Tags))
	}

	// Test GetBySessionID for session 2
	result2, err := repo.GetBySessionID(sessionID2)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result2 == nil {
		t.Fatal("Expected context to be found for session 2")
	}
	if result2.TensionScore != 2.0 {
		t.Errorf("Expected tension_score 2.0 for session 2, got %f", result2.TensionScore)
	}

	// Test GetBySessionID for non-existent session
	result3, err := repo.GetBySessionID(9999)
	if err != nil {
		t.Fatalf("GetBySessionID failed for non-existent session: %v", err)
	}

	if result3 != nil {
		t.Errorf("Expected nil for non-existent session, got %v", result3)
	}
}

func TestContextRepository_Update(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-3')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-3'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewContextRepository(db)

	nodeID := int64(300)
	ctx := &domain.NarrativeContext{
		SessionID:          sessionID,
		CurrentNodeID:      &nodeID,
		BioAge:             500,
		ChronoAge:          500,
		Tags:               []string{"OldTag"},
		TensionScore:       1.0,
		StepsSinceConflict: 0,
		Metadata:           json.RawMessage(`{"status":"old"}`),
	}

	if err := repo.Create(ctx); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Update the context
	newNodeID := int64(400)
	ctx.CurrentNodeID = &newNodeID
	ctx.BioAge = 600
	ctx.Tags = []string{"NewTag1", "NewTag2", "NewTag3"}
	ctx.TensionScore = 9.9
	ctx.StepsSinceConflict = 10
	ctx.Metadata = json.RawMessage(`{"status":"updated","newField":"value"}`)

	if err := repo.Update(ctx); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify the update
	result, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected context to be found")
	}
	if result.BioAge != 600 {
		t.Errorf("Expected bio_age 600 after update, got %d", result.BioAge)
	}
	if result.TensionScore != 9.9 {
		t.Errorf("Expected tension_score 9.9 after update, got %f", result.TensionScore)
	}
	if len(result.Tags) != 3 {
		t.Errorf("Expected 3 tags after update, got %d", len(result.Tags))
	}
	if result.StepsSinceConflict != 10 {
		t.Errorf("Expected steps_since_conflict 10 after update, got %d", result.StepsSinceConflict)
	}
	if result.CurrentNodeID == nil || *result.CurrentNodeID != 400 {
		t.Error("Expected current_node_id to be 400 after update")
	}
}

func TestContextRepository_Upsert(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-4')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-4'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewContextRepository(db)

	// Test Upsert as Insert
	nodeID := int64(500)
	ctx := &domain.NarrativeContext{
		SessionID:          sessionID,
		CurrentNodeID:      &nodeID,
		BioAge:             1000,
		ChronoAge:          1000,
		Tags:               []string{"UpsertTag"},
		TensionScore:       3.0,
		StepsSinceConflict: 2,
		Metadata:           json.RawMessage(`{"upsert":"insert"}`),
	}

	if err := repo.Upsert(ctx); err != nil {
		t.Fatalf("Upsert (insert) failed: %v", err)
	}

	if ctx.ID == 0 {
		t.Error("Expected context ID to be set after Upsert")
	}

	// Verify the insert
	result, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected context to be found")
	}
	if result.BioAge != 1000 {
		t.Errorf("Expected bio_age 1000, got %d", result.BioAge)
	}

	// Test Upsert as Update
	ctx.BioAge = 2000
	ctx.Tags = []string{"UpsertTag", "UpdatedTag"}
	ctx.TensionScore = 8.0
	ctx.StepsSinceConflict = 99
	ctx.Metadata = json.RawMessage(`{"upsert":"update"}`)

	if err := repo.Upsert(ctx); err != nil {
		t.Fatalf("Upsert (update) failed: %v", err)
	}

	// Verify the update - ID should remain the same
	originalID := ctx.ID

	// Verify the update
	result2, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed after upsert: %v", err)
	}

	if result2 == nil {
		t.Fatal("Expected context to be found after upsert")
	}
	if result2.BioAge != 2000 {
		t.Errorf("Expected bio_age 2000 after upsert, got %d", result2.BioAge)
	}
	if len(result2.Tags) != 2 {
		t.Errorf("Expected 2 tags after upsert, got %d", len(result2.Tags))
	}
	if result2.TensionScore != 8.0 {
		t.Errorf("Expected tension_score 8.0 after upsert, got %f", result2.TensionScore)
	}
	if result2.StepsSinceConflict != 99 {
		t.Errorf("Expected steps_since_conflict 99 after upsert, got %d", result2.StepsSinceConflict)
	}

	// The ID should be the same after upsert update
	if ctx.ID != originalID {
		t.Errorf("Expected ID to remain %d after upsert, got %d", originalID, ctx.ID)
	}
}

func TestContextRepository_Delete(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create sessions
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-5a')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}
	_, err = db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-5b')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID1, sessionID2 int64
	err = db.Get(&sessionID1, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-5a'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 1: %v", err)
	}
	err = db.Get(&sessionID2, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-5b'`)
	if err != nil {
		t.Fatalf("Failed to get session ID 2: %v", err)
	}

	repo := NewContextRepository(db)

	// Create contexts
	ctx1 := &domain.NarrativeContext{
		SessionID: sessionID1,
		BioAge:    1000,
		Tags:      []string{"Tag1"},
	}
	ctx2 := &domain.NarrativeContext{
		SessionID: sessionID2,
		BioAge:    2000,
		Tags:      []string{"Tag2"},
	}

	if err := repo.Create(ctx1); err != nil {
		t.Fatalf("Create ctx1 failed: %v", err)
	}
	if err := repo.Create(ctx2); err != nil {
		t.Fatalf("Create ctx2 failed: %v", err)
	}

	// Verify 2 contexts exist
	result, _ := repo.GetBySessionID(sessionID1)
	if result == nil {
		t.Fatal("Expected ctx1 to exist")
	}
	result2, _ := repo.GetBySessionID(sessionID2)
	if result2 == nil {
		t.Fatal("Expected ctx2 to exist")
	}

	// Delete ctx1
	if err := repo.Delete(sessionID1); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify ctx1 is deleted but ctx2 exists
	result3, err := repo.GetBySessionID(sessionID1)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}
	if result3 != nil {
		t.Error("Expected ctx1 to be deleted")
	}

	result4, err := repo.GetBySessionID(sessionID2)
	if err != nil {
		t.Fatalf("GetBySessionID failed for ctx2: %v", err)
	}
	if result4 == nil {
		t.Error("Expected ctx2 to still exist")
	}

	// Delete ctx2
	if err := repo.Delete(sessionID2); err != nil {
		t.Fatalf("Delete failed for ctx2: %v", err)
	}

	// Verify no contexts remain
	result5, _ := repo.GetBySessionID(sessionID2)
	if result5 != nil {
		t.Error("Expected ctx2 to be deleted")
	}

	// Test deleting non-existent session (should not error)
	if err := repo.Delete(9999); err != nil {
		t.Errorf("Delete of non-existent session should not error, got: %v", err)
	}
}

func TestContextRepository_NullCurrentNodeID(t *testing.T) {
	db := getTestDBContext(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupContextTestTable(t, db)
	defer cleanupContextTestTableDrop(t, db)

	// Create a session
	_, err := db.Exec(`INSERT INTO play_sessions (story_id, session_token) VALUES (1, 'test-token-context-6')`)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	var sessionID int64
	err = db.Get(&sessionID, `SELECT id FROM play_sessions WHERE session_token = 'test-token-context-6'`)
	if err != nil {
		t.Fatalf("Failed to get session ID: %v", err)
	}

	repo := NewContextRepository(db)

	// Create context with nil CurrentNodeID
	ctx := &domain.NarrativeContext{
		SessionID:          sessionID,
		CurrentNodeID:      nil, // explicitly nil
		BioAge:             500,
		ChronoAge:          500,
		Tags:               []string{},
		TensionScore:       0.0,
		StepsSinceConflict: 0,
		Metadata:           json.RawMessage(`{}`),
	}

	err = repo.Create(ctx)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Verify CurrentNodeID is nil
	result, err := repo.GetBySessionID(sessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected context to be found")
	}
	if result.CurrentNodeID != nil {
		t.Error("Expected CurrentNodeID to be nil")
	}
}
