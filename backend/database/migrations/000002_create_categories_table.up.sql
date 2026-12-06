CREATE TABLE categories (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL
);