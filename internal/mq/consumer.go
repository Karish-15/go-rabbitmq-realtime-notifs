package mq

import (
	"encoding/json"
	"log"
	"os"

	"notif/internal/models"
	"notif/internal/sse"
)

func (mq *ConnectionMQ) ConsumeAndHandle(m *sse.Manager) {
	queueName := os.Getenv("RABBITMQ_QUEUE_NAME")
	q, _ := mq.Channel.QueueDeclare(
		queueName, // queue name
		true,      // durable
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,       // args
	)

	messages, _ := mq.Channel.Consume(q.Name, "", false, false, false, false, nil)

	for msg := range messages {
		var event models.MessageMQ
		err := json.Unmarshal(msg.Body, &event)
		if err != nil {
			log.Println("Failed to decode message from MQ")
		}

		userID := event.UserID
		notif := []byte(event.Message)

		m.Send(userID, notif)
	}
}
