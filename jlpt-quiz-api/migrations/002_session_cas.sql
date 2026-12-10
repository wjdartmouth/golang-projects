-- Example compare-and-swap statement for atomic answer progression.
-- Bind $1=session_id, $2=expected_revision, $3=next JSONB payload,
-- $4=updated_at, $5=expires_at. Exactly one returned row means success.
-- Run within a transaction where additional writes are needed.
UPDATE jlpt_quiz_sessions
SET payload = $3::jsonb, revision = revision + 1,
    updated_at = $4::timestamptz, expires_at = $5::timestamptz
WHERE session_id = $1 AND revision = $2
  AND expires_at > now()
RETURNING revision;
