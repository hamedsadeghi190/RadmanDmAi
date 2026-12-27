CREATE TABLE IF NOT EXISTS media_object_deletions (
  id bigserial PRIMARY KEY,
  media_file_id uuid,
  storage_key text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing')),
  attempts integer NOT NULL DEFAULT 0,
  available_at timestamptz NOT NULL DEFAULT now(),
  lease_until timestamptz,
  last_error text,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS ix_media_object_deletions_ready
  ON media_object_deletions(available_at,id)
  WHERE status='pending';
CREATE INDEX IF NOT EXISTS ix_media_object_deletions_lease
  ON media_object_deletions(lease_until,id)
  WHERE status='processing';
