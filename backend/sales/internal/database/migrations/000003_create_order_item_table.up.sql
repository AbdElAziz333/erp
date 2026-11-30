-- Order Items: Added a subtotal for easier reporting.
CREATE TABLE IF NOT EXISTS order_item (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES sales_order(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(19, 4) NOT NULL CHECK (unit_price >= 0),
    line_total NUMERIC(19, 4) GENERATED ALWAYS AS (quantity * unit_price) STORED
);