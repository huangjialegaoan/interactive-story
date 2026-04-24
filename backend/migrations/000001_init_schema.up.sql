CREATE TABLE IF NOT EXISTS stories (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    cover_image_url VARCHAR(1024) DEFAULT '',
    status      ENUM('draft', 'generating', 'published', 'archived') DEFAULT 'draft',
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS story_nodes (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id    BIGINT UNSIGNED NOT NULL,
    node_key    VARCHAR(64) NOT NULL,
    narrative   TEXT,
    image_url   VARCHAR(1024) DEFAULT '',
    image_prompt TEXT,
    is_root     TINYINT(1) DEFAULT 0,
    position_x  INT DEFAULT 0,
    position_y  INT DEFAULT 0,
    metadata    JSON,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_story_node (story_id, node_key),
    FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE CASCADE,
    INDEX idx_story_root (story_id, is_root)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS story_choices (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id        BIGINT UNSIGNED NOT NULL,
    from_node_id    BIGINT UNSIGNED NOT NULL,
    to_node_id      BIGINT UNSIGNED NOT NULL,
    choice_text     VARCHAR(512) NOT NULL,
    sort_order      INT DEFAULT 0,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE CASCADE,
    FOREIGN KEY (from_node_id) REFERENCES story_nodes(id) ON DELETE CASCADE,
    FOREIGN KEY (to_node_id) REFERENCES story_nodes(id) ON DELETE CASCADE,
    INDEX idx_from_node (from_node_id),
    INDEX idx_story (story_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS play_sessions (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id        BIGINT UNSIGNED NOT NULL,
    session_token   VARCHAR(64) NOT NULL,
    current_node_id BIGINT UNSIGNED,
    path_history    JSON,
    started_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at    TIMESTAMP NULL,
    FOREIGN KEY (story_id) REFERENCES stories(id),
    FOREIGN KEY (current_node_id) REFERENCES story_nodes(id),
    INDEX idx_session_token (session_token),
    INDEX idx_story (story_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS generation_jobs (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id    BIGINT UNSIGNED NOT NULL,
    node_id     BIGINT UNSIGNED,
    job_type    ENUM('text', 'image', 'full_node') NOT NULL,
    status      ENUM('pending', 'running', 'completed', 'failed') DEFAULT 'pending',
    prompt      TEXT,
    result      JSON,
    error_msg   TEXT,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at  TIMESTAMP NULL,
    finished_at TIMESTAMP NULL,
    FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE CASCADE,
    FOREIGN KEY (node_id) REFERENCES story_nodes(id) ON DELETE SET NULL,
    INDEX idx_status (status),
    INDEX idx_story (story_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
