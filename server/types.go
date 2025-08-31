package server

import (
	"time"
)

// User represents a chat user
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	IsOnline  bool      `json:"is_online"`
}

// ClientMessage represents messages sent from client to server
type ClientMessage struct {
	Type     string `json:"type"` // "join_room", "leave_room", "send_message", "create_room"
	RoomID   string `json:"room_id"`
	Username string `json:"username"`
	UserID   string `json:"user_id"`
	Content  string `json:"content"`
	RoomName string `json:"room_name"`
}

// ServerMessage represents messages sent from server to client
type ServerMessage struct {
	Type    string      `json:"type"` // "message", "user_joined", "user_left", "room_list", "user_list"
	Data    interface{} `json:"data"`
	RoomID  string      `json:"room_id"`
	Error   string      `json:"error,omitempty"`
	Success bool        `json:"success"`
}

// RoomListResponse represents the response for room list requests
type RoomListResponse struct {
	Rooms []Room `json:"rooms"`
}

// UserListResponse represents the response for user list requests
type UserListResponse struct {
	Users []User `json:"users"`
}
