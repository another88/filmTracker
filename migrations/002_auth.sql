-- StreamWait: Authentication schema

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS google_id VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS avatar_url VARCHAR(500) DEFAULT '',
    ADD COLUMN IF NOT EXISTS auth_provider VARCHAR(20) DEFAULT 'local';

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id) WHERE google_id != '';

CREATE TABLE IF NOT EXISTS sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
