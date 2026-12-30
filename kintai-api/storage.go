package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

// A request operates on one consistent view. Clock events are append-only
// and never have to be reloaded to calculate attendance.
type state struct {
	Employees   map[string]*Employee         `json:"employees"`
	Attendance  map[string]*AttendanceRecord `json:"attendance"`
	Requests    map[string]*LeaveRequest     `json:"requests"`
	Balances    map[string]*LeaveBalance     `json:"balances"`
	Departments map[string]*Department       `json:"departments"`
}

func (s *Store) state() state {
	return state{s.employees, s.attendance, s.leaveRequests, s.leaveBalances, s.departments}
}

type backend struct {
	pool   *sql.DB
	memory *Store
	gate   sync.RWMutex
}

func openPostgres(dsn string) (*backend, error) {
	pool, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL configuration")
	}
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(4)
	pool.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var ready bool
	err = pool.QueryRowContext(ctx, "SELECT to_regclass('kintai_clock_events') IS NOT NULL FROM kintai_state WHERE id=1").Scan(&ready)
	if err != nil || !ready {
		pool.Close()
		return nil, errors.New("Kintai database unavailable or missing migrations/001_kintai.sql")
	}
	return &backend{pool: pool}, nil
}

// Keep the HTTP success response private until the transaction commits.
type response struct {
	header http.Header
	status int
	bytes.Buffer
}

func (r *response) Header() http.Header  { return r.header }
func (r *response) WriteHeader(code int) { r.status = code }
func (r *response) send(w http.ResponseWriter) {
	for k, v := range r.header {
		w.Header()[k] = v
	}
	w.WriteHeader(r.status)
	w.Write(r.Bytes())
}

func (b *backend) execute(ctx context.Context, write bool, fn func(*Store), res *response) error {
	if b.pool == nil {
		// Protect the entire handler including serialization of pointer fields.
		if write {
			b.gate.Lock()
			defer b.gate.Unlock()
		} else {
			b.gate.RLock()
			defer b.gate.RUnlock()
		}
		fn(b.memory)
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tx, err := b.pool.BeginTx(ctx, &sql.TxOptions{ReadOnly: !write})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := "SELECT payload FROM kintai_state WHERE id=1"
	if write {
		query += " FOR UPDATE"
	}
	var raw []byte
	if err := tx.QueryRowContext(ctx, query).Scan(&raw); err != nil {
		return err
	}
	s := newStore()
	data := s.state()
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	s.employees, s.attendance, s.leaveRequests, s.leaveBalances, s.departments = data.Employees, data.Attendance, data.Requests, data.Balances, data.Departments
	if s.employees == nil || s.attendance == nil || s.leaveRequests == nil || s.leaveBalances == nil || s.departments == nil {
		return errors.New("invalid state")
	}
	fn(s)
	if res.status >= 400 {
		return nil
	}
	if write {
		payload, err := json.Marshal(s.state())
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE kintai_state SET payload=$1,updated_at=now() WHERE id=1", string(payload)); err != nil {
			return err
		}
		for _, event := range s.clockRecords {
			raw, err := json.Marshal(event)
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO kintai_clock_events(id,employee_id,occurred_at,event) VALUES($1,$2,$3,$4)", event.ID, event.EmployeeID, event.Timestamp, string(raw)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
