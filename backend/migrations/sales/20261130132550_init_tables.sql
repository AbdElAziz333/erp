-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS customer (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(20) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sales_order (
    id UUID PRIMARY KEY,
    customer_id UUID NOT NULL REFERENCES customer(id),
    order_date TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'draft', -- draft, confirmed, shipped, cancelled
    currency CHAR(3) DEFAULT 'EGP',
    total_amount NUMERIC(19, 4) DEFAULT 0,
    billing_address TEXT NOT NULL,
    shipping_address TEXT NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Order Items: Added a subtotal for easier reporting.
CREATE TABLE IF NOT EXISTS order_item (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES sales_order(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(19, 4) NOT NULL CHECK (unit_price >= 0),
    line_total NUMERIC(19, 4) GENERATED ALWAYS AS (quantity * unit_price) STORED
);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS customer;
DROP TABLE IF EXISTS sales_order;
DROP TABLE IF EXISTS order_item;