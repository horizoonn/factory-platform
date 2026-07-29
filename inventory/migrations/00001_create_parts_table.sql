-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS platform;

CREATE TABLE platform.parts (
    id             UUID           PRIMARY KEY,
    name           TEXT           NOT NULL,
    description    TEXT           NOT NULL,
    price          NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    stock_quantity BIGINT         NOT NULL CHECK (stock_quantity >= 0),
    category       SMALLINT       NOT NULL CHECK (category IN (1, 2, 3, 4)),
    dimensions     JSONB,
    manufacturer   JSONB,
    tags           TEXT[]         NOT NULL DEFAULT '{}',
    metadata       JSONB          NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_parts_name ON platform.parts (name);
CREATE INDEX idx_parts_category ON platform.parts (category);
CREATE INDEX idx_parts_manufacturer_country ON platform.parts((manufacturer->>'country'));
CREATE INDEX idx_parts_tags ON platform.parts USING GIN (tags);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS platform.parts;
DROP SCHEMA IF EXISTS platform;
-- +goose StatementEnd
