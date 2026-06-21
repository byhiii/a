package mq

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"scheduling-saas/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn    *amqp.Connection
	channel *amqp.Channel
	mu      sync.Mutex
)

const (
	ExchangeBooking   = "booking.events"
	ExchangeDLX       = "booking.dlx"
	QueueBookingNew   = "booking.created"
	QueueBookingDLQ   = "booking.created.dlq"
)

type BookingMessage struct {
	Type         string `json:"type"`
	BookingID    uint   `json:"booking_id"`
	TenantID     uint   `json:"tenant_id"`
	CustomerName string `json:"customer_name"`
	ServiceName  string `json:"service_name"`
	BookDate     string `json:"book_date"`
	BookTime     string `json:"book_time"`
	Status       string `json:"status"`
	MsgID        string `json:"msg_id"` // 幂等键
}

func InitRabbitMQ(cfg *config.RabbitMQConfig) error {
	var err error
	conn, err = amqp.Dial(cfg.URL)
	if err != nil {
		return fmt.Errorf("RabbitMQ 连接失败: %w", err)
	}

	channel, err = conn.Channel()
	if err != nil {
		return fmt.Errorf("创建 Channel 失败: %w", err)
	}

	// 开启生产者 Confirm 模式
	if err := channel.Confirm(false); err != nil {
		return fmt.Errorf("开启 Confirm 模式失败: %w", err)
	}

	// 声明主交换机
	if err := channel.ExchangeDeclare(ExchangeBooking, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("声明交换机失败: %w", err)
	}

	// 声明死信交换机
	if err := channel.ExchangeDeclare(ExchangeDLX, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("声明死信交换机失败: %w", err)
	}

	// 主队列（绑定死信交换机）
	args := amqp.Table{
		"x-dead-letter-exchange":    ExchangeDLX,
		"x-dead-letter-routing-key": "booking.failed",
	}
	if _, err := declareQueue(QueueBookingNew, ExchangeBooking, "booking.created", args); err != nil {
		return err
	}

	// 死信队列
	if _, err := declareQueue(QueueBookingDLQ, ExchangeDLX, "booking.failed", nil); err != nil {
		return err
	}

	log.Println("RabbitMQ 连接成功 (Confirm 模式 + DLQ)")
	return nil
}

func declareQueue(name, exchange, routingKey string, args amqp.Table) (amqp.Queue, error) {
	q, err := channel.QueueDeclare(name, true, false, false, false, args)
	if err != nil {
		return q, fmt.Errorf("声明队列 %s 失败: %w", name, err)
	}
	if err := channel.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
		return q, fmt.Errorf("绑定队列 %s 失败: %w", name, err)
	}
	return q, nil
}

// Publish 发布消息（带 Confirm 确认）
func Publish(routingKey string, msg BookingMessage) error {
	mu.Lock()
	defer mu.Unlock()

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	confirms := channel.NotifyPublish(make(chan amqp.Confirmation, 1))
	err = channel.Publish(ExchangeBooking, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		MessageId:    msg.MsgID,
	})
	if err != nil {
		return fmt.Errorf("发布失败: %w", err)
	}

	// 等待 Confirm（超时 5s）
	select {
	case conf := <-confirms:
		if !conf.Ack {
			return fmt.Errorf("消息未确认 (Nack)")
		}
	}
	return nil
}

func Consume(queueName string) (<-chan amqp.Delivery, error) {
	return channel.Consume(queueName, "", false, false, false, false, nil)
}

func Close() {
	if channel != nil { channel.Close() }
	if conn != nil { conn.Close() }
}
