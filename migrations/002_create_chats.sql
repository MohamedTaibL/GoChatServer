CREATE TABLE chats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    is_group BOOLEAN NOT NULL,
    name TEXT, -- Can be null for non-group chats
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
