package instagram

import (
 "context"
 "database/sql"
 "encoding/json"
 "fmt"
 "log/slog"
 "net/http"
 "net/url"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/secure"
)

type refreshResult struct { AccessToken string `json:"access_token"`; ExpiresIn int64 `json:"expires_in"`; TokenType string `json:"token_type"` }

func RunTokenRefresher(ctx context.Context,db *sql.DB,key []byte,version string,logger *slog.Logger){
 if len(key)!=32{return}
 ticker:=time.NewTicker(6*time.Hour);defer ticker.Stop()
 refreshDueTokens(ctx,db,key,version,logger)
 for{select{case<-ctx.Done():return;case<-ticker.C:refreshDueTokens(ctx,db,key,version,logger)}}
}
func refreshDueTokens(ctx context.Context,db *sql.DB,key []byte,version string,logger *slog.Logger){
 rows,err:=db.QueryContext(ctx,`SELECT id::text,token_ciphertext FROM instagram_accounts WHERE status='connected' AND token_ciphertext IS NOT NULL AND token_expires_at<=now()+interval '10 days' AND token_expires_at>now() ORDER BY token_expires_at LIMIT 100`)
 if err!=nil{logger.Error("could not list Instagram tokens for refresh","error",err);return}
 type accountToken struct{id string;ciphertext []byte};items:=make([]accountToken,0)
 for rows.Next(){var item accountToken;if err:=rows.Scan(&item.id,&item.ciphertext);err!=nil{rows.Close();logger.Error("could not read token refresh candidate","error",err);return};items=append(items,item)}
 if err:=rows.Err();err!=nil{rows.Close();logger.Error("token refresh candidate iteration failed","error",err);return};rows.Close()
 for _,item:=range items{
  if ctx.Err()!=nil{return}
  token,err:=secure.Decrypt(key,item.ciphertext);if err!=nil{logger.Error("Instagram token decryption failed","account_id",item.id);markReauthorization(ctx,db,item.id);continue}
  refreshed,err:=refreshInstagramToken(ctx,string(token),version)
  if err!=nil{logger.Warn("Instagram token refresh failed; account requires attention","account_id",item.id);markReauthorization(ctx,db,item.id);continue}
  encrypted,err:=secure.Encrypt(key,[]byte(refreshed.AccessToken));if err!=nil{logger.Error("could not encrypt refreshed Instagram token","account_id",item.id);continue}
  expiry:=time.Now().Add(time.Duration(refreshed.ExpiresIn)*time.Second);if refreshed.ExpiresIn<=0{markReauthorization(ctx,db,item.id);continue}
  if _,err=db.ExecContext(ctx,`UPDATE instagram_accounts SET token_ciphertext=$2,token_expires_at=$3,status='connected',updated_at=now() WHERE id=$1`,item.id,encrypted,expiry);err!=nil{logger.Error("could not persist refreshed Instagram token","account_id",item.id,"error",err)}
 }
}
func refreshInstagramToken(ctx context.Context,token,version string)(refreshResult,error){
 if version==""{version="v27.0"}
 q:=url.Values{"grant_type":{"ig_refresh_token"},"access_token":{token}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"https://graph.instagram.com/"+version+"/refresh_access_token?"+q.Encode(),nil);if err!=nil{return refreshResult{},err}
 client:=&http.Client{Timeout:15*time.Second};resp,err:=client.Do(req);if err!=nil{return refreshResult{},err};defer resp.Body.Close()
 if resp.StatusCode<200||resp.StatusCode>=300{return refreshResult{},fmt.Errorf("Meta token refresh returned HTTP %d",resp.StatusCode)}
 var result refreshResult;if err:=json.NewDecoder(http.MaxBytesReader(nil,resp.Body,1<<20)).Decode(&result);err!=nil{return refreshResult{},err};if result.AccessToken==""||result.ExpiresIn<=0{return refreshResult{},fmt.Errorf("Meta returned incomplete refreshed token")};return result,nil
}
func markReauthorization(ctx context.Context,db *sql.DB,id string){_,_=db.ExecContext(ctx,`UPDATE instagram_accounts SET status='reauthorization_required',updated_at=now() WHERE id=$1`,id)}
