package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	hub := NewHub()
	hubCtx, stopHub := context.WithCancel(context.Background())
	go hub.Run(hubCtx)
	go readLoop(hubCtx, rdb, hub)

	var draining atomic.Bool
	app := fiber.New()
	app.Get("/readyz", func(c *fiber.Ctx) error {
		if draining.Load() {
			return c.SendStatus(fiber.StatusServiceUnavailable)
		}
		return c.SendStatus(fiber.StatusOK)
	})
	app.Get("/ws/:room", chatHandler(hub, rdb))

	go func() {
		if err := app.Listen(":8080"); err != nil {
			log.Printf("listen: %v", err)
		}
	}()

	sig, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	<-sig.Done()

	// 1. Keep serving while the endpoint removal reaches kube-proxy and the
	//    ingress. Failing readiness as well is belt and braces.
	draining.Store(true)
	time.Sleep(10 * time.Second)

	// 2. Close every socket with 1001 Going Away. Clients reconnect to
	//    another pod and replay the gap from the stream.
	stopHub()
	waitForConns(15 * time.Second)

	// 3. Stop the HTTP server. Worst case this all takes about 30s, so
	//    set terminationGracePeriodSeconds to 45 (the default is 30).
	_ = app.ShutdownWithTimeout(5 * time.Second)
	_ = rdb.Close()
}

func waitForConns(limit time.Duration) {
	deadline := time.Now().Add(limit)
	for openConns.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
}
