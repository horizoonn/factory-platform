-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS platform;

CREATE TABLE platform.payments (
    transaction_id UUID PRIMARY KEY,
    order_id UUID NOT NULL UNIQUE,
    user_id UUID NOT NULL,
    payment_method TEXT NOT NULL CHECK (
        payment_method IN ('CARD', 'SBP', 'CREDIT_CARD', 'INVESTOR_MONEY')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_user_id ON platform.payments (user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS platform.payments;
DROP SCHEMA IF EXISTS platform;
-- +goose StatementEnd
