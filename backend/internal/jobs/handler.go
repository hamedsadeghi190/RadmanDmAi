package jobs

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "strconv"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
)

type Handler struct{DB *sql.DB}
func(h Handler)Register(mux *http.ServeMux,requireAuth func(http.Handler)http.Handler){
 mux.Handle("GET /api/v1/jobs",requireAuth(http.HandlerFunc(h.list)))
 mux.Handle("GET /api/v1/jobs/{id}",requireAuth(http.HandlerFunc(h.detail)))
 mux.Handle("POST /api/v1/jobs/{id}/retry",requireAuth(http.HandlerFunc(h.retry)))
 mux.Handle("POST /api/v1/jobs/{id}/cancel",requireAuth(http.HandlerFunc(h.cancel)))
}
type jobView struct{ID string `json:"id"`;MessageID *string `json:"messageId"`;Status string `json:"status"`;Attempts int `json:"attempts"`;MaxAttempts int `json:"maxAttempts"`;LastError *string `json:"lastError"`;CreatedAt time.Time `json:"createdAt"`;UpdatedAt time.Time `json:"updatedAt"`;FinishedAt *time.Time `json:"finishedAt"`}
func(h Handler)list(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());limit:=bounded(r.URL.Query().Get("limit"),50,1,100);offset:=bounded(r.URL.Query().Get("offset"),0,0,1000000)
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT id::text,message_id::text,status,attempts,max_attempts,last_error,created_at,updated_at,finished_at FROM media_processing_jobs WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,userID,limit,offset)
 if err!=nil{writeError(w,500,"jobs_query_failed");return};defer rows.Close()
 items:=make([]jobView,0);for rows.Next(){var v jobView;if err:=rows.Scan(&v.ID,&v.MessageID,&v.Status,&v.Attempts,&v.MaxAttempts,&v.LastError,&v.CreatedAt,&v.UpdatedAt,&v.FinishedAt);err!=nil{writeError(w,500,"jobs_read_failed");return};items=append(items,v)}
 if err:=rows.Err();err!=nil{writeError(w,500,"jobs_read_failed");return}
 var total int;if err:=h.DB.QueryRowContext(ctx,`SELECT count(*) FROM media_processing_jobs WHERE user_id=$1`,userID).Scan(&total);err!=nil{writeError(w,500,"jobs_count_failed");return}
 writeJSON(w,200,map[string]any{"items":items,"pagination":map[string]int{"limit":limit,"offset":offset,"total":total}})
}
func(h Handler)detail(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());var v jobView;ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 err:=h.DB.QueryRowContext(ctx,`SELECT id::text,message_id::text,status,attempts,max_attempts,last_error,created_at,updated_at,finished_at FROM media_processing_jobs WHERE id=$1 AND user_id=$2`,r.PathValue("id"),userID).Scan(&v.ID,&v.MessageID,&v.Status,&v.Attempts,&v.MaxAttempts,&v.LastError,&v.CreatedAt,&v.UpdatedAt,&v.FinishedAt)
 if err==sql.ErrNoRows{writeError(w,404,"job_not_found");return};if err!=nil{writeError(w,500,"job_query_failed");return};writeJSON(w,200,v)
}
func(h Handler)retry(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 res,err:=h.DB.ExecContext(ctx,`WITH retried AS (UPDATE media_processing_jobs SET status='queued',attempts=0,last_error=NULL,started_at=NULL,finished_at=NULL,next_attempt_at=NULL,updated_at=now() WHERE id=$1 AND user_id=$2 AND status='failed' RETURNING id) INSERT INTO outbox_events(event_type,aggregate_id,payload) SELECT 'media.process',id,jsonb_build_object('job_id',id::text) FROM retried`,r.PathValue("id"),userID)
 if err!=nil{writeError(w,500,"job_retry_failed");return};n,_:=res.RowsAffected();if n==0{writeError(w,409,"job_not_retryable");return};w.WriteHeader(http.StatusAccepted)
}
func(h Handler)cancel(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 res,err:=h.DB.ExecContext(ctx,`UPDATE media_processing_jobs SET status='cancelled',finished_at=now(),updated_at=now() WHERE id=$1 AND user_id=$2 AND status='queued'`,r.PathValue("id"),userID)
 if err!=nil{writeError(w,500,"job_cancel_failed");return};n,_:=res.RowsAffected();if n==0{writeError(w,409,"job_not_cancellable");return};w.WriteHeader(http.StatusNoContent)
}
func bounded(raw string,fallback,min,max int)int{if raw==""{return fallback};n,err:=strconv.Atoi(raw);if err!=nil||n<min{return fallback};if n>max{return max};return n}
func writeError(w http.ResponseWriter,status int,code string){writeJSON(w,status,map[string]string{"error":code})}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
