CREATE TABLE IF NOT EXISTS payment (
    id UUID PRIMARY KEY,
    invoice_id UUID NOT NULL REFERENCES invoice(id),
    entry_id UUID REFERENCES journal_entry(id),
    amount NUMERIC(19, 4) NOT NULL,
    payment_method VARCHAR(50),
    reference_number VARCHAR(100),
    paid_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);