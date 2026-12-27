package instagram

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/secure"
)

type Config struct { AppID,AppSecret,RedirectURI,GraphVersion,FrontendURL string; EncryptionKey []byte }
type Handler struct { DB *sql.DB; Config Config; Client *http.Client }
type tokenResponse struct { AccessToken string `json:"access_token"`; ExpiresIn int64 `json:"expires_in"`; TokenType string `json:"token_type"` }
type profileResponse struct { UserID string `json:"user_id"`; ID string `json:"id"`; Username string `json:"username"`; AccountType string `json:"account_type"` }

func (h Handler) Register(mux *http.ServeMux,requireAuth func(http.Handler)http.Handler){
 mux.Handle("GET /api/v1/instagram/connect",requireAuth(http.HandlerFunc(h.connect)))
 mux.HandleFunc("GET /api/v1/instagram/callback",h.callback)
 mux.Handle("GET /api/v1/instagram/accounts",requireAuth(http.HandlerFunc(h.accounts)))
 mux.Handle("DELETE /api/v1/instagram/accounts/{id}",requireAuth(http.HandlerFunc(h.disconnect)))
}
func (h Handler) connect(w http.ResponseWriter,r *http.Request){
 if h.DB==nil||h.Config.AppID==""||h.Config.RedirectURI==""||len(h.Config.EncryptionKey)!=32{http.Error(w,"Instagram integration is not configured",http.StatusServiceUnavailable);return}
 userID:=auth.UserIDFromContext(r.Context());if userID==""{http.Error(w,"unauthorized",401);return}
 raw:=make([]byte,32);if _,err:=rand.Read(raw);err!=nil{http.Error(w,"could not start authorization",500);return}
 state:=base64.RawURLEncoding.EncodeToString(raw);hash:=sha256.Sum256([]byte(state))
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 if _,err:=h.DB.ExecContext(ctx,`INSERT INTO instagram_oauth_states(state_hash,user_id,expires_at) VALUES($1,$2,$3)`,hash[:],userID,time.Now().Add(10*time.Minute));err!=nil{http.Error(w,"could not start authorization",500);return}
 q:=url.Values{};q.Set("client_id",h.Config.AppID);q.Set("redirect_uri",h.Config.RedirectURI);q.Set("response_type","code");q.Set("scope","instagram_business_basic,instagram_business_manage_messages");q.Set("state",state);q.Set("enable_fb_login","0");q.Set("force_authentication","1")
 writeJSON(w,http.StatusOK,map[string]string{"authorizationUrl":"https://www.instagram.com/oauth/authorize?"+q.Encode()})
}
func (h Handler) callback(w http.ResponseWriter,r *http.Request){
 if r.URL.Query().Get("error")!=""{http.Error(w,"Instagram authorization was not completed",http.StatusBadRequest);return}
 code,state:=r.URL.Query().Get("code"),r.URL.Query().Get("state")
 if code==""||state==""||h.DB==nil||h.Config.AppSecret==""||len(h.Config.EncryptionKey)!=32{http.Error(w,"invalid or incomplete OAuth callback",http.StatusBadRequest);return}
 hash:=sha256.Sum256([]byte(state));ctx,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
 var userID string
 err:=h.DB.QueryRowContext(ctx,`DELETE FROM instagram_oauth_states WHERE state_hash=$1 AND expires_at>now() RETURNING user_id::text`,hash[:]).Scan(&userID)
 if err!=nil{http.Error(w,"OAuth state is invalid or expired",http.StatusBadRequest);return}
 short,err:=h.exchangeCode(ctx,code);if err!=nil{http.Error(w,"Instagram token exchange failed",http.StatusBadGateway);return}
 long,err:=h.exchangeLongLived(ctx,short.AccessToken);if err!=nil{http.Error(w,"Instagram long-lived token exchange failed",http.StatusBadGateway);return}
 profile,err:=h.fetchProfile(ctx,long.AccessToken);if err!=nil{http.Error(w,"could not read authorized Instagram profile",http.StatusBadGateway);return}
 accountID:=profile.UserID;if accountID==""{accountID=profile.ID};if accountID==""{http.Error(w,"Instagram did not return an account identifier",http.StatusBadGateway);return}
 encrypted,err:=secure.Encrypt(h.Config.EncryptionKey,[]byte(long.AccessToken));if err!=nil{http.Error(w,"could not secure Instagram credentials",500);return}
 expires:=time.Now().Add(time.Duration(long.ExpiresIn)*time.Second);if long.ExpiresIn<=0{expires=time.Now().Add(50*24*time.Hour)}
 scopes:=[]string{"instagram_business_basic","instagram_business_manage_messages"}
 _,err=h.DB.ExecContext(ctx,`INSERT INTO instagram_accounts(user_id,instagram_user_id,username,account_type,status,scopes,token_ciphertext,token_expires_at,connected_at,updated_at) VALUES($1,$2,$3,$4,'connected',$5,$6,$7,now(),now()) ON CONFLICT(user_id,instagram_user_id) DO UPDATE SET username=EXCLUDED.username,account_type=EXCLUDED.account_type,status='connected',scopes=EXCLUDED.scopes,token_ciphertext=EXCLUDED.token_ciphertext,token_expires_at=EXCLUDED.token_expires_at,connected_at=now(),disconnected_at=NULL,updated_at=now()`,userID,accountID,profile.Username,profile.AccountType,scopes,encrypted,expires)
 if err!=nil{http.Error(w,"could not save Instagram account",500);return}
 if err=h.subscribe(ctx,accountID,long.AccessToken);err!=nil{_,_=h.DB.ExecContext(ctx,`UPDATE instagram_accounts SET status='subscription_required',updated_at=now() WHERE user_id=$1 AND instagram_user_id=$2`,userID,accountID)}
 if h.Config.FrontendURL!=""{http.Redirect(w,r,strings.TrimRight(h.Config.FrontendURL,"/")+"/dashboard?instagram=connected",http.StatusSeeOther);return}
 w.Header().Set("Content-Type","application/json");_=json.NewEncoder(w).Encode(map[string]string{"status":"connected","username":profile.Username})
}
func (h Handler) exchangeCode(ctx context.Context,code string)(tokenResponse,error){
 form:=url.Values{"client_id":{h.Config.AppID},"client_secret":{h.Config.AppSecret},"grant_type":{"authorization_code"},"redirect_uri":{h.Config.RedirectURI},"code":{code}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodPost,"https://api.instagram.com/oauth/access_token",strings.NewReader(form.Encode()));if err!=nil{return tokenResponse{},err};req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 var out tokenResponse;err=h.doJSON(req,&out);if err==nil&&out.AccessToken==""{err=errors.New("missing access token")};return out,err
}
func (h Handler) exchangeLongLived(ctx context.Context,token string)(tokenResponse,error){
 endpoint:="https://graph.instagram.com/access_token";q:=url.Values{"grant_type":{"ig_exchange"},"client_secret":{h.Config.AppSecret},"access_token":{token}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,endpoint+"?"+q.Encode(),nil);if err!=nil{return tokenResponse{},err};var out tokenResponse;err=h.doJSON(req,&out);if err==nil&&out.AccessToken==""{err=errors.New("missing long-lived token")};return out,err
}
func (h Handler) fetchProfile(ctx context.Context,token string)(profileResponse,error){
 q:=url.Values{"fields":{"user_id,username,account_type"},"access_token":{token}};req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"https://graph.instagram.com/"+h.version()+"/me?"+q.Encode(),nil);if err!=nil{return profileResponse{},err};var out profileResponse;err=h.doJSON(req,&out);return out,err
}
func (h Handler) subscribe(ctx context.Context,id,token string)error{
 q:=url.Values{"subscribed_fields":{"messages"},"access_token":{token}};req,err:=http.NewRequestWithContext(ctx,http.MethodPost,"https://graph.instagram.com/"+h.version()+"/"+url.PathEscape(id)+"/subscribed_apps?"+q.Encode(),nil);if err!=nil{return err};var out map[string]any;return h.doJSON(req,&out)
}
func (h Handler) doJSON(req *http.Request,dst any)error{
 client:=h.Client;if client==nil{client=&http.Client{Timeout:12*time.Second}}
 resp,err:=client.Do(req);if err!=nil{return err};defer resp.Body.Close();body,err:=io.ReadAll(io.LimitReader(resp.Body,1<<20));if err!=nil{return err}
 if resp.StatusCode<200||resp.StatusCode>=300{return fmt.Errorf("Meta API returned HTTP %d",resp.StatusCode)}
 if err=json.Unmarshal(body,dst);err!=nil{return err};return nil
}
func (h Handler) version()string{v:=strings.TrimSpace(h.Config.GraphVersion);if v==""{return "v27.0"};return v}
func (h Handler) accounts(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 rows,err:=h.DB.QueryContext(ctx,`SELECT id::text,instagram_user_id,username,account_type,status,scopes,token_expires_at,connected_at FROM instagram_accounts WHERE user_id=$1 AND disconnected_at IS NULL ORDER BY created_at DESC`,userID);if err!=nil{http.Error(w,"could not list accounts",500);return};defer rows.Close()
 type account struct{ID string `json:"id"`;InstagramUserID string `json:"instagramUserId"`;Username string `json:"username"`;AccountType string `json:"accountType"`;Status string `json:"status"`;Scopes []string `json:"scopes"`;TokenExpiresAt *time.Time `json:"tokenExpiresAt"`;ConnectedAt *time.Time `json:"connectedAt"`}
 result:=make([]account,0);for rows.Next(){var a account;if err:=rows.Scan(&a.ID,&a.InstagramUserID,&a.Username,&a.AccountType,&a.Status,&a.Scopes,&a.TokenExpiresAt,&a.ConnectedAt);err!=nil{http.Error(w,"could not read accounts",500);return};result=append(result,a)}
 if err:=rows.Err();err!=nil{http.Error(w,"could not read accounts",500);return};w.Header().Set("Content-Type","application/json");_=json.NewEncoder(w).Encode(map[string]any{"items":result})
}
func (h Handler) disconnect(w http.ResponseWriter,r *http.Request){
 userID:=auth.UserIDFromContext(r.Context());id:=r.PathValue("id");ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 res,err:=h.DB.ExecContext(ctx,`UPDATE instagram_accounts SET status='disconnected',token_ciphertext=NULL,disconnected_at=now(),updated_at=now() WHERE id=$1 AND user_id=$2 AND disconnected_at IS NULL`,id,userID);if err!=nil{http.Error(w,"could not disconnect account",500);return};n,_:=res.RowsAffected();if n==0{http.Error(w,"account not found",404);return};w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
