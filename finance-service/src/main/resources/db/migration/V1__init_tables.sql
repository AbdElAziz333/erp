-- 1. Chart of Accounts: Added 'active' status and parent_id for sub-accounts
CREATE TABLE IF NOT EXISTS account (
    id UUID PRIMARY KEY,
    parent_id UUID REFERENCES account(id), -- Allows for hierarchy (e.g., "Cash" under "Current Assets")
    code VARCHAR(10) NOT NULL UNIQUE,      -- Increased length, codes like '1010.1' are common
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('asset', 'liability', 'equity', 'revenue', 'expense')),
    company_id VARCHAR(100) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. The Journal Header: The "envelope" for a set of balanced entries
CREATE TABLE IF NOT EXISTS journal_entry_header (
    id UUID PRIMARY KEY,
    source_type VARCHAR(50), -- e.g., 'invoice', 'payment', 'manual'
    source_id UUID,          -- Polymorphic ID to link back to the invoice/payment
    company_id VARCHAR(100) NOT NULL,
    description TEXT,
    entry_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'posted' CHECK(status IN ('draft', 'posted', 'voided')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 3. The Journal Lines: Using the signed amount approach
CREATE TABLE IF NOT EXISTS journal_entry_line (
    id UUID PRIMARY KEY,
    header_id UUID NOT NULL REFERENCES journal_entry_header(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES account(id),
    -- Positive = Debit, Negative = Credit.
    -- This makes SUM(amount) = 0 a perfect integrity check.
    amount NUMERIC(19, 4) NOT NULL,
    description VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 4. Invoices: Linked explicitly to the ledger header
CREATE TABLE IF NOT EXISTS invoice (
    id UUID PRIMARY KEY,
    journal_header_id UUID REFERENCES journal_entry_header(id), -- Link to the GL impact
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    customer_id UUID NOT NULL,
    total_amount NUMERIC(19, 4) NOT NULL,
    tax_amount NUMERIC(19, 4) NOT NULL,
    due_date DATE NOT NULL,
    status VARCHAR(20) CHECK (status IN ('draft', 'open', 'paid', 'void')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 5. Payments: Records the cash movement
CREATE TABLE IF NOT EXISTS payment (
    id UUID PRIMARY KEY,
    invoice_id UUID NOT NULL REFERENCES invoice(id),
    journal_header_id UUID REFERENCES journal_entry_header(id),
    amount NUMERIC(19, 4) NOT NULL,
    payment_method VARCHAR(50),
    reference_number VARCHAR(100),
    paid_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);