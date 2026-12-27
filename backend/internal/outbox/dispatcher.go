package outbox

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/hamedsadeghi190/RadmanDmAi/backend/internal/messaging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Dispatcher struct { DB *sql.DB; URL string; Logger *slog.Logger }

func (d Dispatcher) logger() *slog.Logger {
	if d.Logger != nil { return d.Logger }
	return slog.Default()
}

func (d Dispatcher) Run(ctx context.Context) {
	if d.URL == "" || d.DB == nil { return }
	logger := d.logger()
	for ctx.Err() == nil {
		conn, err := amqp.Dial(d.URL)
		if err != nil {
			logger.Warn("outbox dispatcher cannot connect to RabbitMQ", "error", err)
			if !wait(ctx, 5*time.Second) { return }
			continue
		}
		err = d.runSession(ctx, conn)
		_ = conn.Close()
		if err != nil && ctx.Err() == nil { logger.Warn("outbox dispatcher session ended", "error", err) }
		if !wait(ctx, 3*time.Second) { return }
	}
}

func (d Dispatcher) runSession(ctx context.Context, conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil { return err }
	defer ch.Close()
	if err := messaging.DeclareMediaTopology(ch); err != nil { return err }
	if err := ch.Confirm(false); err != nil { return err }
	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	closed := ch.NotifyClose(make(chan *amqp.Error, 1))
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done(): return ctx.Err()
		case channelErr, ok := <-closed:
			if ok && channelErr != nil { return channelErr }
			return errors.New("RabbitMQ channel closed")
		case <-ticker.C:
			for i := 0; i < 50; i++ {
				published, err := d.publishOne(ctx, ch, confirms)
				if err != nil { return err }
				if !published { break }
			}
		}
	}
}

func (d Dispatcher) publishOne(ctx context.Context, ch *amqp.Channel, confirms <-chan amqp.Confirmation) (bool, error) {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil { return false, err }
	defer tx.Rollback()
	var id int64
	var eventType string
	var payload []byte
	err = tx.QueryRowContext(ctx, `SELECT id,event_type,payload FROM outbox_events
		WHERE published_at IS NULL AND available_at<=now()
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &eventType, &payload)
	if err == sql.ErrNoRows { _ = tx.Rollback(); return false, nil }
	if err != nil { return false, err }
	err = ch.PublishWithContext(ctx, "", messaging.MediaQueue, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json",
		MessageId: strconv.FormatInt(id, 10), Type: eventType,
		Timestamp: time.Now().UTC(), Body: payload,
	})
	if err != nil {
		_ = tx.Rollback()
		d.deferEvent(ctx, id, err)
		return false, err
	}
	select {
	case confirmation, ok := <-confirms:
		if !ok || !confirmation.Ack {
			_ = tx.Rollback()
			publishErr := errors.New("RabbitMQ did not confirm outbox message")
			d.deferEvent(ctx, id, publishErr)
			return false, publishErr
		}
	case <-ctx.Done():
		_ = tx.Rollback()
		return false, ctx.Err()
	}
	if _, err = tx.ExecContext(ctx, `UPDATE outbox_events SET published_at=now(),last_error=NULL WHERE id=$1`, id); err != nil { return false, err }
	if err = tx.Commit(); err != nil { return false, err }
	return true, nil
}

func (d Dispatcher) deferEvent(ctx context.Context, id int64, cause error) {
	_, err := d.DB.ExecContext(ctx, `UPDATE outbox_events SET attempts=attempts+1,last_error=$2,
		available_at=now()+(LEAST(300,power(2,LEAST(attempts,8)))*interval '1 second')
		WHERE id=$1 AND published_at IS NULL`, id, truncate(cause.Error(), 500))
	if err != nil { d.logger().Error("could not reschedule outbox event", "event_id", id, "error", err) }
}
func wait(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration); defer timer.Stop()
	select { case <-ctx.Done(): return false; case <-timer.C: return true }
}
func truncate(value string, max int) string { if len(value)>max { return value[:max] }; return value }
