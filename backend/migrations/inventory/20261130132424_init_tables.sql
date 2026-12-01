-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS product (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    sku VARCHAR(50) UNIQUE NOT NULL,
    description TEXT NOT NULL,
    base_price DECIMAL(12, 2) NOT NULL CHECK (base_price >= 0),
    low_stock_threshold INT DEFAULT 10,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS stock (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL UNIQUE REFERENCES product(id) ON DELETE CASCADE,
    quantity_on_hand INT NOT NULL DEFAULT 0 CHECK (quantity_on_hand >= 0),
    quantity_reserved INT NOT NULL DEFAULT 0 CHECK (quantity_reserved >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS stock_ledger (
    id UUID PRIMARY KEY,
    stock_id UUID NOT NULL REFERENCES stock(id) ON DELETE CASCADE,
    change_amount INT NOT NULL,
    balance_after INT NOT NULL,
    reason VARCHAR(50) NOT NULL CHECK(reason IN ('SALE', 'PURCHASE', 'RETURN', 'ADJUSTMENT', 'RESERVE', 'COMMIT')),
    reference_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS stock;
DROP TABLE IF EXISTS stock_ledger;