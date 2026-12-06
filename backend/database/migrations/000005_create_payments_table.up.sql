CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    midtrans_payment_id VARCHAR(255) NULL, -- unknown until midtrans notifies
    midtrans_signature_key VARCHAR(255) NULL, -- unknown until midtrans notifies
    payment_type VARCHAR(255) NULL, -- unknown until midtrans notifies
    midtrans_token VARCHAR(50) NOT NULL,
    gross_amount INT NOT NULL,
    status VARCHAR(50) NOT NULL,
    paid_at TIMESTAMPTZ NULL -- unknown until midtrans notifies
);

CREATE INDEX IF NOT EXISTS idx_payments_midtrans_payment_id ON payments (midtrans_payment_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments (status);