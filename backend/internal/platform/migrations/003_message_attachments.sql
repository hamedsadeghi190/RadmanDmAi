CREATE TABLE IF NOT EXISTS instagram_message_attachments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  message_id uuid NOT NULL REFERENCES instagram_messages(id) ON DELETE CASCADE,
  attachment_fingerprint text NOT NULL,
  attachment_type text NOT NULL DEFAULT 'unknown',
  source_url text,
  payload jsonb NOT NULL DEFAULT '{}',
  retrieval_status text NOT NULL DEFAULT 'detected',
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(message_id, attachment_fingerprint)
);
CREATE INDEX IF NOT EXISTS ix_message_attachments_message ON instagram_message_attachments(message_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_jobs_message_source ON media_processing_jobs(message_id, source_url) WHERE message_id IS NOT NULL;
