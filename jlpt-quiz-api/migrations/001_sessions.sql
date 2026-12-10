-- Sprint 12: schema for future transactional JLPT session storage.
-- PostgreSQL 14+. No application data is migrated by this script.
BEGIN;
CREATE TABLE IF NOT EXISTS jlpt_quiz_sessions (
 session_id TEXT PRIMARY KEY,
 payload JSONB NOT NULL,
 revision BIGINT NOT NULL DEFAULT 0 CHECK (revision >= 0),
 updated_at TIMESTAMPTZ NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 CONSTRAINT jlpt_session_expiry_order CHECK (expires_at > updated_at),
 CONSTRAINT jlpt_session_payload_object CHECK (jsonb_typeof(payload) = 'object')
);
CREATE INDEX IF NOT EXISTS jlpt_quiz_sessions_expires_at_idx
 ON jlpt_quiz_sessions (expires_at);
COMMIT;
