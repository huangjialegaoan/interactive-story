package repository

import (
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"interactive-story/internal/domain"
)

// Test database connection
func getTestDB(t *testing.T) *sqlx.DB {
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

func setupTestTable(t *testing.T, db *sqlx.DB) {
	// Create the dynamic_events table if it doesn't exist
	schema := `
	CREATE TABLE IF NOT EXISTS dynamic_events (
		id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		story_id        BIGINT UNSIGNED NOT NULL,
		event_type      VARCHAR(64) NOT NULL,
		trigger_tags    TEXT NOT NULL,
		weight          FLOAT NOT NULL DEFAULT 1.0,
		narrative_template TEXT,
		is_optional     BOOLEAN NOT NULL DEFAULT FALSE,
		is_mandatory    BOOLEAN NOT NULL DEFAULT FALSE,
		result_tags     TEXT NOT NULL,
		created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_story_type (story_id, event_type)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err := db.Exec(schema)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}
}

func cleanupTestTable(t *testing.T, db *sqlx.DB) {
	_, _ = db.Exec("DELETE FROM dynamic_events")
}

func cleanupTestTableDrop(t *testing.T, db *sqlx.DB) {
	db.Exec("DROP TABLE IF EXISTS dynamic_events")
}

func TestDynamicEventRepository_Create(t *testing.T) {
	db := getTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupTestTable(t, db)
	defer cleanupTestTableDrop(t, db)

	repo := NewDynamicEventRepository(db)

	event := &domain.DynamicEvent{
		StoryID:     1,
		EventType:   "death",
		TriggerTags: []string{"Gambling_Addiction", "Debt"},
		Weight:      0.5,
		NarrativeTemplate: "You succumb to your gambling debts.",
		IsOptional:  false,
		IsMandatory: true,
		ResultTags: domain.TagEffect{
			Add:    []string{"病态赌徒"},
			Remove: []string{"赌徒"},
		},
	}

	err := repo.Create(event)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if event.ID == 0 {
		t.Error("Expected event ID to be set after Create")
	}

	// Verify by reading
	events, err := repo.GetByStoryID(1)
	if err != nil {
		t.Fatalf("GetByStoryID failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	e := events[0]
	if e.EventType != "death" {
		t.Errorf("Expected event type 'death', got '%s'", e.EventType)
	}
	if len(e.TriggerTags) != 2 {
		t.Errorf("Expected 2 trigger tags, got %d", len(e.TriggerTags))
	}
	if e.Weight != 0.5 {
		t.Errorf("Expected weight 0.5, got %f", e.Weight)
	}
	if !e.IsMandatory {
		t.Error("Expected IsMandatory to be true")
	}
	if e.ResultTags.Add[0] != "病态赌徒" {
		t.Errorf("Expected result tag add '病态赌徒', got '%s'", e.ResultTags.Add[0])
	}
}

func TestDynamicEventRepository_GetByStoryID(t *testing.T) {
	db := getTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupTestTable(t, db)
	defer cleanupTestTableDrop(t, db)

	repo := NewDynamicEventRepository(db)

	// Create multiple events for different stories
	events := []*domain.DynamicEvent{
		{
			StoryID:     1,
			EventType:   "death",
			TriggerTags: []string{"Tag1"},
			Weight:      1.0,
			IsOptional:  false,
			IsMandatory: true,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
		{
			StoryID:     1,
			EventType:   "financial",
			TriggerTags: []string{"Tag2"},
			Weight:      2.0,
			IsOptional:  true,
			IsMandatory: false,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
		{
			StoryID:     2,
			EventType:   "death",
			TriggerTags: []string{"Tag3"},
			Weight:      3.0,
			IsOptional:  true,
			IsMandatory: false,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
	}

	for _, e := range events {
		if err := repo.Create(e); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Test GetByStoryID for story 1
	result, err := repo.GetByStoryID(1)
	if err != nil {
		t.Fatalf("GetByStoryID failed: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 events for story 1, got %d", len(result))
	}

	// Test GetByStoryID for story 2
	result2, err := repo.GetByStoryID(2)
	if err != nil {
		t.Fatalf("GetByStoryID failed: %v", err)
	}

	if len(result2) != 1 {
		t.Errorf("Expected 1 event for story 2, got %d", len(result2))
	}

	// Test GetByStoryID for non-existent story
	result3, err := repo.GetByStoryID(999)
	if err != nil {
		t.Fatalf("GetByStoryID failed for non-existent story: %v", err)
	}

	if len(result3) != 0 {
		t.Errorf("Expected 0 events for story 999, got %d", len(result3))
	}
}

func TestDynamicEventRepository_GetByType(t *testing.T) {
	db := getTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupTestTable(t, db)
	defer cleanupTestTableDrop(t, db)

	repo := NewDynamicEventRepository(db)

	// Create multiple events with same/different types
	events := []*domain.DynamicEvent{
		{
			StoryID:     1,
			EventType:   "death",
			TriggerTags: []string{"Tag1"},
			Weight:      1.0,
			IsOptional:  false,
			IsMandatory: true,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
		{
			StoryID:     1,
			EventType:   "death",
			TriggerTags: []string{"Tag2"},
			Weight:      2.0,
			IsOptional:  true,
			IsMandatory: false,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
		{
			StoryID:     1,
			EventType:   "financial",
			TriggerTags: []string{"Tag3"},
			Weight:      3.0,
			IsOptional:  true,
			IsMandatory: false,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
	}

	for _, e := range events {
		if err := repo.Create(e); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Test GetByType for story 1, type "death"
	result, err := repo.GetByType(1, "death")
	if err != nil {
		t.Fatalf("GetByType failed: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 death events for story 1, got %d", len(result))
	}

	// Test GetByType for story 1, type "financial"
	result2, err := repo.GetByType(1, "financial")
	if err != nil {
		t.Fatalf("GetByType failed: %v", err)
	}

	if len(result2) != 1 {
		t.Errorf("Expected 1 financial event for story 1, got %d", len(result2))
	}

	// Test GetByType for non-existent type
	result3, err := repo.GetByType(1, "nonexistent")
	if err != nil {
		t.Fatalf("GetByType failed for non-existent type: %v", err)
	}

	if len(result3) != 0 {
		t.Errorf("Expected 0 events for non-existent type, got %d", len(result3))
	}
}

func TestDynamicEventRepository_Update(t *testing.T) {
	db := getTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupTestTable(t, db)
	defer cleanupTestTableDrop(t, db)

	repo := NewDynamicEventRepository(db)

	// Create an event
	event := &domain.DynamicEvent{
		StoryID:           1,
		EventType:         "death",
		TriggerTags:       []string{"OldTag"},
		Weight:            1.0,
		NarrativeTemplate: "Old narrative",
		IsOptional:        false,
		IsMandatory:       true,
		ResultTags: domain.TagEffect{
			Add:    []string{"OldAdd"},
			Remove: []string{"OldRemove"},
		},
	}

	if err := repo.Create(event); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Update the event
	event.TriggerTags = []string{"NewTag1", "NewTag2"}
	event.Weight = 99.9
	event.NarrativeTemplate = "Updated narrative"
	event.IsOptional = true
	event.IsMandatory = false
	event.ResultTags = domain.TagEffect{
		Add:    []string{"NewAdd"},
		Remove: []string{"NewRemove"},
	}

	if err := repo.Update(event); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify the update
	events, err := repo.GetByStoryID(1)
	if err != nil {
		t.Fatalf("GetByStoryID failed: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	e := events[0]
	if len(e.TriggerTags) != 2 {
		t.Errorf("Expected 2 trigger tags after update, got %d", len(e.TriggerTags))
	}
	if e.Weight != 99.9 {
		t.Errorf("Expected weight 99.9 after update, got %f", e.Weight)
	}
	if e.NarrativeTemplate != "Updated narrative" {
		t.Errorf("Expected narrative 'Updated narrative', got '%s'", e.NarrativeTemplate)
	}
	if !e.IsOptional {
		t.Error("Expected IsOptional to be true after update")
	}
	if e.IsMandatory {
		t.Error("Expected IsMandatory to be false after update")
	}
	if e.ResultTags.Add[0] != "NewAdd" {
		t.Errorf("Expected result tag add 'NewAdd', got '%s'", e.ResultTags.Add[0])
	}
}

func TestDynamicEventRepository_Delete(t *testing.T) {
	db := getTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	setupTestTable(t, db)
	defer cleanupTestTableDrop(t, db)

	repo := NewDynamicEventRepository(db)

	// Create multiple events
	events := []*domain.DynamicEvent{
		{
			StoryID:     1,
			EventType:   "death",
			TriggerTags: []string{"Tag1"},
			Weight:      1.0,
			IsOptional:  false,
			IsMandatory: true,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
		{
			StoryID:     1,
			EventType:   "financial",
			TriggerTags: []string{"Tag2"},
			Weight:      2.0,
			IsOptional:  true,
			IsMandatory: false,
			ResultTags:  domain.TagEffect{Add: []string{}, Remove: []string{}},
		},
	}

	for _, e := range events {
		if err := repo.Create(e); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Verify 2 events exist
	result, _ := repo.GetByStoryID(1)
	if len(result) != 2 {
		t.Fatalf("Expected 2 events before delete, got %d", len(result))
	}

	// Delete the first event
	if err := repo.Delete(events[0].ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify 1 event remains
	result2, err := repo.GetByStoryID(1)
	if err != nil {
		t.Fatalf("GetByStoryID failed: %v", err)
	}

	if len(result2) != 1 {
		t.Errorf("Expected 1 event after delete, got %d", len(result2))
	}

	// Verify the correct event was deleted (death event should be gone)
	for _, e := range result2 {
		if e.EventType == "death" {
			t.Error("Expected death event to be deleted")
		}
	}

	// Delete the remaining event
	if err := repo.Delete(events[1].ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify no events remain
	result3, _ := repo.GetByStoryID(1)
	if len(result3) != 0 {
		t.Errorf("Expected 0 events after deleting all, got %d", len(result3))
	}

	// Test deleting non-existent event (should not error)
	if err := repo.Delete(9999); err != nil {
		t.Errorf("Delete of non-existent event should not error, got: %v", err)
	}
}
