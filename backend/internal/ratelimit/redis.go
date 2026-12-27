package ratelimit

import (
 "crypto/sha256"
 "encoding/hex"
 "net"
 "net/http"
 "strings"
 "strconv"
 "time"

 "github.com/redis/go-redis/v9"
)

type Limiter struct{Client *redis.Client;Limit int;Window time.Duration}
func(l Limiter)Middleware(next http.Handler)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if l.Client==nil{http.Error(w,"rate limit service unavailable",http.StatusServiceUnavailable);return}
  limit:=l.Limit;if limit<=0{limit=20};window:=l.Window;if window<=0{window=time.Minute}
  ip:=clientIP(r);sum:=sha256.Sum256([]byte(ip));key:="radmandm:ratelimit:auth:"+hex.EncodeToString(sum[:])
  ctx:=r.Context();count,err:=l.Client.Incr(ctx,key).Result();if err!=nil{http.Error(w,"rate limit service unavailable",http.StatusServiceUnavailable);return}
  if count==1{if err:=l.Client.Expire(ctx,key,window).Err();err!=nil{http.Error(w,"rate limit service unavailable",http.StatusServiceUnavailable);return}}
  if count>int64(limit){w.Header().Set("Retry-After",strconv.Itoa(max(1,int(window.Seconds()))));http.Error(w,"too many requests",http.StatusTooManyRequests);return}
  next.ServeHTTP(w,r)
 })
}
func clientIP(r *http.Request)string{
 // X-Real-IP is set by the trusted reverse proxy in the deployment topology.
 if value:=strings.TrimSpace(r.Header.Get("X-Real-IP"));value!=""{return value}
 host,_,err:=net.SplitHostPort(r.RemoteAddr);if err==nil{return host};return r.RemoteAddr
}
