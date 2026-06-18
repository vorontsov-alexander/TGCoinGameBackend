-- Заявки на вывод средств
CREATE TABLE IF NOT EXISTS withdraw_requests (
                                                 id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                 user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                                 telegram_id     TEXT NOT NULL,
                                                 card_number     TEXT NOT NULL,
                                                 bank_name       TEXT NOT NULL,
                                                 amount          NUMERIC(18,2) NOT NULL,
                                                 status          TEXT NOT NULL DEFAULT 'pending', -- pending / approved / rejected
                                                 created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                                                 updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                                                 processed_by    TEXT,
                                                 processed_at    TIMESTAMPTZ,
                                                 reject_reason   TEXT
);

CREATE INDEX IF NOT EXISTS idx_withdraw_requests_user_id
    ON withdraw_requests(user_id);

CREATE INDEX IF NOT EXISTS idx_withdraw_requests_telegram_id
    ON withdraw_requests(telegram_id);

CREATE INDEX IF NOT EXISTS idx_withdraw_requests_status
    ON withdraw_requests(status);

-- Таблица админов
CREATE TABLE IF NOT EXISTS admin_users (
                                           id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                           username      TEXT UNIQUE NOT NULL,
                                           password_hash TEXT NOT NULL,
                                           created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
