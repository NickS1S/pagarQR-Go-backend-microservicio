package utils

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// Conectar a RabbitMQ
func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("error conectando a RabbitMQ: %v", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("error creando canal: %v", err)
	}

	log.Println("✅ Conectado a RabbitMQ")
	return &RabbitMQ{
		conn:    conn,
		channel: channel,
	}, nil
}

// Declarar una cola
func (r *RabbitMQ) DeclareQueue(queueName string) error {
	_, err := r.channel.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	)
	if err != nil {
		return err
	}
	log.Printf("✅ Cola '%s' declarada", queueName)
	return nil
}

// Publicar mensaje en una cola
func (r *RabbitMQ) Publish(queueName string, message []byte) error {
	err := r.channel.Publish(
		"",        // exchange (vacío = default)
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         message,
		},
	)
	if err != nil {
		return fmt.Errorf("error publicando mensaje: %v", err)
	}
	log.Printf("📤 Mensaje publicado en '%s'", queueName)
	return nil
}

// Cerrar conexión
func (r *RabbitMQ) Close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
	log.Println("🔌 Conexión a RabbitMQ cerrada")
}