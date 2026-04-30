-- +goose Up
CREATE TABLE securities (
    id BIGSERIAL PRIMARY KEY,
    market TEXT NOT NULL,
    symbol TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (market, symbol)
);

CREATE TABLE quotes (
    security_id BIGINT PRIMARY KEY,
    price NUMERIC NOT NULL,
    change_amount NUMERIC NOT NULL,
    change_percent NUMERIC NOT NULL,
    quote_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS quotes;
DROP TABLE IF EXISTS securities;
