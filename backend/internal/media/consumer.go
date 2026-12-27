package media

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/messaging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type queueEvent struct { JobID string `json:"job_id"` }

func (w Worker) RunWithRabbitMQ(ctx context.Context, url string, logger *slog.Logger) {
	if logger == nil { logger = slog.Default() }
	pollTicker := time.NewTicker(5*time.Second); defer pollTicker.Stop()
	retentionTicker := time.NewTicker(24*time.Hour); defer retentionTicker.Stop()
	cleanupTicker := time.NewTicker(15*time.Second); defer cleanupTicker.Stop()
	if err := w.runRetentionSweep(ctx, logger); err != nil { logger.Error("initial media retention sweep failed", "error", err) }
	if err := w.processDeletionBatch(ctx, logger); err != nil { logger.Error("initial media object cleanup failed", "error", err) }

	for ctx.Err() == nil {
		conn, err := amqp.Dial(url)
		if err != nil {
			logger.Warn("media worker cannot connect to RabbitMQ; polling PostgreSQL as fallback", "error", err)
			_ = w.runBatch(ctx)
			select {
			case <-retentionTicker.C:
				if sweepErr := w.runRetentionSweep(ctx, logger); sweepErr != nil { logger.Error("media retention sweep failed", "error", sweepErr) }
			default:
			}
			_ = w.processDeletionBatch(ctx, logger)
			if !waitContext(ctx,5*time.Second) { return }
			continue
		}
		ch, err := conn.Channel()
		if err == nil { err = messaging.DeclareMediaTopology(ch) }
		if err == nil { err = ch.Qos(1,0,false) }
		var deliveries <-chan amqp.Delivery
		if err == nil { deliveries,err = ch.Consume(messaging.MediaQueue,"",false,false,false,false,nil) }
		if err != nil {
			logger.Error("media worker queue initialization failed","error",err)
			if ch != nil { _ = ch.Close() }; _ = conn.Close()
			if !waitContext(ctx,5*time.Second) { return }; continue
		}
		closed := conn.NotifyClose(make(chan *amqp.Error,1))
		session := true
		for session {
			select {
			case <-ctx.Done(): session=false
			case <-pollTicker.C:
				if err:=w.runBatch(ctx);err!=nil{logger.Error("media worker fallback poll failed","error",err)}
			case <-retentionTicker.C:
				if err:=w.runRetentionSweep(ctx,logger);err!=nil{logger.Error("media retention sweep failed","error",err)}
			case <-cleanupTicker.C:
				if err:=w.processDeletionBatch(ctx,logger);err!=nil{logger.Error("media object cleanup failed","error",err)}
			case delivery,ok:=<-deliveries:
				if !ok { session=false; continue }
				var event queueEvent
				if delivery.Type!="media.process" || json.Unmarshal(delivery.Body,&event)!=nil || event.JobID=="" {
					_ = delivery.Nack(false,false); continue
				}
				if err:=w.RunJob(ctx,event.JobID);err!=nil{
					logger.Error("media queue job could not be claimed","job_id",event.JobID,"error",err)
					_ = delivery.Nack(false,true)
				}else{_ = delivery.Ack(false)}
			case <-closed: session=false
			}
		}
		_ = ch.Close(); _ = conn.Close()
		if ctx.Err()==nil && !waitContext(ctx,3*time.Second){return}
	}
}
func waitContext(ctx context.Context,d time.Duration)bool{
	timer:=time.NewTimer(d);defer timer.Stop()
	select{case<-ctx.Done():return false;case<-timer.C:return true}
}
