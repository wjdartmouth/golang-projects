# 🕐 勤怠管理API (Attendance Management API)

労働基準法に準拠した勤怠管理・残業計算・有給休暇管理のGoマイクロサービスです。打刻・月次サマリー・36協定アラートを提供します。

> A Go REST API for Japanese employee attendance management — clock-in/out, daily overtime beyond 8 hours, 有給休暇 (paid leave) tracking, and monthly reporting with labor law alerts.

---

## 特徴 / Features

- ✅ **打刻管理** — 出勤・退勤・休憩開始・終了の打刻API
- ✅ **残業計算** — 1日8時間を超えた実労働を法定外残業として算出
- ✅ **深夜残業** — 22:00〜05:00の深夜割増（1.35倍）を自動計算
- ✅ **有給休暇** — 労基法第39条準拠の付与日数計算・申請・承認ワークフロー
- ✅ **月次サマリー** — 出勤日数・残業時間・賃金概算・労務アラートを一括出力
- ✅ **36協定アラート** — 月45時間超の警告
- ✅ **インタラクティブダッシュボード** — `dashboard.html` は埋め込みサンプルのスタンドアロンデモ
- ✅ **永続化とアクセス管理** — PostgreSQL 対応、役割別のアクセス制御

---

## クイックスタート

```bash
git clone https://github.com/wjdartmouth/golang-projects.git
cd golang-projects/kintai-api
KINTAI_DEMO=1 go run .
# → http://localhost:8084

# ダッシュボードを開く（埋め込みサンプルのモック UI）
open dashboard.html
```

このサービスはポートフォリオ用モノレポ `golang-projects` 内の `kintai-api/` にあります。モジュールパスは `github.com/wjdartmouth/golang-projects/kintai-api` です。

---

## Configuring access and storage

Only the demo starts with sample records. Run `KINTAI_DEMO=1 go run .` for an unauthenticated in-memory demo on loopback. The container demo enables `KINTAI_DEMO_CONTAINER=1` and publishes its port on host loopback. Never enable demo mode with employee data. Startup rejects a demo configured with credentials or a database.

For an authenticated instance, set `KINTAI_TOKENS` to a JSON array of principals. Each needs a unique ID, a role and a unique high-entropy token of at least 32 characters. Include an admin. Use a secret manager, terminate TLS at a trusted reverse proxy and restart after rotating credentials. In this example, run the commands from the repository root in the same shell.

```bash
export ADMIN_TOKEN="$(openssl rand -hex 32)"
export KINTAI_TOKENS="$(printf '[{"id":"ops","role":"admin","token":"%s"}]' "$ADMIN_TOKEN")"
export KINTAI_DB_PASSWORD="$(openssl rand -hex 32)"
docker compose --profile kintai-postgres up -d --build kintai-postgres
curl -fsS -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" -d '{"name":"Example employee"}' \
  http://127.0.0.1:8184/api/v1/employees
```

Keep the database password for the lifetime of the named volume. Compose initializes the schema only on a fresh volume. The Compose profile is for local development and uses a private database network. Use a restricted database user and verified TLS in hosted environments.

| Role | Permissions |
|---|---|
| employee | Read own profile, attendance, reports and leave. Clock in or out using server time and submit own leave requests. |
| manager | Access all employee reports, employee lists and statistics. Record corrections, submit events and decide leave. |
| admin | Manager permissions plus creating and updating employee profiles and pay rates. |

Set the employee principal ID to the ID returned when creating the employee, such as `emp-001`. All API calls use `Authorization: Bearer <token>`. The root and health endpoint are public. A missing or invalid token returns 401. Insufficient access returns 403. The server records the authenticated approver and rejects self-approval. Use separate requests for different calendar years. The leave estimate counts Monday through Friday and does not adjust for public holidays.

### Existing PostgreSQL database

From `kintai-api/`, configure the database URL in your environment and apply the migration before starting the server.

```bash
psql -X -v ON_ERROR_STOP=1 "$KINTAI_DATABASE_URL" -f migrations/001_kintai.sql
go run .
```

An unset `KINTAI_DATABASE_URL` selects temporary memory storage. A configured but unreachable or unmigrated database stops startup. PostgreSQL stores one organization's employee, attendance, department and leave maps in one JSONB row. Writes lock the row and append new clock events to a separate table in the same transaction. HTTP success follows commit. The single row serializes writes and limits throughput as records grow. This design suits small deployments. Back up both tables together.

To test, point `TEST_KINTAI_DATABASE_URL` at a fresh, migrated test database. Run `go test -race -count=1 -run '^TestPostgresLifecycle$' .`. The test creates records and requires an empty state row.

## 労働法準拠内容 / Labor Law Compliance

| 条文 | 内容 | 実装 |
|------|------|------|
| 労基法第32条 | 法定労働時間 8h/日、40h/週 | 日次の 8h 超過分を残業として算出。週 40h は統計 JSON に定数として出す |
| 労基法第34条 | 休憩時間（6h超→45分、8h超→60分） | 自動付与 |
| 労基法第37条 | 残業割増率 1.25倍、深夜 1.35倍 | 給与計算に反映 |
| 労基法第39条 | 年次有給休暇の付与日数 | 勤続年数から自動算出 |
| 36協定目安 | 月45時間 | 月次残業が 45h に近づく／超えるとアラート |

---

## APIエンドポイント

### 従業員管理

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/employees` | 従業員一覧（?department=…） |
| POST | `/api/v1/employees` | 従業員登録 |
| GET | `/api/v1/employees/:id` | 従業員詳細 |
| PUT | `/api/v1/employees/:id` | 従業員情報更新 |

### 打刻

| Method | Path | 説明 |
|--------|------|------|
| POST | `/api/v1/clock` | 出勤・退勤・休憩打刻 |

**リクエスト例:**
```json
{
  "employee_id": "emp-001",
  "type": "clock_in",
  "location": "office",
  "note": "在宅勤務"
}
```

`type` は `clock_in` / `clock_out` / `break_start` / `break_end`

### 勤怠

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/attendance?employee_id=&month=` | 月次勤怠一覧 |
| GET | `/api/v1/attendance?employee_id=&date=` | 日次勤怠 |
| PUT | `/api/v1/attendance/:empID/:date` | 勤怠修正（申請対応） |

### 有給休暇

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/leave?employee_id=` | 有給申請一覧 |
| POST | `/api/v1/leave` | 有給申請 |
| POST | `/api/v1/leave/:id/approve` | 承認・却下 |
| GET | `/api/v1/leave/balance?employee_id=` | 有給残高照会 |

**有給申請リクエスト:**
```json
{
  "employee_id": "emp-003",
  "type": "有給休暇",
  "start_date": "2026-06-02",
  "end_date": "2026-06-04",
  "days": 3,
  "reason": "夏季休暇"
}
```

**承認リクエスト:**
```json
{
  "action": "approve",
  "approved_by": "emp-002"
}
```

`action` には `approve` または `reject` を指定します。処理済みの申請には HTTP 409 を返し、有給残高は変更しません。

### レポート

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/reports/monthly?employee_id=&month=` | 月次勤怠サマリー |
| GET | `/api/v1/reports/overtime?employee_id=&month=` | 残業明細 |
| GET | `/api/v1/stats` | 全社統計 |

---

## 月次サマリーレスポンス例

```json
{
  "employee_id": "emp-001",
  "employee_name": "田中 太郎",
  "year": 2026,
  "month": 5,
  "work_days": 18,
  "scheduled_days": 20,
  "absent_days": 0,
  "leave_days": 1,
  "total_work_minutes": 2340,
  "legal_work_minutes": 1920,
  "overtime_minutes": 420,
  "late_night_minutes": 90,
  "base_wage": 80000,
  "overtime_pay": 4375,
  "total_wage": 84375,
  "alerts": [
    "⚡ 月間残業7.0h"
  ]
}
```

---

## 有給付与日数（労基法第39条）

| 勤続年数 | 付与日数 |
|----------|---------|
| 6ヶ月 | 10日 |
| 1年6ヶ月 | 11日 |
| 2年6ヶ月 | 12日 |
| 3年6ヶ月 | 14日 |
| 4年6ヶ月 | 16日 |
| 5年6ヶ月 | 18日 |
| 6年6ヶ月以上 | 20日 |

---

## アーキテクチャ / Architecture

```
kintai-api/
├── main.go         # HTTPサーバー・ビジネスロジック・シードデータ
├── dashboard.html  # スタンドアロン管理ダッシュボード
├── server.go       # 認証・認可とルーティング
├── storage.go      # メモリ・PostgreSQL
├── migrations/     # スキーマ
├── go.mod
└── Dockerfile      # scratch ベース
```

### データフロー

```
打刻 POST /clock
    ↓
ClockRecord 保存
    ↓
AttendanceRecord 更新（computeAttendance）
    ├── 実労働時間 = 総時間 - 休憩
    ├── 残業時間  = max(0, 実労働 - 480分)
    └── 深夜時間  = 22:00〜05:00 の重複分

月次レポート GET /reports/monthly
    ↓
buildMonthlySummary
    ├── 勤怠集計（日別ループ）
    ├── 賃金計算（基本 + 残業1.25倍 + 深夜0.35倍加算）
    └── アラート生成（36協定・有給未取得・欠勤）
```

### 同時実行安全性
```go
type Store struct {
    mu sync.RWMutex
    // ... すべてのMapをRWMutexで保護
}
// 読み取り: RLock / RUnlock
// 書き込み: Lock / Unlock
```

---

リッスンポートはコード上 `:8084` に固定されています。Docker で動かす場合はコンテナの `TZ=Asia/Tokyo` を設定すると日付計算が日本時間になります。

---

## Docker

```bash
docker build -f Dockerfile -t kintai-api ..
docker run -p 127.0.0.1:8084:8084 -e KINTAI_DEMO=1 -e KINTAI_DEMO_CONTAINER=1 -e TZ=Asia/Tokyo kintai-api
```

---

## ライセンス

MIT License © 2026 — see [LICENSE](../LICENSE)

