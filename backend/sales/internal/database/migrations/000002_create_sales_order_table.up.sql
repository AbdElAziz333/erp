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