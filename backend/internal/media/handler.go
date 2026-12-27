package media

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "io"
 "mime"
 "net/http"
 
 "path"
 "strings"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/objectstore"
)

type Handler struct{DB *sql.DB;StorageRoot,PublicBaseURL string;Storage objectstore.Store}
func(h Handler)store()objectstore.Store{if h.Storage!=nil{return h.Storage};return objectstore.Local{Root:h.StorageRoot}}
type createLinkRequest struct{ExpiresInHours int `json:"expiresInHours"`;MaxDownloads *int `json:"maxDownloads"`}
func(h Handler)Register(mux *http.ServeMux,requireAuth func(http.Handler)http.Handler){
 mux.Handle("GET /api/v1/media",requireAuth(http.HandlerFunc(h.list)))
 mux.Handle("GET /api/v1/media/{id}",requireAuth(http.HandlerFunc(h.detail)))
 mux.Handle("DELETE /api/v1/media/{id}",requireAuth(http.HandlerFunc(h.delete)))
 mux.Handle("POST /api/v1/media/{id}/generate-link",requireAuth(http.HandlerFunc(h.generateLink)))
 mux.Handle("GET /api/v1/media/{id}/links",requireAuth(http.HandlerFunc(h.links)))
 mux.Handle("DELETE /api/v1/media/{id}/links/{linkId}",requireAuth(http.HandlerFunc(h.revokeLink)))
 mux.HandleFunc("GET /downloads/{token}",h.download)
}
func(h Handler)list(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT id::text,media_kind,mime_type,file_size_bytes,checksum_sha256,created_at FROM media_files WHERE user_id=$1 AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 100`,userID)
 if err!=nil{writeError(w,500,"media_query_failed");return};defer rows.Close()
 type item struct{ID string `json:"id"`;Kind string `json:"kind"`;MimeType string `json:"mimeType"`;Size int64 `json:"sizeBytes"`;Checksum string `json:"checksumSha256"`;CreatedAt time.Time `json:"createdAt"`}
 items:=make([]item,0);for rows.Next(){var v item;if err:=rows.Scan(&v.ID,&v.Kind,&v.MimeType,&v.Size,&v.Checksum,&v.CreatedAt);err!=nil{writeError(w,500,"media_read_failed");return};items=append(items,v)}
 if err:=rows.Err();err!=nil{writeError(w,500,"media_read_failed");return};writeJSON(w,200,map[string]any{"items":items})
}
func(h Handler)detail(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 var v struct{ID string `json:"id"`;Kind string `json:"kind"`;MimeType string `json:"mimeType"`;Size int64 `json:"sizeBytes"`;Checksum string `json:"checksumSha256"`;CreatedAt time.Time `json:"createdAt"`}
 err:=h.DB.QueryRowContext(ctx,`SELECT id::text,media_kind,mime_type,file_size_bytes,checksum_sha256,created_at FROM media_files WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL`,r.PathValue("id"),userID).Scan(&v.ID,&v.Kind,&v.MimeType,&v.Size,&v.Checksum,&v.CreatedAt)
 if err==sql.ErrNoRows{writeError(w,404,"media_not_found");return};if err!=nil{writeError(w,500,"media_query_failed");return};writeJSON(w,200,v)
}
func(h Handler)generateLink(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());r.Body=http.MaxBytesReader(w,r.Body,4096);var in createLinkRequest
 if r.Body!=nil{if err:=json.NewDecoder(r.Body).Decode(&in);err!=nil&&err!=io.EOF{writeError(w,400,"invalid_request_body");return}}
 hours:=in.ExpiresInHours;if hours==0{hours=24};if hours<1||hours>168{writeError(w,400,"expiresInHours_must_be_between_1_and_168");return}
 if in.MaxDownloads!=nil&&(*in.MaxDownloads<1||*in.MaxDownloads>1000){writeError(w,400,"maxDownloads_must_be_between_1_and_1000");return}
 raw:=make([]byte,32);if _,err:=rand.Read(raw);err!=nil{writeError(w,500,"link_generation_failed");return};token:=base64.RawURLEncoding.EncodeToString(raw);hash:=sha256.Sum256([]byte(token))
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel();expires:=time.Now().Add(time.Duration(hours)*time.Hour)
 var linkID string;err:=h.DB.QueryRowContext(ctx,`INSERT INTO download_links(user_id,media_file_id,token_hash,expires_at,max_downloads) SELECT $1,id,$2,$3,$4 FROM media_files WHERE id=$5 AND user_id=$1 AND deleted_at IS NULL RETURNING id::text`,userID,hash[:],expires,in.MaxDownloads,r.PathValue("id")).Scan(&linkID)
 if err==sql.ErrNoRows{writeError(w,404,"media_not_found");return};if err!=nil{writeError(w,500,"link_generation_failed");return}
 base:=strings.TrimRight(h.PublicBaseURL,"/");if base==""{base="http://"+r.Host}
 writeJSON(w,201,map[string]any{"id":linkID,"url":base+"/downloads/"+token,"expiresAt":expires,"maxDownloads":in.MaxDownloads})
}
func(h Handler)links(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT id::text,expires_at,max_downloads,download_count,revoked_at,last_accessed_at,created_at FROM download_links WHERE user_id=$1 AND media_file_id=$2 ORDER BY created_at DESC`,userID,r.PathValue("id"))
 if err!=nil{writeError(w,500,"links_query_failed");return};defer rows.Close()
 type item struct{ID string `json:"id"`;ExpiresAt time.Time `json:"expiresAt"`;MaxDownloads *int `json:"maxDownloads"`;DownloadCount int `json:"downloadCount"`;RevokedAt *time.Time `json:"revokedAt"`;LastAccessedAt *time.Time `json:"lastAccessedAt"`;CreatedAt time.Time `json:"createdAt"`}
 items:=make([]item,0);for rows.Next(){var v item;if err:=rows.Scan(&v.ID,&v.ExpiresAt,&v.MaxDownloads,&v.DownloadCount,&v.RevokedAt,&v.LastAccessedAt,&v.CreatedAt);err!=nil{writeError(w,500,"links_read_failed");return};items=append(items,v)}
 if err:=rows.Err();err!=nil{writeError(w,500,"links_read_failed");return};writeJSON(w,200,map[string]any{"items":items})
}
func(h Handler)delete(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 tx,err:=h.DB.BeginTx(ctx,nil);if err!=nil{writeError(w,500,"media_delete_failed");return};defer tx.Rollback()
 var key string;var size int64
 err=tx.QueryRowContext(ctx,`SELECT storage_key,file_size_bytes FROM media_files WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL FOR UPDATE`,r.PathValue("id"),userID).Scan(&key,&size)
 if err==sql.ErrNoRows{writeError(w,404,"media_not_found");return};if err!=nil{writeError(w,500,"media_delete_failed");return}
 if _,err=tx.ExecContext(ctx,`UPDATE media_files SET deleted_at=now() WHERE id=$1 AND user_id=$2`,r.PathValue("id"),userID);err==nil{_,err=tx.ExecContext(ctx,`UPDATE download_links SET revoked_at=now() WHERE media_file_id=$1 AND user_id=$2 AND revoked_at IS NULL`,r.PathValue("id"),userID)}
 if err==nil{_,err=tx.ExecContext(ctx,`UPDATE storage_usage SET bytes_used=GREATEST(0,bytes_used-$2),updated_at=now() WHERE user_id=$1`,userID,size)}
 if err==nil{_,err=tx.ExecContext(ctx,`INSERT INTO media_object_deletions(media_file_id,storage_key,available_at) VALUES($1,$2,now()+interval '10 minutes') ON CONFLICT(storage_key) DO NOTHING`,r.PathValue("id"),key)}
 if err==nil{_,err=tx.ExecContext(ctx,`INSERT INTO audit_logs(user_id,action,resource_type,resource_id,metadata) VALUES($1,'media.deleted','media_file',$2,jsonb_build_object('fileSizeBytes',$3))`,userID,r.PathValue("id"),size)}
 if err!=nil{writeError(w,500,"media_delete_failed");return};if err=tx.Commit();err!=nil{writeError(w,500,"media_delete_failed");return}
 // The database tombstone and cleanup task commit together; the worker retries object deletion.
 w.WriteHeader(http.StatusAccepted)
}
func(h Handler)revokeLink(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 res,err:=h.DB.ExecContext(ctx,`UPDATE download_links SET revoked_at=now() WHERE id=$1 AND media_file_id=$2 AND user_id=$3 AND revoked_at IS NULL`,r.PathValue("linkId"),r.PathValue("id"),userID)
 if err!=nil{writeError(w,500,"link_revoke_failed");return};n,_:=res.RowsAffected();if n==0{writeError(w,404,"link_not_found");return}
 _,_=h.DB.ExecContext(ctx,`INSERT INTO audit_logs(user_id,action,resource_type,resource_id) VALUES($1,'download_link.revoked','download_link',$2)`,userID,r.PathValue("linkId"))
 w.WriteHeader(http.StatusNoContent)
}
func(h Handler)download(w http.ResponseWriter,r *http.Request){
 if h.DB==nil{http.Error(w,"download service unavailable",http.StatusServiceUnavailable);return}
 token:=r.PathValue("token");if token==""{http.NotFound(w,r);return};hash:=sha256.Sum256([]byte(token));ctx,cancel:=context.WithTimeout(r.Context(),5*time.Minute);defer cancel()
 tx,err:=h.DB.BeginTx(ctx,nil);if err!=nil{http.Error(w,"download unavailable",503);return};defer tx.Rollback()
 var key,contentType string;var size int64
 err=tx.QueryRowContext(ctx,`SELECT f.storage_key,f.mime_type,f.file_size_bytes FROM download_links l JOIN media_files f ON f.id=l.media_file_id WHERE l.token_hash=$1 AND l.expires_at>now() AND l.revoked_at IS NULL AND f.deleted_at IS NULL AND (l.max_downloads IS NULL OR l.download_count<l.max_downloads) FOR UPDATE OF l`,hash[:]).Scan(&key,&contentType,&size)
 if err!=nil{http.NotFound(w,r);return}
 object,err:=h.store().Open(ctx,key);if err!=nil{http.Error(w,"download object unavailable",503);return};defer object.Close()
 if _,err=tx.ExecContext(ctx,`UPDATE download_links SET download_count=download_count+1,last_accessed_at=now() WHERE token_hash=$1`,hash[:]);err!=nil{http.Error(w,"download unavailable",503);return}
 if err=tx.Commit();err!=nil{http.Error(w,"download unavailable",503);return}
 w.Header().Set("Content-Type",contentType);w.Header().Set("Content-Length",fmt.Sprintf("%d",size));w.Header().Set("Content-Disposition",mime.FormatMediaType("attachment",map[string]string{"filename":path.Base(key)}));w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","private, no-store")
 if _,err=io.Copy(w,object);err!=nil{return}
}
func writeError(w http.ResponseWriter,status int,code string){writeJSON(w,status,map[string]string{"error":code})}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
