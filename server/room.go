package server

import (
	"github.com/redis/go-redis/v9"
)

type Room struct {
	ID          string
	Name        string
	Description string
	Clients     map[*Client]bool
	Broadcast   chan Message
	redis       *redis.Client
	MaxUsers    int
	UserCount   int
	IsPrivate   bool
}

func NewRoom(id string, redisClient *redis.Client) *Room {
	room := &Room{
		ID:        id,
		Clients:   make(map[*Client]bool),
		Broadcast: make(chan Message),
		redis:     redisClient,
	}
	// 启动一个 Goroutine 来处理房间内的消息
	go room.HandleMessages()
	return room
}

func (r *Room) HandleMessages() {
	for {
		msg := <-r.Broadcast
		// send message to all clients
		for client := range r.Clients {
			client.conn.WriteJSON(msg)
		}
	}
}
