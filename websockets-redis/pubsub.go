package main

import (
	"context"
	"strings"

	"github.com/redis/go-redis/v9"
)

// The first version: Redis pub/sub between pods. The sending pod does not
// deliver locally; its own message comes back through Redis like everyone's.
func publishPubSub(ctx context.Context, rdb *redis.Client, room string, text []byte) error {
	return rdb.Publish(ctx, "chat:"+room, text).Err()
}

// Every pod runs one of these. PSubscribe, not Subscribe: "chat:*" is a
// pattern, and Subscribe would listen on a channel literally named "chat:*".
func subscribePubSub(ctx context.Context, rdb *redis.Client, hub *Hub) {
	ps := rdb.PSubscribe(ctx, "chat:*")
	defer ps.Close()
	ch := ps.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-ch:
			if !ok {
				return
			}
			room := strings.TrimPrefix(m.Channel, "chat:")
			hub.Deliver(room, Message{Data: []byte(m.Payload)})
		}
	}
}
