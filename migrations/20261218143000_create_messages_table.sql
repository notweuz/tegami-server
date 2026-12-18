-- +goose Up
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT uuidv7(),

    content TEXT NOT NULL,

    member_id UUID NOT NULL REFERENCES members(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_messages_member_id ON messages(member_id);
CREATE INDEX idx_messages_member_created
    ON messages(member_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS messages;
