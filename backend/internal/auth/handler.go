package auth

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
)

type contextKey string
const userIDKey contextKey = "radmandm.user_id"

type Handler struct { Service Service }
type credentials struct { Email string `json:"email"`; Password string `json:"password"`; DisplayName string `json:"displayName"`; RefreshToken string `json:"refreshToken"` }

func (h Handler) Register(mux *http.ServeMux){
 mux.HandleFunc("POST /api/v1/auth/register",h.register)
 mux.HandleFunc("POST /api/v1/auth/login",h.login)
 mux.HandleFunc("POST /api/v1/auth/refresh",h.refresh)
 mux.HandleFunc("POST /api/v1/auth/logout",h.logout)
 mux.Handle("GET /api/v1/auth/me",h.RequireAuth(http.HandlerFunc(h.me)))
}
func (h Handler) register(w http.ResponseWriter,r *http.Request){ var in credentials; if !decode(w,r,&in){return}; if h.Service.DB==nil{writeError(w,503,"service_unavailable");return}; ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second); defer cancel(); pair,err:=h.Service.Register(ctx,in.Email,in.Password,in.DisplayName); if err!=nil { if strings.Contains(strings.ToLower(err.Error()),"duplicate key") || strings.Contains(strings.ToLower(err.Error()),"unique constraint") {writeError(w,409,"email_already_registered")} else if strings.Contains(err.Error(),"required") || strings.Contains(err.Error(),"between") {writeError(w,400,err.Error())} else {writeError(w,500,"registration_failed")} ; return }; writeJSON(w,201,pair) }
func (h Handler) login(w http.ResponseWriter,r *http.Request){ var in credentials; if !decode(w,r,&in){return}; if h.Service.DB==nil{writeError(w,503,"service_unavailable");return}; ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second); defer cancel(); pair,err:=h.Service.Login(ctx,in.Email,in.Password); if err!=nil { if errors.Is(err,ErrInvalidCredentials){writeError(w,401,"invalid_credentials")}else{writeError(w,500,"login_failed")};return }; writeJSON(w,200,pair) }
func (h Handler) refresh(w http.ResponseWriter,r *http.Request){ var in credentials; if !decode(w,r,&in){return}; if h.Service.DB==nil{writeError(w,503,"service_unavailable");return}; ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second); defer cancel(); pair,err:=h.Service.Refresh(ctx,in.RefreshToken); if err!=nil {writeError(w,401,"invalid_refresh_token");return}; writeJSON(w,200,pair) }
func (h Handler) logout(w http.ResponseWriter,r *http.Request){ var in credentials; if !decode(w,r,&in){return}; if h.Service.DB!=nil {ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second); defer cancel(); if err:=h.Service.Logout(ctx,in.RefreshToken);err!=nil{writeError(w,500,"logout_failed");return}}; w.WriteHeader(http.StatusNoContent) }
func (h Handler) me(w http.ResponseWriter,r *http.Request){ id,_:=r.Context().Value(userIDKey).(string); var u User; ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second); defer cancel(); if err:=h.Service.DB.QueryRowContext(ctx,`SELECT id::text,email,display_name FROM users WHERE id=$1 AND deleted_at IS NULL`,id).Scan(&u.ID,&u.Email,&u.DisplayName);err!=nil{writeError(w,404,"user_not_found");return}; writeJSON(w,200,u) }
func (h Handler) RequireAuth(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){header:=r.Header.Get("Authorization"); if !strings.HasPrefix(header,"Bearer "){writeError(w,401,"authentication_required");return}; id,err:=h.Service.VerifyAccess(strings.TrimPrefix(header,"Bearer "));if err!=nil{writeError(w,401,"invalid_access_token");return};next.ServeHTTP(w,r.WithContext(context.WithValue(r.Context(),userIDKey,id)))})}
func decode(w http.ResponseWriter,r *http.Request,dst any)bool{r.Body=http.MaxBytesReader(w,r.Body,16<<10); dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();if err:=dec.Decode(dst);err!=nil{writeError(w,400,"invalid_request_body");return false};return true}
func writeError(w http.ResponseWriter,status int,code string){writeJSON(w,status,map[string]string{"error":code})}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
