CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  display_name text NOT NULL DEFAULT '',
  email_verified_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
CREATE TABLE IF NOT EXISTS refresh_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE, expires_at timestamptz NOT NULL, revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ix_refresh_tokens_user ON refresh_tokens(user_id);
CREATE TABLE IF NOT EXISTS instagram_accounts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  instagram_user_id text NOT NULL, username text NOT NULL DEFAULT '', account_type text NOT NULL DEFAULT 'professional',
  status text NOT NULL DEFAULT 'pending', scopes text[] NOT NULL DEFAULT '{}', token_ciphertext bytea,
  token_expires_at timestamptz, connected_at timestamptz, disconnected_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id, instagram_user_id)
);
CREATE INDEX IF NOT EXISTS ix_instagram_accounts_user ON instagram_accounts(user_id, created_at DESC);
CREATE TABLE IF NOT EXISTS instagram_webhook_events (
  id bigserial PRIMARY KEY, event_key text NOT NULL UNIQUE, object_type text NOT NULL,
  payload jsonb NOT NULL, processing_status text NOT NULL DEFAULT 'received',
  received_at timestamptz NOT NULL DEFAULT now(), processed_at timestamptz, last_error text
);
CREATE INDEX IF NOT EXISTS ix_webhook_events_status ON instagram_webhook_events(processing_status, received_at);
CREATE TABLE IF NOT EXISTS instagram_messages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  instagram_account_id uuid NOT NULL REFERENCES instagram_accounts(id) ON DELETE CASCADE,
  external_message_id text NOT NULL, sender_id text NOT NULL DEFAULT '', message_text text NOT NULL DEFAULT '',
  sent_at timestamptz, processing_status text NOT NULL DEFAULT 'received', raw_payload jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(instagram_account_id, external_message_id)
);
CREATE INDEX IF NOT EXISTS ix_messages_tenant_date ON instagram_messages(user_id, sent_at DESC);
CREATE TABLE IF NOT EXISTS media_files (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  instagram_account_id uuid REFERENCES instagram_accounts(id) ON DELETE SET NULL,
  message_id uuid REFERENCES instagram_messages(id) ON DELETE SET NULL,
  storage_key text NOT NULL UNIQUE, original_url text, media_kind text NOT NULL,
  mime_type text NOT NULL, file_size_bytes bigint NOT NULL CHECK(file_size_bytes >= 0), checksum_sha256 text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS ix_media_tenant_created ON media_files(user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS media_processing_jobs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  instagram_account_id uuid REFERENCES instagram_accounts(id) ON DELETE SET NULL,
  message_id uuid REFERENCES instagram_messages(id) ON DELETE SET NULL,
  source_url text NOT NULL, status text NOT NULL DEFAULT 'queued', attempts integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL DEFAULT 5, last_error text, started_at timestamptz, finished_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ix_jobs_tenant_status ON media_processing_jobs(user_id, status, created_at DESC);
CREATE TABLE IF NOT EXISTS download_links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  media_file_id uuid NOT NULL REFERENCES media_files(id) ON DELETE CASCADE, token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL, max_downloads integer, download_count integer NOT NULL DEFAULT 0,
  revoked_at timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS storage_usage (
  user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  bytes_used bigint NOT NULL DEFAULT 0 CHECK(bytes_used >= 0), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS audit_logs (
  id bigserial PRIMARY KEY, user_id uuid REFERENCES users(id) ON DELETE SET NULL,
  action text NOT NULL, resource_type text NOT NULL, resource_id text,
  ip_address inet, user_agent text, metadata jsonb NOT NULL DEFAULT '{}', created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ix_audit_user_created ON audit_logs(user_id, created_at DESC);
CREATE TABLE IF NOT EXISTS user_settings (
  user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  locale text NOT NULL DEFAULT 'en', theme text NOT NULL DEFAULT 'system',
  media_retention_days integer NOT NULL DEFAULT 90 CHECK(media_retention_days BETWEEN 1 AND 3650),
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
