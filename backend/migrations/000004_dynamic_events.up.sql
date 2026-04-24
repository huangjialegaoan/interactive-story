CREATE TABLE IF NOT EXISTS dynamic_events (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id        BIGINT UNSIGNED NOT NULL,
    event_type      VARCHAR(64) NOT NULL,
    trigger_tags    JSONB NOT NULL DEFAULT '[]',
    weight          FLOAT NOT NULL DEFAULT 1.0,
    narrative_template TEXT,
    is_optional     BOOLEAN NOT NULL DEFAULT FALSE,
    is_mandatory     BOOLEAN NOT NULL DEFAULT FALSE,
    result_tags     JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE CASCADE,
    INDEX idx_story_type (story_id, event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
