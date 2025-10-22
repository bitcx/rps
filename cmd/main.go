// go
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/bitity/rps/pkg"
	"github.com/bitity/rps/portal"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 加载配置
	cfg := pkg.Load()

	// 初始化Redis客户端
	redisClient, err := pkg.NewClient(
		cfg.Redis.Addr,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// 初始化监控收集器
	collector := portal.NewCollector()
	collector.Start()
	defer collector.Stop()

	// 初始化Pub/Sub管理器
	pubSubManager := pkg.NewPubSubManagerWithMonitor(redisClient, cfg, collector)

	// 初始化消息处理器
	processor := pkg.NewMessageProcessor(pubSubManager, cfg, collector)

	// 注册消息处理器
	processor.RegisterHandler("user_created", handleUserCreated)
	processor.RegisterHandler("order_processed", handleOrderProcessed)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动订阅
	if err := pubSubManager.Subscribe(ctx); err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}

	// 启动消息处理器
	processor.Start(ctx)

	// 启动Web监控面板
	dashboard := portal.NewDashboard(collector, ":8080")
	go func() {
		if err := dashboard.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start dashboard: %v", err)
		}
	}()

	// 启动消息生产者（示例）
	go startProducer(ctx, pubSubManager)

	log.Printf("Service started. Dashboard available at http://localhost:8080")

	// 等待中断信号
	waitForShutdown(cancel)
}

func handleUserCreated(ctx context.Context, msg *pkg.Message) error {
	//log.Printf("Processing user created: %v", msg.Payload)
	// 模拟业务处理
	time.Sleep(3 * time.Second)
	return nil
}

func handleOrderProcessed(ctx context.Context, msg *pkg.Message) error {
	//log.Printf("Processing order: %v", msg.Payload)
	// 模拟业务处理
	//time.Sleep(200 * time.Millisecond)
	//time.Sleep(10 * time.Second)
	return nil
}

func startProducer(ctx context.Context, pubSubManager *pkg.PubSubManager) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	count := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count++
			msg := &pkg.Message{
				ID:         generateMessageID(count),
				Topic:      "user_created",
				Payload:    map[string]interface{}{"user_id": count, "name": "John Doe"},
				Timestamp:  time.Now(),
				RetryCount: 0,
				Status:     "pending",
			}

			if err := pubSubManager.Publish(ctx, msg); err != nil {
				log.Printf("Failed to publish message: %v", err)
			}
		}
	}
}

func generateMessageID(count int) string {
	return fmt.Sprintf("msg_%d_%d", time.Now().Unix(), count)
}

func waitForShutdown(cancel context.CancelFunc) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutdown signal received...")
	cancel()
	time.Sleep(2 * time.Second) // 等待清理完成
	log.Println("Service stopped")
}
