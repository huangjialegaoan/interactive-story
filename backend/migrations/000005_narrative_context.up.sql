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
    FOREIGN KEY (session_id) REFERENCES play_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (current_node_id) REFERENCES story_nodes(id) ON DELETE SET NULL,
    UNIQUE KEY uk_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
