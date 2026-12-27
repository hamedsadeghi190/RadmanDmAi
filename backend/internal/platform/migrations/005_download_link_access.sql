ALTER TABLE download_links
  ADD COLUMN IF NOT EXISTS last_accessed_at timestamptz;
CREATE INDEX IF NOT EXISTS ix_download_links_media ON download_links(user_id,media_file_id,created_at DESC);
