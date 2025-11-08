package mq

import (
	"encoding/json"
	"os"

	"notif/internal/models"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (mq *ConnectionMQ) PublishMessage(msg *models.MessageMQ) error {
	queueName := os.Getenv("RABBITMQ_QUEUE_NAME")

	// ALWAYS check channel error
	ch, err := mq.Conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close() // IMPORTANT

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Publish is safe now
	err = ch.Publish(
		"",
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return err
	}

	return nil
}
