package auth

import (
 "context"
 "crypto/hmac"
 "crypto/pbkdf2"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "net/mail"
 "strings"
 "time"
)

const passwordIterations = 600000
var ErrInvalidCredentials = errors.New("invalid email or password")

type User struct { ID string `json:"id"`; Email string `json:"email"`; DisplayName string `json:"displayName"` }
type TokenPair struct { AccessToken string `json:"accessToken"`; RefreshToken string `json:"refreshToken"`; TokenType string `json:"tokenType"`; ExpiresIn int64 `json:"expiresIn"`; User User `json:"user"` }
type Service struct { DB *sql.DB; Secret []byte; Issuer string; AccessTTL, RefreshTTL time.Duration }
type claims struct { Issuer string `json:"iss"`; Subject string `json:"sub"`; IssuedAt int64 `json:"iat"`; ExpiresAt int64 `json:"exp"`; TokenID string `json:"jti"` }

func (s Service) Register(ctx context.Context,email,password,displayName string)(TokenPair,error){
 email=strings.ToLower(strings.TrimSpace(email)); parsed,err:=mail.ParseAddress(email); if err!=nil || parsed.Address!=email || len(email)>254 { return TokenPair{},fmt.Errorf("valid email is required") }
 if len(password)<12 || len(password)>128 { return TokenPair{},fmt.Errorf("password must be between 12 and 128 characters") }
 if len(s.Secret)<32 { return TokenPair{},fmt.Errorf("JWT signing secret must contain at least 32 bytes") }
 hash,err:=hashPassword(password); if err!=nil{return TokenPair{},err}
 tx,err:=s.DB.BeginTx(ctx,nil); if err!=nil{return TokenPair{},err}; defer tx.Rollback()
 var u User
 err=tx.QueryRowContext(ctx,`INSERT INTO users(email,password_hash,display_name) VALUES($1,$2,$3) RETURNING id::text,email,display_name`,email,hash,strings.TrimSpace(displayName)).Scan(&u.ID,&u.Email,&u.DisplayName)
 if err!=nil{return TokenPair{},err}
 pair,err:=s.issue(ctx,tx,u); if err!=nil{return TokenPair{},err}
 if err=tx.Commit(); err!=nil{return TokenPair{},err}; return pair,nil
}
func (s Service) Login(ctx context.Context,email,password string)(TokenPair,error){
 var u User; var encoded string
 err:=s.DB.QueryRowContext(ctx,`SELECT id::text,email,display_name,password_hash FROM users WHERE email=$1 AND deleted_at IS NULL`,strings.ToLower(strings.TrimSpace(email))).Scan(&u.ID,&u.Email,&u.DisplayName,&encoded)
 if err!=nil || len(password)>128 || !verifyPassword(password,encoded) { return TokenPair{},ErrInvalidCredentials }
 tx,err:=s.DB.BeginTx(ctx,nil); if err!=nil{return TokenPair{},err}; defer tx.Rollback()
 pair,err:=s.issue(ctx,tx,u); if err!=nil{return TokenPair{},err}; if err=tx.Commit();err!=nil{return TokenPair{},err}; return pair,nil
}
func (s Service) Refresh(ctx context.Context,raw string)(TokenPair,error){
 if raw=="" { return TokenPair{},ErrInvalidCredentials }; hash:=sha256.Sum256([]byte(raw))
 tx,err:=s.DB.BeginTx(ctx,nil); if err!=nil{return TokenPair{},err}; defer tx.Rollback()
 var u User
 err=tx.QueryRowContext(ctx,`SELECT u.id::text,u.email,u.display_name FROM refresh_tokens t JOIN users u ON u.id=t.user_id WHERE t.token_hash=$1 AND t.revoked_at IS NULL AND t.expires_at>now() AND u.deleted_at IS NULL FOR UPDATE OF t`,hash[:]).Scan(&u.ID,&u.Email,&u.DisplayName)
 if err!=nil{return TokenPair{},ErrInvalidCredentials}
 if _,err=tx.ExecContext(ctx,`UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`,hash[:]);err!=nil{return TokenPair{},err}
 pair,err:=s.issue(ctx,tx,u); if err!=nil{return TokenPair{},err}; if err=tx.Commit();err!=nil{return TokenPair{},err}; return pair,nil
}
func (s Service) Logout(ctx context.Context,raw string)error{
 if raw=="" { return nil }; hash:=sha256.Sum256([]byte(raw)); _,err:=s.DB.ExecContext(ctx,`UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`,hash[:]); return err
}
func (s Service) issue(ctx context.Context,tx *sql.Tx,u User)(TokenPair,error){
 now:=time.Now().UTC(); accessTTL:=s.AccessTTL; if accessTTL<=0 {accessTTL=15*time.Minute}; refreshTTL:=s.RefreshTTL; if refreshTTL<=0 {refreshTTL=30*24*time.Hour}
 jti:=make([]byte,16); if _,err:=rand.Read(jti);err!=nil{return TokenPair{},err}
 c:=claims{Issuer:s.Issuer,Subject:u.ID,IssuedAt:now.Unix(),ExpiresAt:now.Add(accessTTL).Unix(),TokenID:base64.RawURLEncoding.EncodeToString(jti)}
 head,_:=json.Marshal(map[string]string{"alg":"HS256","typ":"JWT"}); body,_:=json.Marshal(c); unsigned:=base64.RawURLEncoding.EncodeToString(head)+"."+base64.RawURLEncoding.EncodeToString(body)
 mac:=hmac.New(sha256.New,s.Secret); _,_=mac.Write([]byte(unsigned)); access:=unsigned+"."+base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
 refreshBytes:=make([]byte,32); if _,err:=rand.Read(refreshBytes);err!=nil{return TokenPair{},err}; refresh:=base64.RawURLEncoding.EncodeToString(refreshBytes); hash:=sha256.Sum256([]byte(refresh))
 if _,err:=tx.ExecContext(ctx,`INSERT INTO refresh_tokens(user_id,token_hash,expires_at) VALUES($1,$2,$3)`,u.ID,hash[:],now.Add(refreshTTL));err!=nil{return TokenPair{},err}
 return TokenPair{AccessToken:access,RefreshToken:refresh,TokenType:"Bearer",ExpiresIn:int64(accessTTL.Seconds()),User:u},nil
}
func (s Service) VerifyAccess(raw string)(string,error){
 parts:=strings.Split(raw,"."); if len(parts)!=3{return "",ErrInvalidCredentials}
 header,err:=base64.RawURLEncoding.DecodeString(parts[0]); if err!=nil{return "",ErrInvalidCredentials}; var h struct{Alg string `json:"alg"`; Typ string `json:"typ"`}; if json.Unmarshal(header,&h)!=nil||h.Alg!="HS256"||h.Typ!="JWT"{return "",ErrInvalidCredentials}
 unsigned:=parts[0]+"."+parts[1]; sig,err:=base64.RawURLEncoding.DecodeString(parts[2]); if err!=nil{return "",ErrInvalidCredentials}
 mac:=hmac.New(sha256.New,s.Secret); _,_=mac.Write([]byte(unsigned)); if !hmac.Equal(sig,mac.Sum(nil)){return "",ErrInvalidCredentials}
 payload,err:=base64.RawURLEncoding.DecodeString(parts[1]); if err!=nil{return "",ErrInvalidCredentials}
 var c claims; if json.Unmarshal(payload,&c)!=nil || c.Subject=="" || c.Issuer!=s.Issuer || c.ExpiresAt<=time.Now().Unix(){return "",ErrInvalidCredentials}
 return c.Subject,nil
}
func hashPassword(password string)(string,error){
 salt:=make([]byte,16); if _,err:=rand.Read(salt);err!=nil{return "",err}; key,err:=pbkdf2.Key(sha256.New,password,salt,passwordIterations,32); if err!=nil{return "",err}
 return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s",passwordIterations,base64.RawURLEncoding.EncodeToString(salt),base64.RawURLEncoding.EncodeToString(key)),nil
}
func verifyPassword(password,encoded string)bool{
 p:=strings.Split(encoded,"$"); if len(p)!=4 || p[0]!="pbkdf2-sha256" {return false}; var iterations int; if _,err:=fmt.Sscanf(p[1],"%d",&iterations);err!=nil || iterations<100000 || iterations>2000000{return false}
 salt,err:=base64.RawURLEncoding.DecodeString(p[2]); if err!=nil || len(salt)<16{return false}; expected,err:=base64.RawURLEncoding.DecodeString(p[3]); if err!=nil || len(expected)!=32{return false}
 actual,err:=pbkdf2.Key(sha256.New,password,salt,iterations,len(expected)); if err!=nil{return false}; return subtle.ConstantTimeCompare(actual,expected)==1
}
