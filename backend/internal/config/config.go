package config

import (
 "fmt"
 "os"
 "strconv"
 "strings"
 "time"
)

type Config struct {
 Environment,HTTPAddr,DatabaseURL,RedisURL,RabbitMQURL string
 MetaAppID,MetaAppSecret,MetaRedirectURI,MetaGraphVersion,MetaTokenEncryptionKey,MetaWebhookVerifyToken string
 FrontendURL,StorageLocalPath,PublicDownloadBaseURL string
 JWTSecret,JWTIssuer string
 AccessTokenTTL,RefreshTokenTTL time.Duration
 MaxWebhookBodyBytes,MaxMediaFileBytes int64
 ReadTimeout,WriteTimeout,ShutdownTimeout time.Duration
}
func Load()(Config,error){
 environment:=get("APP_ENV","development");jwtSecret:=strings.TrimSpace(os.Getenv("JWT_SECRET"));if jwtSecret==""&&environment!="production"{jwtSecret="local-development-secret-change-this-before-deploying-32bytes"}
 c:=Config{
  Environment:environment,HTTPAddr:":"+get("API_PORT","8080"),DatabaseURL:strings.TrimSpace(os.Getenv("DATABASE_URL")),RedisURL:strings.TrimSpace(os.Getenv("REDIS_URL")),RabbitMQURL:strings.TrimSpace(os.Getenv("RABBITMQ_URL")),
  MetaAppID:strings.TrimSpace(os.Getenv("META_APP_ID")),MetaAppSecret:strings.TrimSpace(os.Getenv("META_APP_SECRET")),MetaRedirectURI:strings.TrimSpace(os.Getenv("META_REDIRECT_URI")),
  MetaGraphVersion:get("META_GRAPH_VERSION","v27.0"),MetaTokenEncryptionKey:strings.TrimSpace(os.Getenv("META_TOKEN_ENCRYPTION_KEY")),MetaWebhookVerifyToken:strings.TrimSpace(os.Getenv("META_WEBHOOK_VERIFY_TOKEN")),
  FrontendURL:get("FRONTEND_URL","http://localhost:8088"),StorageLocalPath:get("STORAGE_LOCAL_PATH","/app/data/media"),PublicDownloadBaseURL:get("PUBLIC_DOWNLOAD_BASE_URL","http://localhost:8080"),
  JWTSecret:jwtSecret,JWTIssuer:get("JWT_ISSUER","radmandm"),AccessTokenTTL:15*time.Minute,RefreshTokenTTL:30*24*time.Hour,
  MaxWebhookBodyBytes:1<<20,MaxMediaFileBytes:50<<20,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,ShutdownTimeout:15*time.Second,
 }
 if raw:=os.Getenv("MAX_WEBHOOK_BODY_BYTES");raw!=""{n,err:=strconv.ParseInt(raw,10,64);if err!=nil||n<1024||n>10<<20{return Config{},fmt.Errorf("MAX_WEBHOOK_BODY_BYTES must be between 1024 and 10485760")};c.MaxWebhookBodyBytes=n}
 if raw:=os.Getenv("MAX_MEDIA_FILE_BYTES");raw!=""{n,err:=strconv.ParseInt(raw,10,64);if err!=nil||n<1<<20||n>500<<20{return Config{},fmt.Errorf("MAX_MEDIA_FILE_BYTES must be between 1 MiB and 500 MiB")};c.MaxMediaFileBytes=n}
 if raw:=os.Getenv("JWT_ACCESS_TTL");raw!=""{d,err:=time.ParseDuration(raw);if err!=nil||d<time.Minute||d>time.Hour{return Config{},fmt.Errorf("JWT_ACCESS_TTL must be between 1m and 1h")};c.AccessTokenTTL=d}
 if raw:=os.Getenv("JWT_REFRESH_TTL");raw!=""{d,err:=time.ParseDuration(raw);if err!=nil||d<time.Hour||d>90*24*time.Hour{return Config{},fmt.Errorf("JWT_REFRESH_TTL must be between 1h and 2160h")};c.RefreshTokenTTL=d}
 if len(c.JWTSecret)<32{return Config{},fmt.Errorf("JWT_SECRET must contain at least 32 bytes")}
 if c.Environment=="production"&&(c.DatabaseURL==""||c.RedisURL==""||c.RabbitMQURL==""||c.MetaAppID==""||c.MetaAppSecret==""||c.MetaRedirectURI==""||c.MetaTokenEncryptionKey==""||c.MetaWebhookVerifyToken==""||!strings.HasPrefix(c.MetaRedirectURI,"https://")||!strings.HasPrefix(c.FrontendURL,"https://")||!strings.HasPrefix(c.PublicDownloadBaseURL,"https://")){return Config{},fmt.Errorf("production requires PostgreSQL, Redis, RabbitMQ, Meta OAuth/webhook credentials, token encryption key and HTTPS public download base URL")}
 return c,nil
}
func get(k,fallback string)string{if v:=strings.TrimSpace(os.Getenv(k));v!=""{return v};return fallback}
