package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const historyPerRoom = 1000 // example value: how many messages each room keeps

func streamKey(room string) string { return "chat:" + room }

func publish(ctx context.Context, rdb *redis.Client, room, text string) error {
	return rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: streamKey(room),
		MaxLen: historyPerRoom,
		Approx: true, // MAXLEN ~: trim in cheap chunks, not exactly on every write
		Values: map[string]any{"text": text},
	}).Err()
}

// What a client receives. The stream ID travels with the message, so the
// client can say where it left off when it reconnects.
func toMessage(m redis.XMessage) Message {
	text, _ := m.Values["text"].(string)
	data, _ := json.Marshal(struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}{m.ID, text})
	return Message{ID: m.ID, Data: data}
}

// One reader per pod: a single blocking XREAD across every room that has
// clients on this pod, so it holds one pool connection, not one per room.
func readLoop(ctx context.Context, rdb *redis.Client, hub *Hub) {
	last := map[string]string{} // stream key -> last ID delivered on this pod
	for ctx.Err() == nil {
		rooms := hub.Rooms()
		if len(rooms) == 0 {
			sleep(ctx, time.Second)
			continue
		}
		next := make(map[string]string, len(rooms))
		keys := make([]string, 0, len(rooms))
		ids := make([]string, 0, len(rooms))
		for _, room := range rooms {
			key := streamKey(room)
			id, ok := last[key]
			if !ok {
				id = newestID(ctx, rdb, key) // a new room: start after what's there
			}
			next[key] = id
			keys = append(keys, key)
			ids = append(ids, id)
		}
		last = next // rooms with no clients left drop out

		res, err := rdb.XRead(ctx, &redis.XReadArgs{
			Streams: append(keys, ids...), // keys first, then one ID per key
			Count:   100,
			Block:   time.Second, // also how soon a new room is picked up
		}).Result()
		if errors.Is(err, redis.Nil) {
			continue // timed out with nothing new
		}
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("xread: %v", err)
				sleep(ctx, time.Second)
			}
			continue
		}
		for _, s := range res {
			room := strings.TrimPrefix(s.Stream, "chat:")
			for _, m := range s.Messages {
				last[s.Stream] = m.ID
				hub.Deliver(room, toMessage(m))
			}
		}
	}
}

// The newest entry's ID, or "0-0" for an empty stream. Not "$": "$" means
// "newest when this command runs", so a message that lands between two
// XREAD calls would be skipped.
func newestID(ctx context.Context, rdb *redis.Client, key string) string {
	msgs, err := rdb.XRevRangeN(ctx, key, "+", "-", 1).Result()
	if err != nil || len(msgs) == 0 {
		return "0-0"
	}
	return msgs[0].ID
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
