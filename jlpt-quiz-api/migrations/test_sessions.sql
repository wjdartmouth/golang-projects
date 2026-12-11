-- Run against a disposable PostgreSQL database after 001_sessions.sql.
-- Transaction rollback guarantees that fixture rows are never retained.
BEGIN;
DO $$
DECLARE n bigint; r bigint;
BEGIN
 INSERT INTO jlpt_quiz_sessions(session_id,payload,revision,updated_at,expires_at)
 VALUES ('__jlpt_sql_test__','{"id":"__jlpt_sql_test__"}',0,now(),now()+interval '24 hours');
 SELECT count(*) INTO n FROM jlpt_quiz_sessions WHERE session_id='__jlpt_sql_test__' AND expires_at>now();
 IF n<>1 THEN RAISE EXCEPTION 'insert/read failed'; END IF;
 UPDATE jlpt_quiz_sessions SET revision=revision+1
 WHERE session_id='__jlpt_sql_test__' AND revision=0 AND expires_at>now()
 RETURNING revision INTO r;
 IF r<>1 THEN RAISE EXCEPTION 'first CAS update failed'; END IF;
 UPDATE jlpt_quiz_sessions SET revision=revision+1
 WHERE session_id='__jlpt_sql_test__' AND revision=0 AND expires_at>now();
 IF FOUND THEN RAISE EXCEPTION 'stale CAS unexpectedly succeeded'; END IF;
 UPDATE jlpt_quiz_sessions SET updated_at=now()-interval '2 hours', expires_at=now()-interval '1 hour'
 WHERE session_id='__jlpt_sql_test__';
 UPDATE jlpt_quiz_sessions SET revision=revision+1
 WHERE session_id='__jlpt_sql_test__' AND revision=1 AND expires_at>now();
 IF FOUND THEN RAISE EXCEPTION 'expired CAS unexpectedly succeeded'; END IF;
 DELETE FROM jlpt_quiz_sessions WHERE expires_at<=now() AND session_id='__jlpt_sql_test__';
 IF NOT FOUND THEN RAISE EXCEPTION 'expiry cleanup failed'; END IF;
END $$;
ROLLBACK;
