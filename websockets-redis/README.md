# websockets-redis

Go code from the note [Scaling Go WebSockets Across Pods: Redis Pub/Sub, Then Streams](https://www.hirenlimbasiya.com/notes/scaling-websockets-redis/?utm_source=github&utm_medium=repo): a chat server with a Fiber WebSocket hub and Redis between pods.

The code compiles, but it hasn't been run against a real Redis.

- `hub.go`: the hub that owns the room map
- `pubsub.go`: the first version, Redis pub/sub between pods
- `streams.go`: the Redis Streams version, with one reader per pod
- `handler.go`: the WebSocket handler, with replay of missed messages on reconnect
- `main.go`: startup and graceful shutdown

`main.go` uses the Streams version. `pubsub.go` is kept to match the note, and nothing calls it.

## How to build

Requires Go 1.27. `go.sum` isn't committed, so run `go mod tidy` first:

```
go mod tidy && go build ./...
```
