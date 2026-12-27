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
const refreshCookieName = "radman_refresh"

type Handler struct { Service Service; SecureCookies bool }
type credentials struct { Email string `json:"email"`; Password string `json:"password"`; DisplayName string `json:"displayName"` }

func (h Handler) Register(mux *http.ServeMux){
 mux.HandleFunc("POST /api/v1/auth/register",h.register)
 mux.HandleFunc("POST /api/v1/auth/login",h.login)
 mux.HandleFunc("POST /api/v1/auth/refresh",h.refresh)
 mux.HandleFunc("POST /api/v1/auth/logout",h.logout)
 mux.Handle("GET /api/v1/auth/me",h.RequireAuth(http.HandlerFunc(h.me)))
}
func (h Handler) register(w http.ResponseWriter,r *http.Request){
 var in credentials;if !decode(w,r,&in){return};if h.Service.DB==nil{writeError(w,503,"service_unavailable");return}
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel();pair,err:=h.Service.Register(ctx,in.Email,in.Password,in.DisplayName)
 if err!=nil{msg:=strings.ToLower(err.Error());if strings.Contains(msg,"duplicate key")||strings.Contains(msg,"unique constraint"){writeError(w,409,"email_already_registered")}else if strings.Contains(msg,"required")||strings.Contains(msg,"between"){writeError(w,400,err.Error())}else{writeError(w,500,"registration_failed")};return}
 h.writeTokenPair(w,http.StatusCreated,pair)
}
func (h Handler) login(w http.ResponseWriter,r *http.Request){
 var in credentials;if !decode(w,r,&in){return};if h.Service.DB==nil{writeError(w,503,"service_unavailable");return}
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel();pair,err:=h.Service.Login(ctx,in.Email,in.Password)
 if err!=nil{if errors.Is(err,ErrInvalidCredentials){writeError(w,401,"invalid_credentials")}else{writeError(w,500,"login_failed")};return};h.writeTokenPair(w,http.StatusOK,pair)
}
func (h Handler) refresh(w http.ResponseWriter,r *http.Request){
 if h.Service.DB==nil{writeError(w,503,"service_unavailable");return};cookie,err:=r.Cookie(refreshCookieName);if err!=nil{writeError(w,401,"invalid_refresh_token");return}
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel();pair,err:=h.Service.Refresh(ctx,cookie.Value);if err!=nil{h.clearRefreshCookie(w);writeError(w,401,"invalid_refresh_token");return};h.writeTokenPair(w,http.StatusOK,pair)
}
func (h Handler) logout(w http.ResponseWriter,r *http.Request){
 if cookie,err:=r.Cookie(refreshCookieName);err==nil&&h.Service.DB!=nil{ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel();if err:=h.Service.Logout(ctx,cookie.Value);err!=nil{writeError(w,500,"logout_failed");return}}
 h.clearRefreshCookie(w);w.WriteHeader(http.StatusNoContent)
}
func (h Handler) writeTokenPair(w http.ResponseWriter,status int,pair TokenPair){
 ttl:=h.Service.RefreshTTL;if ttl<=0{ttl=30*24*time.Hour}
 http.SetCookie(w,&http.Cookie{Name:refreshCookieName,Value:pair.RefreshToken,Path:"/api/v1/auth",HttpOnly:true,Secure:h.SecureCookies,SameSite:http.SameSiteStrictMode,Expires:time.Now().Add(ttl),MaxAge:int(ttl.Seconds())})
 pair.RefreshToken=""
 writeJSON(w,status,pair)
}
func (h Handler) clearRefreshCookie(w http.ResponseWriter){http.SetCookie(w,&http.Cookie{Name:refreshCookieName,Value:"",Path:"/api/v1/auth",HttpOnly:true,Secure:h.SecureCookies,SameSite:http.SameSiteStrictMode,MaxAge:-1,Expires:time.Unix(1,0)})}
func (h Handler) me(w http.ResponseWriter,r *http.Request){
 id:=r.Context().Value(userIDKey).(string);var u User;ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 if err:=h.Service.DB.QueryRowContext(ctx,`SELECT id::text,email,display_name FROM users WHERE id=$1 AND deleted_at IS NULL`,id).Scan(&u.ID,&u.Email,&u.DisplayName);err!=nil{writeError(w,404,"user_not_found");return};writeJSON(w,200,u)
}
func (h Handler) RequireAuth(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){header:=r.Header.Get("Authorization");if !strings.HasPrefix(header,"Bearer "){writeError(w,401,"authentication_required");return};id,err:=h.Service.VerifyAccess(strings.TrimPrefix(header,"Bearer "));if err!=nil{writeError(w,401,"invalid_access_token");return};next.ServeHTTP(w,r.WithContext(context.WithValue(r.Context(),userIDKey,id)))})}
func decode(w http.ResponseWriter,r *http.Request,dst any)bool{r.Body=http.MaxBytesReader(w,r.Body,16<<10);dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();if err:=dec.Decode(dst);err!=nil{writeError(w,400,"invalid_request_body");return false};return true}
func writeError(w http.ResponseWriter,status int,code string){writeJSON(w,status,map[string]string{"error":code})}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
