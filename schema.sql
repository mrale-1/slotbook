CREATE TABLE IF NOT EXISTS users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    phone text NOT NULL UNIQUE,
    first_name text NOT NULL,
    last_name text NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    expires_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS calendars (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id bigint NOT NULL UNIQUE REFERENCES users,
    slug text NOT NULL UNIQUE DEFAULT gen_random_uuid()::text,
    business text NOT NULL DEFAULT '',
    capacity integer NOT NULL DEFAULT 1 CHECK (capacity BETWEEN 1 AND 100),
    hours jsonb NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS bookings (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    calendar_id bigint NOT NULL REFERENCES calendars,
    client_id bigint NOT NULL REFERENCES users,
    starts_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    cancelled_at timestamptz
);

CREATE UNIQUE INDEX IF NOT EXISTS active_visit
    ON bookings (calendar_id, starts_at, client_id) WHERE cancelled_at IS NULL;
CREATE INDEX IF NOT EXISTS client_visits ON bookings (client_id, starts_at);

CREATE TABLE IF NOT EXISTS outbox (
    booking_id bigint PRIMARY KEY REFERENCES bookings,
    attempts integer NOT NULL DEFAULT 0,
    next_attempt timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz
);

CREATE INDEX IF NOT EXISTS pending_events ON outbox (next_attempt) WHERE sent_at IS NULL;
