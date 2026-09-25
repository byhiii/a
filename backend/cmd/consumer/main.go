package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"scheduling-saas/internal/config"
	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	mq "scheduling-saas/pkg/mq"
	ws "scheduling-saas/pkg/ws"

	amqp "github.com/rabbitmq/amqp091-go"
)

const maxRetries = 3

// retryCountHeader 重试次数在消息头中的键名
const retryCountHeader = "x-retry-count"

func main() {
	cfg, err := config.AutoLoad()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}

	if err := database.Init(&cfg.Database, &model.Booking{}, &model.TenantSetting{}, &model.NotificationLog{}); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	if err := database.InitRedis(&cfg.Redis); err != nil {
		log.Fatalf("Redis 初始化失败: %v", err)
	}
	if err := mq.InitRabbitMQ(&cfg.RabbitMQ); err != nil {
		log.Fatalf("RabbitMQ 初始化失败: %v", err)
	}
	defer mq.Close()

	log.Printf("消费者启动（最大重试 %d 次，带幂等检查）...", maxRetries)

	msgs, err := mq.Consume(mq.QueueBookingNew)
	if err != nil {
		log.Fatalf("订阅主队列失败: %v", err)
	}
	dlqMsgs, err := mq.Consume(mq.QueueBookingDLQ)
	if err != nil {
		// 死信队列订阅失败不致命：主链路仍可用，但需明确告警
		log.Printf("警告: 订阅死信队列失败（死信将只堆积不消费）: %v", err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go handleMessages(msgs, false)
	if dlqMsgs != nil {
		go handleMessages(dlqMsgs, true)
	}

	log.Println("按 Ctrl+C 退出")
	<-sig
	log.Println("消费者已停止")
}

func handleMessages(msgs <-chan amqp.Delivery, isDLQ bool) {
	ctx := context.Background()
	label := "主队列"
	if isDLQ {
		label = "死信队列"
	}

	for d := range msgs {
		var msg mq.BookingMessage
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			log.Printf("[%s] 消息解析失败，直接丢弃: %v", label, err)
			_ = d.Nack(false, false)
			continue
		}

		// 读取重试次数。
		// 注意：d.Headers 在没有自定义头时是 nil map，直接赋值会 panic
		// （原实现在这里写入导致 "assignment to entry in nil map" 使消费者进程崩溃）；
		// 而且修改本地 Headers 并不会随 Nack(requeue=true) 重投带回，
		// 所以重试必须通过重新发布一条带新 header 的消息来实现。
		retryCount := 0
		if d.Headers != nil {
			if h, ok := d.Headers[retryCountHeader]; ok {
				switch v := h.(type) {
				case int32:
					retryCount = int(v)
				case int64:
					retryCount = int(v)
				case int:
					retryCount = v
				}
			}
		}

		// 幂等检查放在"处理前"，但标记只在"成功后"写入。
		//
		// 原实现在发送之前就写入一个永不过期的标记：一旦发送失败、消息被重投，
		// 幂等检查会命中并直接 Ack，重试机制彻底失效（消息被静默丢弃）。
		if msg.MsgID != "" {
			processed, err := database.Redis.Exists(ctx, idempotentKey(msg.MsgID)).Result()
			if err != nil {
				log.Printf("[%s] 幂等检查失败（Redis 异常），本次按未处理继续: %v", label, err)
			} else if processed > 0 {
				log.Printf("[%s] 已处理过，跳过 booking_id=%d", label, msg.BookingID)
				_ = d.Ack(false)
				continue
			}
		}

		if err := simulateSend(msg); err != nil {
			if retryCount < maxRetries && !isDLQ {
				log.Printf("[%s] 通知失败（第 %d/%d 次），重新入队重试 booking_id=%d: %v",
					label, retryCount+1, maxRetries, msg.BookingID, err)

				// 真正可行的重试：把消息重新发布到主队列，并在 header 中带上
				// 递增后的重试次数。Nack(requeue=true) 看似简单，但它会立即
				// 重投（形成忙循环），且带不回重试计数。
				//
				// 这里不再原地 sleep 等待：消费循环是串行的，sleep 会阻塞
				// 后续所有消息的处理，退避时间越长吞吐越低。退避交由队列的
				// FIFO 顺序自然形成（重试副本排在队尾）。
				if pubErr := republishWithRetry(msg, retryCount+1); pubErr != nil {
					log.Printf("[%s] 重试发布失败，转入死信 booking_id=%d: %v", label, msg.BookingID, pubErr)
					_ = d.Nack(false, false) // 不重投，交由死信交换机
					continue
				}
				_ = d.Ack(false) // 原消息已由重试副本接管
				continue
			}

			// 重试用尽或已在死信队列：落库记录并确认，避免无限循环
			log.Printf("[%s] 通知彻底失败 booking_id=%d: %v", label, msg.BookingID, err)
			recordNotification(msg.BookingID, "failed", retryCount, err.Error())
			markProcessed(ctx, msg.MsgID)
			_ = d.Ack(false)
			continue
		}

		log.Printf("[通知] booking_id=%d: %s 预约了 %s", msg.BookingID, msg.CustomerName, msg.ServiceName)
		recordNotification(msg.BookingID, "success", retryCount, "")
		markProcessed(ctx, msg.MsgID)

		ws.DefaultHub.BroadcastToTenant(msg.TenantID, ws.Message{
			Type: "new_booking",
			Data: map[string]any{
				"booking_id":    msg.BookingID,
				"customer_name": msg.CustomerName,
				"service_name":  msg.ServiceName,
			},
		})
		_ = d.Ack(false)
	}
}

// retryDelay 第 n 次重试的退避时间（用于日志展示）。
// 重试副本排在队列尾部，退避由队列顺序自然形成，不阻塞消费循环。
func retryDelay(retryCount int) time.Duration {
	return time.Duration(1<<uint(retryCount)) * time.Second
}

func idempotentKey(msgID string) string {
	return "msg:idempotent:" + msgID
}

// markProcessed 在处理成功后写入幂等标记，并设置 7 天过期。
// 不设过期会让 Redis 中的标记无限增长；过期时间远大于消息可能的重投窗口，
// 足以覆盖重复投递的场景。
func markProcessed(ctx context.Context, msgID string) {
	if msgID == "" {
		return
	}
	if err := database.Redis.Set(ctx, idempotentKey(msgID), "1", 7*24*time.Hour).Err(); err != nil {
		log.Printf("写入幂等标记失败 msg_id=%s: %v", msgID, err)
	}
}

// republishWithRetry 重新发布消息，并附带递增的重试次数。
// 不做原地等待：消费循环串行，sleep 会阻塞后续消息处理。
func republishWithRetry(msg mq.BookingMessage, nextRetry int) error {
	return mq.PublishWithHeader("booking.created", msg, amqp.Table{
		retryCountHeader: int32(nextRetry),
	})
}

func recordNotification(bookingID uint, status string, retryCount int, errMsg string) {
	if err := database.DB.Create(&model.NotificationLog{
		BookingID:  bookingID,
		Type:       "sms",
		Status:     status,
		RetryCount: retryCount,
		ErrorMsg:   errMsg,
	}).Error; err != nil {
		log.Printf("写入通知记录失败 booking_id=%d: %v", bookingID, err)
	}
}

// simulateSend 模拟第三方短信网关。
// 按 bookingID%5==0 造失败，用于验证重试与死信链路，未接真实网关。
func simulateSend(msg mq.BookingMessage) error {
	if msg.BookingID%5 == 0 {
		return fmt.Errorf("第三方短信接口超时")
	}
	return nil
}
