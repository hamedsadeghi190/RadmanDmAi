package messaging

import amqp "github.com/rabbitmq/amqp091-go"

const (
	MediaQueue = "media.processing"
	MediaDeadLetterExchange = "media.dlx"
	MediaDeadLetterQueue = "media.processing.dlq"
	MediaDeadLetterRoutingKey = "media.processing.dead"
)

func DeclareMediaTopology(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(MediaDeadLetterExchange, "direct", true, false, false, false, nil); err != nil { return err }
	if _, err := ch.QueueDeclare(MediaDeadLetterQueue, true, false, false, false, nil); err != nil { return err }
	if err := ch.QueueBind(MediaDeadLetterQueue, MediaDeadLetterRoutingKey, MediaDeadLetterExchange, false, nil); err != nil { return err }
	_, err := ch.QueueDeclare(MediaQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": MediaDeadLetterExchange,
		"x-dead-letter-routing-key": MediaDeadLetterRoutingKey,
	})
	return err
}
