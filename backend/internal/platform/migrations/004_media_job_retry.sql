ALTER TABLE media_processing_jobs
  ADD COLUMN IF NOT EXISTS next_attempt_at timestamptz;
CREATE INDEX IF NOT EXISTS ix_media_jobs_due
  ON media_processing_jobs(status,next_attempt_at,created_at)
  WHERE status='queued';
