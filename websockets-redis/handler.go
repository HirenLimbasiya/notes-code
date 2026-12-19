package main

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

const replayLimit = 500 // example value: most messages sent on reconnect

// openConns lets shutdown wait for sockets to finish closing.
var openConns atomic.Int64

func chatHandler(hub *Hub, rdb *redis.Client) fiber.Handler {
	return websocket.New(func(conn *websocket.Conn) {
		openConns.Add(1)
		defer openConns.Add(-1)
		defer conn.Close()

		ctx := context.Background()
		room := conn.Params("room")
		c := &Client{room: room, send: make(chan Message, 256)}

		// Register first: from here on, live messages queue up in c.send.
		hub.Register(c)

		// Then replay what a reconnecting client missed. "(" makes the start
		// exclusive (Redis 6.2+). The writer hasn't started, so this is
		// still the only goroutine writing to conn.
		seen := conn.Query("after")
		if seen != "" {
			msgs, err := rdb.XRangeN(ctx, streamKey(room), "("+seen, "+", replayLimit).Result()
			if err != nil {
				log.Printf("replay: %v", err)
				hub.Unregister(c)
				return
			}
			for _, m := range msgs {
				if err := conn.WriteMessage(websocket.TextMessage, toMessage(m).Data); err != nil {
					hub.Unregister(c)
					return
				}
				seen = m.ID
			}
		}

		// The writer: the only goroutine that writes to conn from now on.
		done := make(chan struct{})
		go func() {
			defer close(done)
			for m := range c.send {
				if seen != "" && !idAfter(m.ID, seen) {
					continue // the replay already sent it
				}
				seen = m.ID
				if err := conn.WriteMessage(websocket.TextMessage, m.Data); err != nil {
					return
				}
			}
			// The hub closed c.send: shutdown, or this client fell behind.
			_ = conn.WriteMessage(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseGoingAway, "reconnect"))
			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		}()

		// The reader: everything a client sends goes to Redis, not to the hub.
		for {
			_, text, err := conn.ReadMessage()
			if err != nil {
				break
			}
			if err := publish(ctx, rdb, room, string(text)); err != nil {
				log.Printf("publish: %v", err)
			}
		}
		hub.Unregister(c)
		<-done
	})
}

// Stream IDs are "<milliseconds>-<sequence>". Compare them as numbers:
// as strings, "...-10" sorts before "...-9".
func idAfter(a, b string) bool {
	am, as := splitID(a)
	bm, bs := splitID(b)
	if am != bm {
		return am > bm
	}
	return as > bs
}

func splitID(id string) (uint64, uint64) {
	ms, seq, _ := strings.Cut(id, "-")
	m, _ := strconv.ParseUint(ms, 10, 64)
	s, _ := strconv.ParseUint(seq, 10, 64)
	return m, s
}
