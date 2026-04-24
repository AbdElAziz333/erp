CREATE TABLE IF NOT EXISTS journal_entry (
    id UUID PRIMARY KEY,
    source_type VARCHAR(50) CHECK(source_type IN ('invoice', 'payment', 'manual')),
    source_id UUID,
    description TEXT,
    entry_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'posted' CHECK(status IN ('draft', 'posted', 'voided')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);