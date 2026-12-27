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
	logger.Info("media worker started")
	(media.Worker{DB:db,StorageRoot:cfg.StorageLocalPath,MaxBytes:cfg.MaxMediaFileBytes}).RunWithRabbitMQ(workerCtx,cfg.RabbitMQURL,logger)
	logger.Info("media worker stopped")
}
