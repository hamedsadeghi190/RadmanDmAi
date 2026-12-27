package media

import (
	"context"
	"log/slog"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/objectstore"
)

type deletion struct {
	ID int64
	Key string
	Attempts int
}

// runRetentionSweep atomically tombstones expired media, revokes its links,
// adjusts tenant usage, records the audit event, and queues physical deletion.
func (w Worker) runRetentionSweep(ctx context.Context, logger *slog.Logger) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil { return err }
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT f.id::text, f.user_id::text, f.storage_key, f.file_size_bytes
		FROM media_files f
		LEFT JOIN user_settings s ON s.user_id = f.user_id
		WHERE f.deleted_at IS NULL
		  AND f.created_at < now() - make_interval(days => COALESCE(s.media_retention_days, 90))
		ORDER BY f.created_at
		LIMIT 100
		FOR UPDATE OF f SKIP LOCKED`)
	if err != nil { return err }
	type expiredMedia struct { id, userID, key string; size int64 }
	expired := make([]expiredMedia, 0, 100)
	for rows.Next() {
		var item expiredMedia
		if err := rows.Scan(&item.id, &item.userID, &item.key, &item.size); err != nil { rows.Close(); return err }
		expired = append(expired, item)
	}
	if err := rows.Err(); err != nil { rows.Close(); return err }
	rows.Close()

	for _, item := range expired {
		if _, err := tx.ExecContext(ctx, `UPDATE media_files SET deleted_at=now() WHERE id=$1 AND deleted_at IS NULL`, item.id); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `UPDATE download_links SET revoked_at=now() WHERE media_file_id=$1 AND revoked_at IS NULL`, item.id); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `UPDATE storage_usage SET bytes_used=GREATEST(0,bytes_used-$2),updated_at=now() WHERE user_id=$1`, item.userID, item.size); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `INSERT INTO media_object_deletions(media_file_id,storage_key,available_at) VALUES($1,$2,now()+interval '10 minutes') ON CONFLICT(storage_key) DO NOTHING`, item.id, item.key); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(user_id,action,resource_type,resource_id,metadata) VALUES($1,'media.retention_expired','media_file',$2,jsonb_build_object('fileSizeBytes',$3))`, item.userID, item.id, item.size); err != nil { return err }
	}
	if err := tx.Commit(); err != nil { return err }
	if len(expired) > 0 && logger != nil { logger.Info("media retention sweep queued objects", "count", len(expired)) }
	return nil
}

// processDeletionBatch leases cleanup records before touching object storage.
// Failed deletes are retried with bounded exponential backoff; expired leases
// make work recoverable after a worker crash.
func (w Worker) processDeletionBatch(ctx context.Context, logger *slog.Logger) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil { return err }
	rows, err := tx.QueryContext(ctx, `
		SELECT id,storage_key,attempts
		FROM media_object_deletions
		WHERE (status='pending' AND available_at<=now())
		   OR (status='processing' AND lease_until<now())
		ORDER BY id
		LIMIT 50
		FOR UPDATE SKIP LOCKED`)
	if err != nil { _ = tx.Rollback(); return err }
	items := make([]deletion, 0, 50)
	for rows.Next() {
		var item deletion
		if err := rows.Scan(&item.ID, &item.Key, &item.Attempts); err != nil { rows.Close(); _ = tx.Rollback(); return err }
		items = append(items, item)
	}
	if err := rows.Err(); err != nil { rows.Close(); _ = tx.Rollback(); return err }
	rows.Close()
	for i := range items {
		if _, err := tx.ExecContext(ctx, `UPDATE media_object_deletions SET status='processing',attempts=attempts+1,lease_until=now()+interval '5 minutes' WHERE id=$1`, items[i].ID); err != nil { _ = tx.Rollback(); return err }
		items[i].Attempts++
	}
	if err := tx.Commit(); err != nil { return err }

	store := w.Storage
	if store == nil { store = objectstore.Local{Root:w.StorageRoot} }
	for _, item := range items {
		deleteCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := store.Delete(deleteCtx, item.Key)
		cancel()
		if err == nil {
			if _, dbErr := w.DB.ExecContext(ctx, `DELETE FROM media_object_deletions WHERE id=$1`, item.ID); dbErr != nil { return dbErr }
			continue
		}
		delay := time.Duration(1 << min(item.Attempts, 10)) * time.Second
		if delay > time.Hour { delay = time.Hour }
		_, updateErr := w.DB.ExecContext(ctx, `
			UPDATE media_object_deletions
			SET status='pending',lease_until=NULL,available_at=now()+($2 * interval '1 second'),last_error=$3
			WHERE id=$1`, item.ID, int(delay.Seconds()), truncate(err.Error(), 500))
		if updateErr != nil { return updateErr }
		if logger != nil { logger.Warn("media object deletion will retry", "deletion_id", item.ID, "attempt", item.Attempts, "error", err) }
	}
	return nil
}
