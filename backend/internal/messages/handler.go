package messages

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "strconv"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
)

type Handler struct{ DB *sql.DB }
func (h Handler) Register(mux *http.ServeMux,requireAuth func(http.Handler)http.Handler){
 mux.Handle("GET /api/v1/messages/stats",requireAuth(http.HandlerFunc(h.stats)))
 mux.Handle("GET /api/v1/messages",requireAuth(http.HandlerFunc(h.list)))
 mux.Handle("GET /api/v1/messages/events",requireAuth(http.HandlerFunc(h.stream)))
 mux.Handle("GET /api/v1/messages/{id}",requireAuth(http.HandlerFunc(h.detail)))
 mux.Handle("GET /api/v1/messages/{id}/media",requireAuth(http.HandlerFunc(h.media)))
}
func (h Handler) list(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());limit:=parseBounded(r.URL.Query().Get("limit"),50,1,100);offset:=parseBounded(r.URL.Query().Get("offset"),0,0,1000000)
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT m.id::text,m.instagram_account_id::text,a.username,m.external_message_id,m.sender_id,m.message_text,m.sent_at,m.processing_status,(SELECT count(*) FROM instagram_message_attachments x WHERE x.message_id=m.id) FROM instagram_messages m JOIN instagram_accounts a ON a.id=m.instagram_account_id WHERE m.user_id=$1 ORDER BY m.sent_at DESC NULLS LAST,m.created_at DESC LIMIT $2 OFFSET $3`,userID,limit,offset)
 if err!=nil{writeError(w,500,"messages_query_failed");return};defer rows.Close()
 type item struct{ID string `json:"id"`;AccountID string `json:"accountId"`;AccountUsername string `json:"accountUsername"`;ExternalMessageID string `json:"externalMessageId"`;SenderID string `json:"senderId"`;Text string `json:"text"`;SentAt *time.Time `json:"sentAt"`;Status string `json:"status"`;AttachmentCount int `json:"attachmentCount"`}
 items:=make([]item,0);for rows.Next(){var v item;if err:=rows.Scan(&v.ID,&v.AccountID,&v.AccountUsername,&v.ExternalMessageID,&v.SenderID,&v.Text,&v.SentAt,&v.Status,&v.AttachmentCount);err!=nil{writeError(w,500,"messages_read_failed");return};items=append(items,v)}
 if err:=rows.Err();err!=nil{writeError(w,500,"messages_read_failed");return}
 var total int;if err:=h.DB.QueryRowContext(ctx,`SELECT count(*) FROM instagram_messages WHERE user_id=$1`,userID).Scan(&total);err!=nil{writeError(w,500,"messages_count_failed");return}
 writeJSON(w,200,map[string]any{"items":items,"pagination":map[string]int{"limit":limit,"offset":offset,"total":total}})
}
func (h Handler) detail(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());id:=r.PathValue("id");ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 var v struct{ID string `json:"id"`;AccountID string `json:"accountId"`;AccountUsername string `json:"accountUsername"`;ExternalMessageID string `json:"externalMessageId"`;SenderID string `json:"senderId"`;Text string `json:"text"`;SentAt *time.Time `json:"sentAt"`;Status string `json:"status"`}
 err:=h.DB.QueryRowContext(ctx,`SELECT m.id::text,m.instagram_account_id::text,a.username,m.external_message_id,m.sender_id,m.message_text,m.sent_at,m.processing_status FROM instagram_messages m JOIN instagram_accounts a ON a.id=m.instagram_account_id WHERE m.id=$1 AND m.user_id=$2`,id,userID).Scan(&v.ID,&v.AccountID,&v.AccountUsername,&v.ExternalMessageID,&v.SenderID,&v.Text,&v.SentAt,&v.Status)
 if err==sql.ErrNoRows{writeError(w,404,"message_not_found");return};if err!=nil{writeError(w,500,"message_query_failed");return};writeJSON(w,200,v)
}
func (h Handler) media(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());id:=r.PathValue("id");ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT id::text,attachment_type,source_url,retrieval_status,created_at FROM instagram_message_attachments WHERE message_id=$1 AND user_id=$2 ORDER BY created_at`,id,userID)
 if err!=nil{writeError(w,500,"message_media_query_failed");return};defer rows.Close()
 type item struct{ID string `json:"id"`;Type string `json:"type"`;SourceURL *string `json:"sourceUrl"`;Status string `json:"status"`;CreatedAt time.Time `json:"createdAt"`}
 items:=make([]item,0);for rows.Next(){var v item;if err:=rows.Scan(&v.ID,&v.Type,&v.SourceURL,&v.Status,&v.CreatedAt);err!=nil{writeError(w,500,"message_media_read_failed");return};items=append(items,v)}
 if err:=rows.Err();err!=nil{writeError(w,500,"message_media_read_failed");return}
 var exists bool;if err:=h.DB.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM instagram_messages WHERE id=$1 AND user_id=$2)`,id,userID).Scan(&exists);err!=nil||!exists{writeError(w,404,"message_not_found");return}
 writeJSON(w,200,map[string]any{"items":items})
}
func (h Handler) stats(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 var out struct{Messages int `json:"messages"`;MessagesWithMediaLinks int `json:"messagesWithMediaLinks"`;Attachments int `json:"attachments"`;QueuedJobs int `json:"queuedJobs"`;FailedJobs int `json:"failedJobs"`}
 err:=h.DB.QueryRowContext(ctx,`SELECT (SELECT count(*) FROM instagram_messages WHERE user_id=$1),(SELECT count(DISTINCT message_id) FROM instagram_message_attachments WHERE user_id=$1),(SELECT count(*) FROM instagram_message_attachments WHERE user_id=$1),(SELECT count(*) FROM media_processing_jobs WHERE user_id=$1 AND status IN ('queued','processing')),(SELECT count(*) FROM media_processing_jobs WHERE user_id=$1 AND status='failed')`,userID).Scan(&out.Messages,&out.MessagesWithMediaLinks,&out.Attachments,&out.QueuedJobs,&out.FailedJobs)
 if err!=nil{writeError(w,500,"message_stats_failed");return};writeJSON(w,200,out)
}
func parseBounded(raw string,fallback,min,max int)int{if raw==""{return fallback};n,err:=strconv.Atoi(raw);if err!=nil||n<min{return fallback};if n>max{return max};return n}
func writeError(w http.ResponseWriter,status int,code string){writeJSON(w,status,map[string]string{"error":code})}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
