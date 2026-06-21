package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"scheduling-saas/internal/config"
	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	mq "scheduling-saas/pkg/mq"
	ws "scheduling-saas/pkg/ws"

	amqp "github.com/rabbitmq/amqp091-go"
)

const maxRetries = 3

func main() {
	cfg, err := config.AutoLoad()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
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

	log.Println("消费者启动（重试次数: 3, 带幂等检查）...")

	msgs, _ := mq.Consume(mq.QueueBookingNew)
	dlqMsgs, _ := mq.Consume(mq.QueueBookingDLQ)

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
			log.Printf("[%s] 解析失败", label)
			d.Nack(false, false)
			continue
		}

		// 幂等检查
		if msg.MsgID != "" {
			ikey := "msg:idempotent:" + msg.MsgID
			ok, _ := database.Redis.SetNX(ctx, ikey, "1", 0).Result()
			if !ok {
				log.Printf("[%s] 已处理（幂等）booking_id=%d", label, msg.BookingID)
				d.Ack(false)
				continue
			}
		}

		// 重试次数
		retryCount := 0
		if h, ok := d.Headers["x-retry-count"]; ok {
			retryCount = int(h.(int32))
		}

		if err := simulateSend(msg); err != nil {
			if retryCount < maxRetries && !isDLQ {
				log.Printf("[%s] 通知失败（第%d次重试）booking_id=%d", label, retryCount+1, msg.BookingID)
				d.Headers["x-retry-count"] = int32(retryCount + 1)
				d.Nack(false, true)
			} else {
				log.Printf("[%s] 通知彻底失败 booking_id=%d", label, msg.BookingID)
				database.DB.Create(&model.NotificationLog{
					BookingID: msg.BookingID, Type: "sms", Status: "failed",
					RetryCount: retryCount, ErrorMsg: err.Error(),
				})
				d.Ack(false)
			}
			continue
		}

		log.Printf("📧 [通知] booking_id=%d: %s 预约了 %s", msg.BookingID, msg.CustomerName, msg.ServiceName)
		database.DB.Create(&model.NotificationLog{
			BookingID: msg.BookingID, Type: "sms", Status: "success", RetryCount: retryCount,
		})
		ws.DefaultHub.BroadcastToTenant(msg.TenantID, ws.Message{
			Type: "new_booking",
			Data: map[string]any{"booking_id": msg.BookingID, "customer_name": msg.CustomerName, "service_name": msg.ServiceName},
		})
		d.Ack(false)
	}
}

func simulateSend(msg mq.BookingMessage) error {
	if msg.BookingID%5 == 0 {
		return fmt.Errorf("第三方短信接口超时")
	}
	return nil
}
