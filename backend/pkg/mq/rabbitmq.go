package mq

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"scheduling-saas/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn    *amqp.Connection
	channel *amqp.Channel
	mu      sync.Mutex

	// confirms 是全生命周期唯一的发布确认通道。
	//
	// 原实现每次 Publish 都调用 NotifyPublish 新建通道却从不注销，
	// 长时间运行会持续泄漏监听器；而"每次新建 + 立刻注销"又会让确认信号
	// 来不及送达，导致明明发布成功却报 confirm 超时。
	// 正确做法是初始化时注册一次，所有发布共用。
	confirms chan amqp.Confirmation
)

const (
	ExchangeBooking = "booking.events"
	ExchangeDLX     = "booking.dlx"
	QueueBookingNew = "booking.created"
	QueueBookingDLQ = "booking.created.dlq"
)

// 消费端预取数量：限制未确认消息数，避免一次推满消费者内存。
// 原实现未设置 QoS，等同于无限预取。
const consumePrefetch = 32

// publishTimeout 等待 Broker Confirm 的超时时间
const publishTimeout = 5 * time.Second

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

	// 开启生产者 Confirm 模式，并注册唯一的确认通道
	if err := channel.Confirm(false); err != nil {
		return fmt.Errorf("开启 Confirm 模式失败: %w", err)
	}
	confirms = channel.NotifyPublish(make(chan amqp.Confirmation, 256))

	// 限制预取，防止消费者被一次性推入过多消息
	if err := channel.Qos(consumePrefetch, 0, false); err != nil {
		return fmt.Errorf("设置 QoS 失败: %w", err)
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
	return PublishWithHeader(routingKey, msg, nil)
}

// PublishWithHeader 发布带自定义头的消息。
//
// 重试链路依赖它：修改消费端 Delivery 的 Headers 不会随 Nack 重投带回，
// 必须重新发布一条带递增重试次数的消息。
func PublishWithHeader(routingKey string, msg BookingMessage, headers amqp.Table) error {
	mu.Lock()
	defer mu.Unlock()

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	if confirms == nil {
		return fmt.Errorf("发布确认通道未初始化，InitRabbitMQ 未成功执行")
	}

	// 发布前先排空残留的确认信号，避免读到上一条消息的确认（串台）
	for {
		select {
		case <-confirms:
			continue
		default:
		}
		break
	}

	err = channel.Publish(ExchangeBooking, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		MessageId:    msg.MsgID,
		Headers:      headers,
	})
	if err != nil {
		return fmt.Errorf("发布失败: %w", err)
	}

	select {
	case conf := <-confirms:
		if !conf.Ack {
			return fmt.Errorf("消息未确认 (Nack)")
		}
	case <-time.After(publishTimeout):
		return fmt.Errorf("等待 Broker Confirm 超时(%s)", publishTimeout)
	}
	return nil
}

// Consume 订阅队列，返回投递通道。
// autoAck=false：由调用方在处理完成后显式 Ack/Nack。
func Consume(queueName string) (<-chan amqp.Delivery, error) {
	return channel.Consume(queueName, "", false, false, false, false, nil)
}

// QueueDepth 返回队列中待处理消息数，供健康检查与观测使用
func QueueDepth(queueName string) (int, error) {
	mu.Lock()
	defer mu.Unlock()

	q, err := channel.QueueInspect(queueName)
	if err != nil {
		return 0, fmt.Errorf("查询队列 %s 失败: %w", queueName, err)
	}
	return q.Messages, nil
}

func Close() {
	if channel != nil {
		_ = channel.Close()
	}
	if conn != nil {
		_ = conn.Close()
	}
}
