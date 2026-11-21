CREATE TABLE IF NOT EXISTS messages (
    id         UUID        PRIMARY KEY,
    chat_id    UUID        NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    content    TEXT        NOT NULL,
    status     VARCHAR(16) NOT NULL DEFAULT 'processing'
                           CHECK (status IN ('processing', 'completed', 'failed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_messages_chat_id_created_at ON messages (chat_id, created_at);
