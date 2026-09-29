CREATE TABLE IF NOT EXISTS users_ignored_priorities(
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE,
    priority INT NOT NULL,
    PRIMARY KEY (user_id, priority),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);