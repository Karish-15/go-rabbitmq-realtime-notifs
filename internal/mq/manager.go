package mq

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

type ConnectionMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func CreateConnectionFromEnv() *ConnectionMQ {
	url := os.Getenv("RABBITMQ_URL")

	conn, _ := amqp.Dial(url)
	ch, _ := conn.Channel()

	return &ConnectionMQ{
		Conn:    conn,
		Channel: ch,
	}
}

func (mq *ConnectionMQ) DeclareQueue(name string) error {
	ch, err := mq.Conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}
