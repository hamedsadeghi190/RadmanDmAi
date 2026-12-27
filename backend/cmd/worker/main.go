package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/config"
	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/media"
	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/platform"
 "github.com/hamedsadeghi190/RadmanDmAi/backend/internal/objectstore"
)

func main() {
	logger:=slog.New(slog.NewJSONHandler(os.Stdout,nil))
	cfg,err:=config.Load()
	if err!=nil{logger.Error("worker configuration failed","error",err);os.Exit(1)}
	ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second)
	db,err:=platform.OpenDatabase(ctx,cfg.DatabaseURL)
	if err==nil{err=platform.Migrate(ctx,db)}
	cancel()
	if err!=nil{logger.Error("worker database initialization failed","error",err);os.Exit(1)}
	defer db.Close()
	workerCtx,stop:=signal.NotifyContext(context.Background(),syscall.SIGINT,syscall.SIGTERM)
	defer stop()
	var objectStorage objectstore.Store
	if cfg.StorageDriver=="s3" { initCtx,initCancel:=context.WithTimeout(context.Background(),20*time.Second); s3,storageErr:=objectstore.NewS3(initCtx,cfg.S3Endpoint,cfg.S3AccessKey,cfg.S3SecretKey,cfg.S3Bucket,cfg.S3Region); initCancel(); if storageErr!=nil { logger.Error("worker S3 storage initialization failed","error",storageErr); os.Exit(1) }; objectStorage=s3 } else { objectStorage=objectstore.Local{Root:cfg.StorageLocalPath} }
	logger.Info("media worker started","storage_driver",cfg.StorageDriver)
	(media.Worker{DB:db,StorageRoot:cfg.StorageLocalPath,MaxBytes:cfg.MaxMediaFileBytes,Storage:objectStorage}).RunWithRabbitMQ(workerCtx,cfg.RabbitMQURL,logger)
	logger.Info("media worker stopped")
}
