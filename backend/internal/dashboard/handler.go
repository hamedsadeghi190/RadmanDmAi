package dashboard

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
)

type Handler struct{DB *sql.DB}
func (h Handler) Register(mux *http.ServeMux,requireAuth func(http.Handler)http.Handler){mux.Handle("GET /api/v1/dashboard/overview",requireAuth(http.HandlerFunc(h.overview)))}
func (h Handler) overview(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 var out struct{
  ConnectedAccounts int `json:"connectedAccounts"`
  Messages int `json:"messages"`
  MessagesWithMediaLinks int `json:"messagesWithMediaLinks"`
  MediaFiles int `json:"mediaFiles"`
  Images int `json:"images"`
  Videos int `json:"videos"`
  ActiveJobs int `json:"activeJobs"`
  FailedJobs int `json:"failedJobs"`
  StorageBytes int64 `json:"storageBytes"`
 }
 err:=h.DB.QueryRowContext(ctx,`SELECT
 (SELECT count(*) FROM instagram_accounts WHERE user_id=$1 AND disconnected_at IS NULL),
 (SELECT count(*) FROM instagram_messages WHERE user_id=$1),
 (SELECT count(DISTINCT message_id) FROM instagram_message_attachments WHERE user_id=$1),
 (SELECT count(*) FROM media_files WHERE user_id=$1 AND deleted_at IS NULL),
 (SELECT count(*) FROM media_files WHERE user_id=$1 AND deleted_at IS NULL AND mime_type LIKE 'image/%'),
 (SELECT count(*) FROM media_files WHERE user_id=$1 AND deleted_at IS NULL AND mime_type LIKE 'video/%'),
 (SELECT count(*) FROM media_processing_jobs WHERE user_id=$1 AND status IN ('queued','processing')),
 (SELECT count(*) FROM media_processing_jobs WHERE user_id=$1 AND status='failed'),
 COALESCE((SELECT bytes_used FROM storage_usage WHERE user_id=$1),0)`,userID).Scan(&out.ConnectedAccounts,&out.Messages,&out.MessagesWithMediaLinks,&out.MediaFiles,&out.Images,&out.Videos,&out.ActiveJobs,&out.FailedJobs,&out.StorageBytes)
 if err!=nil{w.Header().Set("Content-Type","application/json");w.WriteHeader(500);_=json.NewEncoder(w).Encode(map[string]string{"error":"dashboard_overview_failed"});return}
 w.Header().Set("Content-Type","application/json");_=json.NewEncoder(w).Encode(out)
}
