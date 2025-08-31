package server

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

// Server manages all chat rooms and clients
type Server struct {
	rooms        map[string]*Room
	clients      map[*Client]bool
	mu           sync.RWMutex
	broadcast    chan Message
	redis        *redis.Client
	redisService *RedisService
}

// NewServer creates and returns a new Server instance
func NewServer() *Server {
	redisClient := initRedis()
	redisService := NewRedisService(redisClient)

	server := &Server{
		rooms:        make(map[string]*Room),
		clients:      make(map[*Client]bool),
		broadcast:    make(chan Message),
		redis:        redisClient,
		redisService: redisService,
	}

	// Initialize default rooms
	err := redisService.InitializeDefaultRooms()
	if err != nil {
		log.Printf("Error initializing default rooms: %v", err)
	}

	// Load existing rooms from Redis
	server.loadRoomsFromRedis()

	return server
}

// upgrader for WebSocket connections
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// HandleConnections handles new WebSocket connections
func (s *Server) HandleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{
		conn:   conn,
		server: s,
	}

	s.mu.Lock()
	s.clients[client] = true
	s.mu.Unlock()

	// Send room list to new client
	s.sendRoomList(client)

	go client.ReadPump()
}

// HandleMessages processes messages from the broadcast channel
func (s *Server) HandleMessages() {
	for {
		msg := <-s.broadcast
		s.handleMessage(msg)
	}
}

// handleMessage processes individual messages
func (s *Server) handleMessage(msg Message) {
	s.mu.RLock()
	room, exists := s.rooms[msg.RoomID]
	s.mu.RUnlock()

	if !exists {
		// Create room if it doesn't exist
		room = s.createRoom(msg.RoomID)
	}

	// Save message to Redis
	err := s.redisService.SaveMessage(&msg)
	if err != nil {
		log.Printf("Error saving message to Redis: %v", err)
	}

	// Broadcast to room
	room.Broadcast <- msg
}

// createRoom creates a new room
func (s *Server) createRoom(roomID string) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if room already exists
	if room, exists := s.rooms[roomID]; exists {
		return room
	}

	// Get room info from Redis
	roomInfo, err := s.redisService.GetRoom(roomID)
	if err != nil {
		// Create default room if not found in Redis
		roomInfo = &Room{
			ID:          roomID,
			Name:        roomID,
			Description: "Chat room",
			MaxUsers:    100,
			IsPrivate:   false,
		}
	}

	room := NewRoom(roomInfo.ID, s.redis)
	room.Name = roomInfo.Name
	room.Description = roomInfo.Description
	room.MaxUsers = roomInfo.MaxUsers
	room.IsPrivate = roomInfo.IsPrivate
	s.rooms[roomID] = room

	return room
}

// loadRoomsFromRedis loads existing rooms from Redis
func (s *Server) loadRoomsFromRedis() {
	rooms, err := s.redisService.GetAllRooms()
	if err != nil {
		log.Printf("Error loading rooms from Redis: %v", err)
		return
	}

	for _, roomInfo := range rooms {
		room := NewRoom(roomInfo.ID, s.redis)
		room.Name = roomInfo.Name
		room.Description = roomInfo.Description
		room.MaxUsers = roomInfo.MaxUsers
		room.IsPrivate = roomInfo.IsPrivate
		s.rooms[roomInfo.ID] = room
	}
}

// sendRoomList sends the list of available rooms to a client
func (s *Server) sendRoomList(client *Client) {
	rooms, err := s.redisService.GetAllRooms()
	if err != nil {
		log.Printf("Error getting rooms: %v", err)
		return
	}

	// Convert []*Room to []Room for the response
	var roomList []Room
	for _, room := range rooms {
		roomList = append(roomList, *room)
	}

	response := ServerMessage{
		Type:    "room_list",
		Data:    RoomListResponse{Rooms: roomList},
		Success: true,
	}

	client.conn.WriteJSON(response)
}

// handleClientMessage processes messages from clients
func (s *Server) handleClientMessage(client *Client, clientMsg ClientMessage) {
	switch clientMsg.Type {
	case "join_room":
		s.handleJoinRoom(client, clientMsg)
	case "leave_room":
		s.handleLeaveRoom(client, clientMsg)
	case "send_message":
		s.handleSendMessage(client, clientMsg)
	case "create_room":
		s.handleCreateRoom(client, clientMsg)
	default:
		log.Printf("Unknown message type: %s", clientMsg.Type)
	}
}

// handleJoinRoom handles room join requests
func (s *Server) handleJoinRoom(client *Client, msg ClientMessage) {
	// Remove from previous room
	if client.roomID != "" {
		s.removeClientFromRoom(client, client.roomID)
	}

	// Add to new room
	room := s.createRoom(msg.RoomID)
	client.roomID = msg.RoomID

	s.mu.Lock()
	room.Clients[client] = true
	s.mu.Unlock()

	// Add user to room in Redis
	err := s.redisService.AddUserToRoom(msg.UserID, msg.RoomID)
	if err != nil {
		log.Printf("Error adding user to room in Redis: %v", err)
	}

	// Send join message
	joinMsg := Message{
		ID:        generateID(),
		Username:  msg.Username,
		UserID:    msg.UserID,
		RoomID:    msg.RoomID,
		Content:   "joined the room",
		Timestamp: time.Now(),
		Type:      "join",
	}

	room.Broadcast <- joinMsg

	// Send room history
	s.sendRoomHistory(client, msg.RoomID)
}

// handleLeaveRoom handles room leave requests
func (s *Server) handleLeaveRoom(client *Client, msg ClientMessage) {
	if client.roomID == "" {
		return
	}

	s.removeClientFromRoom(client, client.roomID)

	// Send leave message
	leaveMsg := Message{
		ID:        generateID(),
		Username:  msg.Username,
		UserID:    msg.UserID,
		RoomID:    msg.RoomID,
		Content:   "left the room",
		Timestamp: time.Now(),
		Type:      "leave",
	}

	s.mu.RLock()
	if room, exists := s.rooms[msg.RoomID]; exists {
		room.Broadcast <- leaveMsg
	}
	s.mu.RUnlock()
}

// handleSendMessage handles message sending
func (s *Server) handleSendMessage(client *Client, msg ClientMessage) {
	if client.roomID == "" {
		return
	}

	message := Message{
		ID:        generateID(),
		Username:  msg.Username,
		UserID:    msg.UserID,
		RoomID:    msg.RoomID,
		Content:   msg.Content,
		Timestamp: time.Now(),
		Type:      "message",
	}

	s.broadcast <- message
}

// handleCreateRoom handles room creation requests
func (s *Server) handleCreateRoom(client *Client, msg ClientMessage) {
	room := &Room{
		ID:          msg.RoomID,
		Name:        msg.RoomName,
		Description: "New chat room",
		MaxUsers:    100,
		IsPrivate:   false,
	}

	err := s.redisService.CreateRoom(room)
	if err != nil {
		response := ServerMessage{
			Type:    "create_room",
			Error:   "Failed to create room",
			Success: false,
		}
		client.conn.WriteJSON(response)
		return
	}

	// Create room in memory
	s.createRoom(msg.RoomID)

	response := ServerMessage{
		Type:    "create_room",
		Data:    room,
		Success: true,
	}
	client.conn.WriteJSON(response)
}

// removeClientFromRoom removes a client from a room
func (s *Server) removeClientFromRoom(client *Client, roomID string) {
	s.mu.Lock()
	if room, exists := s.rooms[roomID]; exists {
		delete(room.Clients, client)
	}
	s.mu.Unlock()

	client.roomID = ""
}

// sendRoomHistory sends message history to a client
func (s *Server) sendRoomHistory(client *Client, roomID string) {
	messages, err := s.redisService.GetRoomMessages(roomID, 50)
	if err != nil {
		log.Printf("Error getting room history: %v", err)
		return
	}

	response := ServerMessage{
		Type:    "room_history",
		Data:    messages,
		RoomID:  roomID,
		Success: true,
	}

	client.conn.WriteJSON(response)
}

// generateID generates a simple ID for messages
func generateID() string {
	return time.Now().Format("20060102150405")
}
