-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- =========================
-- Templates Table
-- =========================
CREATE TABLE IF NOT EXISTS templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL UNIQUE,
    title VARCHAR(255) NOT NULL,
    html_body TEXT NOT NULL,
    variables JSONB DEFAULT '{}',
    status VARCHAR(20) DEFAULT 'ACTIVE',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_templates_status ON templates(status);
CREATE INDEX IF NOT EXISTS idx_templates_deleted_at ON templates(deleted_at);

-- =========================
-- Emails Table
-- =========================
CREATE TABLE IF NOT EXISTS emails (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id UUID NOT NULL REFERENCES templates(id) ON DELETE CASCADE,

    subject TEXT NOT NULL,
    body TEXT NOT NULL,
    custom_text TEXT,

    status VARCHAR(20) DEFAULT 'PENDING',
    priority VARCHAR(20) DEFAULT 'NORMAL',

    retry_count INT DEFAULT 0,
    max_retries INT DEFAULT 3,
    error_message TEXT,

    scheduled_at TIMESTAMP,
    sent_at TIMESTAMP,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_emails_status ON emails(status);
CREATE INDEX IF NOT EXISTS idx_emails_priority ON emails(priority);
CREATE INDEX IF NOT EXISTS idx_emails_template_id ON emails(template_id);
CREATE INDEX IF NOT EXISTS idx_emails_deleted_at ON emails(deleted_at);

-- Priority queue index
CREATE INDEX IF NOT EXISTS idx_emails_pending_priority 
ON emails(status, priority, created_at)
WHERE status = 'PENDING' AND deleted_at IS NULL;

-- =========================
-- Email Recipients Table
-- =========================
CREATE TABLE IF NOT EXISTS email_recipients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email_id UUID NOT NULL REFERENCES emails(id) ON DELETE CASCADE,

    recipient_email VARCHAR(255) NOT NULL,
    status VARCHAR(20) DEFAULT 'PENDING',
    retry_count INT DEFAULT 0,
    error_message TEXT,
    sent_at TIMESTAMP,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_email_recipients_email_id 
ON email_recipients(email_id);

CREATE INDEX IF NOT EXISTS idx_email_recipients_status 
ON email_recipients(status);

CREATE INDEX IF NOT EXISTS idx_email_recipients_deleted_at 
ON email_recipients(deleted_at);