package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "time"
)

// ErrSessionConflict indicates that another writer advanced the session.
var ErrSessionConflict = errors.New("JLPT session revision conflict")

// PostgresSessionRepository is an opt-in SQL adapter. It does not change
// the existing in-memory HTTP handlers until the migration is complete.
type PostgresSessionRepository struct { DB *sql.DB }

type StoredQuizSession struct {
 Session QuizSession
 Revision int64
}

// Load returns an unexpired session and its revision for optimistic updates.
// Missing or expired sessions return sql.ErrNoRows.
func (r PostgresSessionRepository) Load(ctx context.Context,id string)(StoredQuizSession,error){
 var raw []byte
 var revision int64
 err:=r.DB.QueryRowContext(ctx,`SELECT payload, revision FROM jlpt_quiz_sessions
 WHERE session_id=$1 AND expires_at > now()`,id).Scan(&raw,&revision)
 if err!=nil {return StoredQuizSession{},err}
 var sess QuizSession
 if err:=json.Unmarshal(raw,&sess);err!=nil {return StoredQuizSession{},fmt.Errorf("decode stored quiz session: %w",err)}
 if sess.ID!=id {return StoredQuizSession{},fmt.Errorf("stored session ID mismatch")}
 return StoredQuizSession{Session:sess,Revision:revision},nil
}

// Insert creates a session without replacing an existing row.
func (r PostgresSessionRepository) Insert(ctx context.Context,sess *QuizSession)error{
 if sess==nil||sess.ID=="" {return fmt.Errorf("session ID is required")}
 raw,err:=json.Marshal(sess)
 if err!=nil {return err}
 result,err:=r.DB.ExecContext(ctx,`INSERT INTO jlpt_quiz_sessions
 (session_id,payload,revision,updated_at,expires_at)
 VALUES ($1,$2::jsonb,0,$3,$4) ON CONFLICT (session_id) DO NOTHING`,
 sess.ID,string(raw),sess.UpdatedAt,sess.UpdatedAt.Add(sessionTTL))
 if err!=nil {return err}
 n,err:=result.RowsAffected()
 if err!=nil {return err}
 if n!=1 {return ErrSessionConflict}
 return nil
}

// UpdateCAS persists an answer only if the expected revision still matches.
// An expired, deleted or concurrently modified session returns ErrSessionConflict.
func (r PostgresSessionRepository) UpdateCAS(ctx context.Context,sess *QuizSession,expectedRevision int64)(int64,error){
 if sess==nil||sess.ID==""||expectedRevision<0 {return 0,fmt.Errorf("invalid session update")}
 raw,err:=json.Marshal(sess)
 if err!=nil {return 0,err}
 var next int64
 err=r.DB.QueryRowContext(ctx,`UPDATE jlpt_quiz_sessions
 SET payload=$3::jsonb,revision=revision+1,updated_at=$4,expires_at=$5
 WHERE session_id=$1 AND revision=$2 AND expires_at>now()
 RETURNING revision`,sess.ID,expectedRevision,string(raw),
 sess.UpdatedAt,sess.UpdatedAt.Add(sessionTTL)).Scan(&next)
 if errors.Is(err,sql.ErrNoRows) {return 0,ErrSessionConflict}
 if err!=nil {return 0,err}
 return next,nil
}

// DeleteExpired removes sessions past their inactivity deadline.
func (r PostgresSessionRepository) DeleteExpired(ctx context.Context)(int64,error){
 result,err:=r.DB.ExecContext(ctx,`DELETE FROM jlpt_quiz_sessions WHERE expires_at <= $1`,time.Now())
 if err!=nil {return 0,err}
 return result.RowsAffected()
}
