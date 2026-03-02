-- 001_create_templates_and_emails_table.down.sql

-- Drop emails table and indexes
DROP INDEX IF EXISTS idx_emails_search;
DROP INDEX IF EXISTS idx_emails_sent;
DROP INDEX IF EXISTS idx_emails_pending_priority;
DROP INDEX IF EXISTS idx_emails_scheduled_at;
DROP INDEX IF EXISTS idx_emails_created_at;
DROP INDEX IF EXISTS idx_emails_template_id;
DROP INDEX IF EXISTS idx_emails_priority;
DROP INDEX IF EXISTS idx_emails_status;

DROP TABLE IF EXISTS emails;

-- Drop templates table and indexes
DROP INDEX IF EXISTS idx_templates_created_at;
DROP INDEX IF EXISTS idx_templates_status;
DROP INDEX IF EXISTS idx_templates_name;

DROP TABLE IF EXISTS templates;