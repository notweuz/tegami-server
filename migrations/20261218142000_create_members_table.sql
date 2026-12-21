-- +goose Up
CREATE TABLE members (
    id UUID PRIMARY KEY DEFAULT uuidv7(),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    chat_id UUID NOT NULL REFERENCES chats(id) ON DELETE CASCADE,

    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (user_id, chat_id)
);

CREATE INDEX idx_members_chat_id ON members(chat_id);
-- +goose Down
DROP TABLE IF EXISTS members;
