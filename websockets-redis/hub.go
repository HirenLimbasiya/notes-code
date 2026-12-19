package main

import "context"

// Message is one chat message on its way to a client. ID is its Redis
// stream ID once messages go through Streams; pub/sub leaves it empty.
type Message struct {
	ID   string
	Data []byte
}

type Client struct {
	room string
	send chan Message
}

type delivery struct {
	room string
	msg  Message
}

type Hub struct {
	register   chan *Client
	unregister chan *Client
	deliver    chan delivery
	query      chan chan []string
	done       chan struct{}
	rooms      map[string]map[*Client]struct{} // touched only by Run
}

func NewHub() *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		deliver:    make(chan delivery, 256),
		query:      make(chan chan []string),
		done:       make(chan struct{}),
		rooms:      make(map[string]map[*Client]struct{}),
	}
}

// Run owns the room map. Nothing else reads or writes it, so there is no
// mutex. When ctx ends it closes every client's send channel, which tells
// each connection's writer to say goodbye.
func (h *Hub) Run(ctx context.Context) {
	defer close(h.done)
	for {
		select {
		case <-ctx.Done():
			for _, clients := range h.rooms {
				for c := range clients {
					h.remove(c)
				}
			}
			return
		case c := <-h.register:
			if h.rooms[c.room] == nil {
				h.rooms[c.room] = make(map[*Client]struct{})
			}
			h.rooms[c.room][c] = struct{}{}
		case c := <-h.unregister:
			h.remove(c)
		case d := <-h.deliver:
			for c := range h.rooms[d.room] {
				select {
				case c.send <- d.msg:
				default:
					h.remove(c) // buffer full: drop it, the client reconnects
				}
			}
		case reply := <-h.query:
			rooms := make([]string, 0, len(h.rooms))
			for room := range h.rooms {
				rooms = append(rooms, room)
			}
			reply <- rooms
		}
	}
}

func (h *Hub) remove(c *Client) {
	clients := h.rooms[c.room]
	if _, ok := clients[c]; !ok {
		return // already removed
	}
	delete(clients, c)
	close(c.send)
	if len(clients) == 0 {
		delete(h.rooms, c.room)
	}
}

// Everything else talks to the hub through these. Each gives up once the
// hub has stopped, so nothing blocks forever during shutdown.
func (h *Hub) Register(c *Client) {
	select {
	case h.register <- c:
	case <-h.done:
	}
}

func (h *Hub) Unregister(c *Client) {
	select {
	case h.unregister <- c:
	case <-h.done:
	}
}

func (h *Hub) Deliver(room string, m Message) {
	select {
	case h.deliver <- delivery{room, m}:
	case <-h.done:
	}
}

// Rooms lists the rooms that have clients on this pod.
func (h *Hub) Rooms() []string {
	reply := make(chan []string, 1)
	select {
	case h.query <- reply:
		return <-reply
	case <-h.done:
		return nil
	}
}
