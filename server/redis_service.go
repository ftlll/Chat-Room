package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisService handles all Redis operations
type RedisService struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisService creates a new Redis service instance
func NewRedisService(client *redis.Client) *RedisService {
	return &RedisService{
		client: client,
		ctx:    context.Background(),
	}
}

// Room Operations

// CreateRoom creates a new room in Redis
func (rs *RedisService) CreateRoom(room *Room) error {
	roomData := map[string]interface{}{
		"id":          room.ID,
		"name":        room.Name,
		"description": room.Description,
		"created_at":  time.Now().Unix(),
		"max_users":   room.MaxUsers,
		"is_private":  room.IsPrivate,
	}

	// Store room data
	err := rs.client.HSet(rs.ctx, fmt.Sprintf("rooms:%s", room.ID), roomData).Err()
	if err != nil {
		return err
	}

	// Add room to rooms list
	err = rs.client.SAdd(rs.ctx, "rooms:list", room.ID).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetRoom retrieves a room from Redis
func (rs *RedisService) GetRoom(roomID string) (*Room, error) {
	roomData, err := rs.client.HGetAll(rs.ctx, fmt.Sprintf("rooms:%s", roomID)).Result()
	if err != nil {
		return nil, err
	}

	if len(roomData) == 0 {
		return nil, fmt.Errorf("room not found")
	}

	// Get user count
	userCount, _ := rs.client.SCard(rs.ctx, fmt.Sprintf("room:%s:users", roomID)).Result()

	room := &Room{
		ID:          roomData["id"],
		Name:        roomData["name"],
		Description: roomData["description"],
		MaxUsers:    100, // default
		UserCount:   int(userCount),
		IsPrivate:   false, // default
	}

	return room, nil
}

// GetAllRooms retrieves all rooms from Redis
func (rs *RedisService) GetAllRooms() ([]*Room, error) {
	roomIDs, err := rs.client.SMembers(rs.ctx, "rooms:list").Result()
	if err != nil {
		return nil, err
	}

	var rooms []*Room
	for _, roomID := range roomIDs {
		room, err := rs.GetRoom(roomID)
		if err != nil {
			log.Printf("Error getting room %s: %v", roomID, err)
			continue
		}
		rooms = append(rooms, room)
	}

	return rooms, nil
}

// User Operations

// CreateUser creates a new user in Redis
func (rs *RedisService) CreateUser(user *User) error {
	userData := map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"created_at": time.Now().Unix(),
		"is_online":  user.IsOnline,
	}

	// Store user data
	err := rs.client.HSet(rs.ctx, fmt.Sprintf("users:%s", user.ID), userData).Err()
	if err != nil {
		return err
	}

	// Add user to users list
	err = rs.client.SAdd(rs.ctx, "users:list", user.ID).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetUser retrieves a user from Redis
func (rs *RedisService) GetUser(userID string) (*User, error) {
	userData, err := rs.client.HGetAll(rs.ctx, fmt.Sprintf("users:%s", userID)).Result()
	if err != nil {
		return nil, err
	}

	if len(userData) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	user := &User{
		ID:       userData["id"],
		Username: userData["username"],
		Email:    userData["email"],
		IsOnline: false, // default
	}

	return user, nil
}

// SetUserOnline sets user online status
func (rs *RedisService) SetUserOnline(userID string, online bool) error {
	err := rs.client.HSet(rs.ctx, fmt.Sprintf("users:%s", userID), "is_online", online).Err()
	if err != nil {
		return err
	}

	if online {
		return rs.client.SAdd(rs.ctx, "online_users", userID).Err()
	} else {
		return rs.client.SRem(rs.ctx, "online_users", userID).Err()
	}
}

// GetOnlineUsers retrieves all online users
func (rs *RedisService) GetOnlineUsers() ([]string, error) {
	return rs.client.SMembers(rs.ctx, "online_users").Result()
}

// Room User Management

// AddUserToRoom adds a user to a room
func (rs *RedisService) AddUserToRoom(userID, roomID string) error {
	// Add user to room's user set
	err := rs.client.SAdd(rs.ctx, fmt.Sprintf("room:%s:users", roomID), userID).Err()
	if err != nil {
		return err
	}

	// Add room to user's room set
	err = rs.client.SAdd(rs.ctx, fmt.Sprintf("user:%s:rooms", userID), roomID).Err()
	if err != nil {
		return err
	}

	return nil
}

// RemoveUserFromRoom removes a user from a room
func (rs *RedisService) RemoveUserFromRoom(userID, roomID string) error {
	// Remove user from room's user set
	err := rs.client.SRem(rs.ctx, fmt.Sprintf("room:%s:users", roomID), userID).Err()
	if err != nil {
		return err
	}

	// Remove room from user's room set
	err = rs.client.SRem(rs.ctx, fmt.Sprintf("user:%s:rooms", userID), roomID).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetRoomUsers retrieves all users in a room
func (rs *RedisService) GetRoomUsers(roomID string) ([]string, error) {
	return rs.client.SMembers(rs.ctx, fmt.Sprintf("room:%s:users", roomID)).Result()
}

// Message Operations

// SaveMessage saves a message to Redis
func (rs *RedisService) SaveMessage(msg *Message) error {
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Add message to room's message list
	err = rs.client.LPush(rs.ctx, fmt.Sprintf("room:%s:messages", msg.RoomID), msgJSON).Err()
	if err != nil {
		return err
	}

	// Keep only the last 100 messages
	err = rs.client.LTrim(rs.ctx, fmt.Sprintf("room:%s:messages", msg.RoomID), 0, 99).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetRoomMessages retrieves the last N messages from a room
func (rs *RedisService) GetRoomMessages(roomID string, count int64) ([]*Message, error) {
	messages, err := rs.client.LRange(rs.ctx, fmt.Sprintf("room:%s:messages", roomID), 0, count-1).Result()
	if err != nil {
		return nil, err
	}

	var msgs []*Message
	for _, msgStr := range messages {
		var msg Message
		err := json.Unmarshal([]byte(msgStr), &msg)
		if err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}
		msgs = append(msgs, &msg)
	}

	return msgs, nil
}

// Initialize default rooms
func (rs *RedisService) InitializeDefaultRooms() error {
	defaultRooms := []*Room{
		{
			ID:          "general",
			Name:        "General",
			Description: "General discussion room",
			MaxUsers:    100,
			IsPrivate:   false,
		},
		{
			ID:          "tech",
			Name:        "Technology",
			Description: "Technology discussions",
			MaxUsers:    100,
			IsPrivate:   false,
		},
		{
			ID:          "random",
			Name:        "Random",
			Description: "Random topics and fun",
			MaxUsers:    100,
			IsPrivate:   false,
		},
	}

	for _, room := range defaultRooms {
		err := rs.CreateRoom(room)
		if err != nil {
			log.Printf("Error creating default room %s: %v", room.ID, err)
		}
	}

	return nil
}
