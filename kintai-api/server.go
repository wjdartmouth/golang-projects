package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/wjdartmouth/golang-projects/httpkit"
)

type principal struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}
type identityKey struct{}

func actor(r *http.Request) principal {
	p, _ := r.Context().Value(identityKey{}).(principal)
	return p
}

type credential struct {
	principal
	digest [32]byte
}
type credentials []credential

func parseCredentials(config string) (credentials, error) {
	var rows []struct {
		principal
		Token string `json:"token"`
	}
	invalid := errors.New("KINTAI_TOKENS requires unique IDs and tokens (32+ characters), valid roles and an admin")
	if json.Unmarshal([]byte(config), &rows) != nil {
		return nil, invalid
	}
	ids := map[string]bool{}
	tokens := map[[32]byte]bool{}
	var result credentials
	admin := false
	for _, row := range rows {
		hash := sha256.Sum256([]byte(row.Token))
		if row.ID == "" || strings.TrimSpace(row.ID) != row.ID || ids[row.ID] || tokens[hash] || len(row.Token) < 32 || strings.ContainsAny(row.Token, " \t\r\n") {
			return nil, invalid
		}
		switch row.Role {
		case "employee", "manager":
		case "admin":
			admin = true
		default:
			return nil, invalid
		}
		ids[row.ID] = true
		tokens[hash] = true
		result = append(result, credential{row.principal, hash})
	}
	if !admin {
		return nil, invalid
	}
	return result, nil
}

func (keys credentials) authenticate(r *http.Request) (principal, bool) {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(r.Header.Values("Authorization")) != 1 || len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return principal{}, false
	}
	hash := sha256.Sum256([]byte(fields[1]))
	var p principal
	for _, key := range keys {
		if subtle.ConstantTimeCompare(hash[:], key.digest[:]) == 1 {
			p = key.principal
		}
	}
	return p, p.ID != ""
}

type endpoint func(*Store, http.ResponseWriter, *http.Request)
type api struct {
	backend *backend
	keys    credentials
	demo    bool
}

func (a api) handler() http.Handler {
	mux := http.NewServeMux()
	// Declare access at registration. Employees can only see their own records.
	route := func(pattern, minRole string, h endpoint) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			p, ok := a.keys.authenticate(r)
			if a.demo {
				p = principal{"demo", "admin"}
				ok = true
			}
			if !ok {
				w.Header().Set("WWW-Authenticate", "Bearer")
				httpkit.Error(w, 401, "unauthorized", "Valid bearer token required")
				return
			}
			if p.Role != "admin" && minRole != "employee" && p.Role != minRole {
				forbidden(w)
				return
			}
			q := r.URL.Query()
			if p.Role == "employee" {
				if id := r.PathValue("employee"); id != "" && id != p.ID {
					forbidden(w)
					return
				}
				if id := q.Get("employee_id"); id != "" && id != p.ID {
					forbidden(w)
					return
				}
				q.Set("employee_id", p.ID)
				r.URL.RawQuery = q.Encode()
			}
			if date := q.Get("date"); date != "" {
				if _, err := parseDateParam(date); err != nil {
					httpkit.Error(w, 400, "invalid_date", "Use YYYY-MM-DD")
					return
				}
			}
			if month := q.Get("month"); month != "" {
				if _, err := time.Parse("2006-01", month); err != nil {
					httpkit.Error(w, 400, "invalid_month", "Use YYYY-MM")
					return
				}
			}
			r = r.WithContext(context.WithValue(r.Context(), identityKey{}, p))
			res := &response{header: make(http.Header), status: 200}
			write := r.Method != "GET" && r.Method != "HEAD"
			err := a.backend.execute(r.Context(), write, func(s *Store) { h(s, res, r) }, res)
			if err != nil {
				slog.Error("storage operation failed", "route", pattern)
				httpkit.Error(w, 503, "storage_unavailable", "Storage unavailable")
				return
			}
			res.send(w)
		})
	}
	route("GET /api/v1/employees", "manager", (*Store).listEmployees)
	route("POST /api/v1/employees", "admin", (*Store).createEmployee)
	employee := func(s *Store, w http.ResponseWriter, r *http.Request) {
		s.handleEmployee(w, r, r.PathValue("employee"))
	}
	route("GET /api/v1/employees/{employee}", "employee", employee)
	for _, method := range []string{"PUT", "PATCH"} {
		route(method+" /api/v1/employees/{employee}", "admin", employee)
		route(method+" /api/v1/attendance/{employee}/{date}", "manager", func(s *Store, w http.ResponseWriter, r *http.Request) {
			s.handleAttendanceUpdate(w, r, r.PathValue("employee"), r.PathValue("date"))
		})
	}
	route("POST /api/v1/clock", "employee", (*Store).handleClock)
	route("GET /api/v1/attendance", "employee", (*Store).handleAttendance)
	route("GET /api/v1/leave", "employee", (*Store).listLeaveRequests)
	route("POST /api/v1/leave", "employee", (*Store).createLeaveRequest)
	route("GET /api/v1/leave/balance", "employee", (*Store).handleLeaveBalance)
	route("POST /api/v1/leave/{id}/approve", "manager", func(s *Store, w http.ResponseWriter, r *http.Request) { s.handleLeaveApprove(w, r, r.PathValue("id")) })
	route("GET /api/v1/reports/monthly", "employee", (*Store).handleMonthlySummary)
	route("GET /api/v1/reports/overtime", "employee", (*Store).handleOvertimeReport)
	route("GET /api/v1/stats", "manager", (*Store).handleStats)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if a.backend.pool != nil {
			ctx, cancel := context.WithTimeout(r.Context(), time.Second)
			defer cancel()
			if a.backend.pool.PingContext(ctx) != nil {
				httpkit.Error(w, 503, "storage_unavailable", "Storage unavailable")
				return
			}
		}
		writeJSON(w, 200, map[string]string{"status": "ok", "service": "勤怠管理API"})
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"service": "勤怠管理API", "docs": "kintai-api/README.md"})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		// ServeMux's default 404 and 405 are plain text.
		if _, pattern := mux.Handler(r); pattern == "" {
			for _, method := range []string{"GET", "POST", "PUT", "PATCH"} {
				probe := r.Clone(r.Context())
				probe.Method = method
				if _, pattern := mux.Handler(probe); pattern != "" {
					httpkit.Error(w, 405, "method_not_allowed", "Method not allowed")
					return
				}
			}
			httpkit.Error(w, 404, "not_found", "Endpoint not found")
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func forbidden(w http.ResponseWriter) { httpkit.Error(w, 403, "forbidden", "Insufficient permissions") }

func run() error {
	dsn := os.Getenv("KINTAI_DATABASE_URL")
	raw := os.Getenv("KINTAI_TOKENS")
	a := api{demo: os.Getenv("KINTAI_DEMO") == "1"}
	if a.demo {
		if dsn != "" || raw != "" {
			return errors.New("demo mode cannot use a database or credentials")
		}
		slog.Warn("demo mode enabled; use only on an isolated development machine")
	} else {
		keys, err := parseCredentials(raw)
		if err != nil {
			return err
		}
		a.keys = keys
	}
	if dsn != "" {
		b, err := openPostgres(dsn)
		if err != nil {
			return err
		}
		defer b.pool.Close()
		a.backend = b
	} else {
		a.backend = &backend{memory: newStore()}
		if a.demo {
			a.backend.memory.seedData()
		}
		slog.Warn("in-memory storage; changes will be lost on restart")
	}
	addr := ":8084"
	if a.demo && os.Getenv("KINTAI_DEMO_CONTAINER") != "1" {
		addr = "127.0.0.1:8084"
	}
	return httpkit.Serve(addr, a.handler())
}
func main() {
	httpkit.ConfigureLogging("kintai-api")
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
