CREATE TABLE IF NOT EXISTS chats (
    id         UUID        PRIMARY KEY,
    user_id    UUID        NOT NULL,
    name       TEXT        NOT NULL,
    model      TEXT        NOT NULL,
    effort     VARCHAR(16) NOT NULL DEFAULT 'medium'
                           CHECK (effort IN ('low', 'medium', 'high')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_chats_user_id_id ON chats (user_id, id);
