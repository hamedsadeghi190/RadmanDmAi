package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "log/slog"
 "net/http"
 "os"
 "os/signal"
 "strings"
 "syscall"
 "time"

 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/auth"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/config"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/dashboard"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/instagram"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/jobs"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/media"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/messages"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/outbox"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/platform"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/ratelimit"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/secure"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/settings"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/objectstore"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/webhook"
 "github.com/redis/go-redis/v9"
)
func main(){
 logger:=slog.New(slog.NewJSONHandler(os.Stdout,nil));cfg,err:=config.Load();if err!=nil{logger.Error("configuration failed","error",err);os.Exit(1)}
 var db *sql.DB
 if cfg.DatabaseURL!=""{ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);db,err=platform.OpenDatabase(ctx,cfg.DatabaseURL);if err==nil{err=platform.Migrate(ctx,db)};cancel();if err!=nil{logger.Error("database initialization failed","error",err);os.Exit(1)};defer db.Close()}else{logger.Warn("DATABASE_URL is empty; persistence and authenticated endpoints are unavailable")}
 var redisClient *redis.Client
 if cfg.RedisURL!=""{options,parseErr:=redis.ParseURL(cfg.RedisURL);if parseErr!=nil{logger.Error("invalid REDIS_URL","error",parseErr);os.Exit(1)};redisClient=redis.NewClient(options);ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);err=redisClient.Ping(ctx).Err();cancel();if err!=nil{logger.Error("Redis initialization failed","error",err);os.Exit(1)};defer redisClient.Close()}
 var objectStorage objectstore.Store
 if cfg.StorageDriver=="s3"{ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);s3,storageErr:=objectstore.NewS3(ctx,cfg.S3Endpoint,cfg.S3AccessKey,cfg.S3SecretKey,cfg.S3Bucket,cfg.S3Region);cancel();if storageErr!=nil{logger.Error("S3 storage initialization failed","error",storageErr);os.Exit(1)};objectStorage=s3}else{objectStorage=objectstore.Local{Root:cfg.StorageLocalPath}}
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /health/live",func(w http.ResponseWriter,_ *http.Request){writeJSON(w,200,map[string]any{"status":"ok","service":"radmandm-api","time":time.Now().UTC()})})
 mux.HandleFunc("GET /health/ready",func(w http.ResponseWriter,r *http.Request){if db==nil{writeJSON(w,503,map[string]string{"status":"not_ready","reason":"database_not_configured"});return};ctx,cancel:=context.WithTimeout(r.Context(),2*time.Second);defer cancel();if err:=db.PingContext(ctx);err!=nil{writeJSON(w,503,map[string]string{"status":"not_ready"});return};if redisClient!=nil{if err:=redisClient.Ping(ctx).Err();err!=nil{writeJSON(w,503,map[string]string{"status":"not_ready","reason":"redis_unavailable"});return}};writeJSON(w,200,map[string]string{"status":"ready"})})
 authService:=auth.Service{DB:db,Secret:[]byte(cfg.JWTSecret),Issuer:cfg.JWTIssuer,AccessTTL:cfg.AccessTokenTTL,RefreshTTL:cfg.RefreshTokenTTL}
 authHandler:=auth.Handler{Service:authService,SecureCookies:cfg.Environment=="production"}
 if redisClient!=nil{authMux:=http.NewServeMux();authHandler.Register(authMux);mux.Handle("/api/v1/auth/",ratelimit.Limiter{Client:redisClient,Limit:20,Window:time.Minute}.Middleware(authMux))}else{authHandler.Register(mux)}
 encryptionKey,keyErr:=secure.DecodeAESKey(cfg.MetaTokenEncryptionKey);if keyErr!=nil&&cfg.MetaTokenEncryptionKey!=""{logger.Error("invalid META_TOKEN_ENCRYPTION_KEY","error",keyErr);os.Exit(1)}
 instagram.Handler{DB:db,Config:instagram.Config{AppID:cfg.MetaAppID,AppSecret:cfg.MetaAppSecret,RedirectURI:cfg.MetaRedirectURI,GraphVersion:cfg.MetaGraphVersion,FrontendURL:cfg.FrontendURL,EncryptionKey:encryptionKey}}.Register(mux,authHandler.RequireAuth)
 messages.Handler{DB:db}.Register(mux,authHandler.RequireAuth)
 jobs.Handler{DB:db}.Register(mux,authHandler.RequireAuth)
 dashboard.Handler{DB:db}.Register(mux,authHandler.RequireAuth)
 settings.Handler{DB:db}.Register(mux,authHandler.RequireAuth)
 media.Handler{DB:db,StorageRoot:cfg.StorageLocalPath,PublicBaseURL:cfg.PublicDownloadBaseURL,Storage:objectStorage}.Register(mux,authHandler.RequireAuth)
 mux.Handle("/api/v1/webhooks/instagram",webhook.Handler{DB:db,VerifyToken:cfg.MetaWebhookVerifyToken,AppSecret:cfg.MetaAppSecret,MaxBodyBytes:cfg.MaxWebhookBodyBytes})
 workerCtx,stopWorkers:=context.WithCancel(context.Background());if db!=nil{go instagram.RunWebhookProcessor(workerCtx,db,logger);go instagram.RunTokenRefresher(workerCtx,db,encryptionKey,cfg.MetaGraphVersion,logger);if cfg.RabbitMQURL!=""{go (outbox.Dispatcher{DB:db,URL:cfg.RabbitMQURL,Logger:logger}).Run(workerCtx)}}
 server:=&http.Server{Addr:cfg.HTTPAddr,Handler:requestLog(logger,mux),ReadHeaderTimeout:cfg.ReadTimeout,ReadTimeout:cfg.ReadTimeout,WriteTimeout:cfg.WriteTimeout,IdleTimeout:60*time.Second}
 go func(){logger.Info("API listening","address",cfg.HTTPAddr,"environment",cfg.Environment);if err:=server.ListenAndServe();err!=nil&&!errors.Is(err,http.ErrServerClosed){logger.Error("HTTP server failed","error",err);os.Exit(1)}}()
 stop:=make(chan os.Signal,1);signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM);<-stop;stopWorkers()
 ctx,cancel:=context.WithTimeout(context.Background(),cfg.ShutdownTimeout);defer cancel();if err:=server.Shutdown(ctx);err!=nil{logger.Error("graceful shutdown failed","error",err)}
}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
func requestLog(logger *slog.Logger,next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){start:=time.Now();next.ServeHTTP(w,r);path:=r.URL.Path;if strings.HasPrefix(path,"/downloads/"){path="/downloads/:token"};logger.Info("http_request","method",r.Method,"path",path,"duration_ms",time.Since(start).Milliseconds())})}
