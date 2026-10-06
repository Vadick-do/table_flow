CREATE SCHEMA IF NOT EXISTS table_flow;

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

SET search_path TO table_flow, public;

CREATE TYPE table_status AS ENUM (
    'free',
    'occupied',
    'cleaning',
    'reserved'
);

CREATE TYPE queue_status AS ENUM (
    'waiting',
    'called',
    'confirmed',
    'delayed',
    'seated',
    'cancelled',
    'no_show'
);

CREATE TYPE staff_role AS ENUM (
    'hostess',
    'manager',
    'admin'
);

CREATE TYPE notification_channel AS ENUM (
    'web',
    'telegram',
    'max',
    'none'
);

CREATE TABLE restaurants (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                    VARCHAR(255) NOT NULL,
    slug                    VARCHAR(64) NOT NULL UNIQUE,
    is_queue_open           BOOLEAN NOT NULL DEFAULT TRUE,
    avg_dining_duration_min INT NOT NULL DEFAULT 45,
    call_timeout_min        INT NOT NULL DEFAULT 10,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE halls (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id   UUID NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_restaurant_hall_name UNIQUE (restaurant_id, name)
);

CREATE INDEX idx_halls_restaurant_id ON halls(restaurant_id);

CREATE TABLE tables (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id   UUID NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    hall_id         UUID NOT NULL REFERENCES halls(id) ON DELETE RESTRICT,
    table_number    VARCHAR(32) NOT NULL,
    min_seats       INT NOT NULL DEFAULT 1,
    max_seats       INT NOT NULL,
    status          table_status NOT NULL DEFAULT 'free',
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_restaurant_table_number UNIQUE (restaurant_id, table_number),
    CONSTRAINT chk_table_seats CHECK (min_seats > 0 AND max_seats >= min_seats)
);

CREATE INDEX idx_tables_restaurant_status ON tables(restaurant_id, status);
CREATE INDEX idx_tables_matching ON tables(restaurant_id, min_seats, max_seats, status);

CREATE TABLE staff_users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id   UUID NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    email           VARCHAR(255) NOT NULL UNIQUE,
    password_hash   VARCHAR(255) NOT NULL,
    pin_code_hash   VARCHAR(255),
    role            staff_role NOT NULL DEFAULT 'hostess',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()    
);

CREATE INDEX idx_staff_restaurant ON staff_users(restaurant_id);

CREATE TABLE queue_entries (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id       UUID NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    hall_id             UUID REFERENCES halls(id) ON DELETE SET NULL,
    ticket_number       VARCHAR(16) NOT NULL,
    session_token       VARCHAR(64) NOT NULL UNIQUE,
    
    guest_name          VARCHAR(100),
    phone               VARCHAR(20),
    guest_count         INT NOT NULL,
    comment             TEXT,

    preferred_channel   notification_channel NOT NULL DEFAULT 'web',
    messenger_user_id   VARCHAR(64),
    messenger_chat_id   VARCHAR(64),

    status              queue_status NOT NULL DEFAULT 'waiting',
    assigned_table_id   UUID REFERENCES tables(id) ON DELETE SET NULL,
    delay_minutes       INT NOT NULL DEFAULT 0,
    cancellation_reason TEXT,
    version             INT NOT NULL DEFAULT 1,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    called_at           TIMESTAMPTZ,
    confirmed_at        TIMESTAMPTZ,
    seated_at           TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    anonymized_at       TIMESTAMPTZ,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_guest_count CHECK (guest_count > 0)
);

CREATE INDEX idx_queue_active ON queue_entries(restaurant_id, status, created_at)
    WHERE status IN ('waiting', 'called', 'confirmed', 'delayed');
CREATE INDEX idx_queue_matching ON queue_entries(restaurant_id, guest_count, status)
    WHERE status = 'waiting';
CREATE INDEX idx_queue_cleanup_152fz ON queue_entries(completed_at)
    WHERE anonymized_at IS NULL AND completed_at IS NOT NULL;

CREATE TABLE web_push_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    queue_entry_id  UUID NOT NULL REFERENCES queue_entries(id) ON DELETE CASCADE,
    endpoint        TEXT NOT NULL,
    p256dh_key      TEXT NOT NULL,
    auth_key        TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_web_push_queue_entry ON web_push_subscriptions(queue_entry_id);

CREATE TABLE queue_daily_stats (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id         UUID NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    date                  DATE NOT NULL,
    total_entries         INT NOT NULL DEFAULT 0,
    seated_count          INT NOT NULL DEFAULT 0,
    no_show_count         INT NOT NULL DEFAULT 0,
    cancelled_count       INT NOT NULL DEFAULT 0,
    avg_wait_duration_sec INT NOT NULL DEFAULT 0,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_restaurant_daily_stats UNIQUE (restaurant_id, date)
);