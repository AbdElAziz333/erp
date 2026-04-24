CREATE TABLE IF NOT EXISTS stock (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL UNIQUE REFERENCES product(id) ON DELETE CASCADE,
    quantity_on_hand INT NOT NULL DEFAULT 0 CHECK (quantity_on_hand >= 0),
    quantity_reserved INT NOT NULL DEFAULT 0 CHECK (quantity_reserved >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);