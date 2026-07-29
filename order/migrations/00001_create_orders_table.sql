-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS platform;

CREATE TABLE platform.orders (
    id             UUID          PRIMARY KEY,
    user_id        UUID          NOT NULL,
    part_ids       UUID[]        NOT NULL CHECK (cardinality(part_ids) > 0),
    total_price    NUMERIC(12,2) NOT NULL CHECK (total_price >= 0),
    transaction_id UUID,
    payment_method TEXT                   CHECK (payment_method IS NULL OR payment_method IN ('CARD', 'SBP', 'CREDIT_CARD', 'INVESTOR_MONEY')),
    status         TEXT          NOT NULL CHECK (status IN ('PENDING_PAYMENT', 'PAID', 'COMPLETED', 'CANCELLED')),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_user_id ON platform.orders(user_id);
CREATE INDEX idx_orders_status ON platform.orders(status);
CREATE INDEX idx_orders_created_at ON platform.orders(created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS platform.orders;
DROP SCHEMA IF EXISTS platform;
-- +goose StatementEnd
