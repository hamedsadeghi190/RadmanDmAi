package config

import (
 "fmt"
 "os"
 "strconv"
 "strings"
 "time"
)

type Config struct {
 Environment string
 HTTPAddr string
 DatabaseURL string
 MetaAppSecret string
 MetaWebhookVerifyToken string
 JWTSecret string
 JWTIssuer string
 AccessTokenTTL time.Duration
 RefreshTokenTTL time.Duration
 MaxWebhookBodyBytes int64
 ReadTimeout time.Duration
 WriteTimeout time.Duration
 ShutdownTimeout time.Duration
}

func Load()(Config,error){
 c:=Config{
  Environment:get("APP_ENV","development"), HTTPAddr:":"+get("API_PORT","8080"),
  DatabaseURL:strings.TrimSpace(os.Getenv("DATABASE_URL")),
  MetaAppSecret:strings.TrimSpace(os.Getenv("META_APP_SECRET")),
  MetaWebhookVerifyToken:strings.TrimSpace(os.Getenv("META_WEBHOOK_VERIFY_TOKEN")),
  JWTSecret:get("JWT_SECRET","local-development-secret-change-this-before-deploying-32bytes"),
  JWTIssuer:get("JWT_ISSUER","radmandm"), AccessTokenTTL:15*time.Minute, RefreshTokenTTL:30*24*time.Hour,
  MaxWebhookBodyBytes:1<<20, ReadTimeout:10*time.Second, WriteTimeout:15*time.Second, ShutdownTimeout:15*time.Second,
 }
 if raw:=os.Getenv("MAX_WEBHOOK_BODY_BYTES");raw!="" { n,err:=strconv.ParseInt(raw,10,64);if err!=nil||n<1024||n>10<<20{return Config{},fmt.Errorf("MAX_WEBHOOK_BODY_BYTES must be between 1024 and 10485760")};c.MaxWebhookBodyBytes=n }
 if raw:=os.Getenv("JWT_ACCESS_TTL");raw!="" { d,err:=time.ParseDuration(raw);if err!=nil||d<time.Minute||d>time.Hour{return Config{},fmt.Errorf("JWT_ACCESS_TTL must be between 1m and 1h")};c.AccessTokenTTL=d }
 if raw:=os.Getenv("JWT_REFRESH_TTL");raw!="" { d,err:=time.ParseDuration(raw);if err!=nil||d<time.Hour||d>90*24*time.Hour{return Config{},fmt.Errorf("JWT_REFRESH_TTL must be between 1h and 2160h")};c.RefreshTokenTTL=d }
 if c.Environment=="production"&&(c.DatabaseURL==""||c.MetaAppSecret==""||c.MetaWebhookVerifyToken==""||len(c.JWTSecret)<32){return Config{},fmt.Errorf("DATABASE_URL, META_APP_SECRET, META_WEBHOOK_VERIFY_TOKEN and a 32-byte JWT_SECRET are required in production")}
 if len(c.JWTSecret)<32{return Config{},fmt.Errorf("JWT_SECRET must contain at least 32 bytes")}
 return c,nil
}
func get(k,fallback string)string{if v:=strings.TrimSpace(os.Getenv(k));v!=""{return v};return fallback}
