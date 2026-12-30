BEGIN;
-- One organization per deployment. Lock the state row for writes so that
-- an approval, its attendance changes and its debit commit together.
CREATE TABLE IF NOT EXISTS kintai_state (
    id smallint PRIMARY KEY CHECK (id = 1),
    payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO kintai_state (id,payload) VALUES (1,'{}') ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS kintai_clock_events (
    id text PRIMARY KEY,
    employee_id text NOT NULL,
    occurred_at timestamptz NOT NULL,
    event jsonb NOT NULL
);
CREATE INDEX IF NOT EXISTS kintai_event_time ON kintai_clock_events(employee_id,occurred_at);
COMMIT;
