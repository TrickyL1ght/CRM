CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(64) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    session_hash TEXT UNIQUE,
    session_expires_at TIMESTAMPTZ,
    has_admin_rule BOOL NOT NULL DEFAULT FALSE
);
