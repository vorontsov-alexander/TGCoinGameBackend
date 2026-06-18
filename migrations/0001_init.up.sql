CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users
(
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    telegram_id      TEXT UNIQUE NOT NULL,
    username         TEXT,
    created_at       TIMESTAMP WITH TIME ZONE DEFAULT now(),
    coins_merged     INT NOT NULL DEFAULT 0,
    user_balance     DECIMAL(18,2) NOT NULL DEFAULT 0,
    last_action_date TIMESTAMP WITH TIME ZONE DEFAULT now(),
    ad_watch_count   INT NOT NULL DEFAULT 0
);

CREATE TABLE user_actions (
    id          BIGSERIAL PRIMARY KEY,
    user_id     UUID        NOT NULL REFERENCES users(id),
    telegram_id TEXT        NOT NULL,
    action_type TEXT        NOT NULL,      -- 'coin_merge', 'login', 'withdraw_request', ...
    details     JSONB       NOT NULL,      -- доп. данные: { "coinId": 5, "amount": 0.01 }
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
