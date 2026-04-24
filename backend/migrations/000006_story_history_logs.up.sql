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
