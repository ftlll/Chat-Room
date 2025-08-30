package main

import (
	"flag"
	"log"
	"net/http"
)

var addr = flag.String("addr", ":8080", "http service address")

func serveHome(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL)
	if r.URL.Path != "/" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "home.html")
}

func main() {
	flag.Parse()
	hub := newHub()
	go hub.run()
	http.HandleFunc("/", serveHome)
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})
	err := http.ListenAndServe(*addr, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}


package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
)

var (
	ctx = context.Background()
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // Make sure your Redis server is running on this address
	})
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for development
		},
	}
)

func main() {
	// Serve static files from the 'public' directory
	http.Handle("/", http.FileServer(http.Dir("./public")))

	// Handle WebSocket connections at the '/ws' endpoint
	http.HandleFunc("/ws", handleConnections)

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	// Upgrade the HTTP request to a WebSocket connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	// Extract user and room information (simplified)
	userID := "user_" + strings.Split(conn.RemoteAddr().String(), ":")[1]
	// Note: For a real app, you'd get the room ID from the URL path, e.g., /ws/{room_id}
	roomID := "general"

	log.Printf("User %s connected to room %s", userID, roomID)

	// User Management: Add user to the online set
	rdb.SAdd(ctx, "online_users:"+roomID, userID)
	// Ensure the user is removed from the set when they disconnect
	defer rdb.SRem(ctx, "online_users:"+roomID, userID)

	// Message History: Send historical messages to the new user
	history, err := rdb.LRange(ctx, "history:"+roomID, 0, 99).Result()
	if err == nil {
		// Send messages in chronological order (oldest first)
		for i := len(history) - 1; i >= 0; i-- {
			conn.WriteMessage(websocket.TextMessage, []byte(history[i]))
		}
	}

	// Pub/Sub: Subscribe to the Redis channel for the room
	pubsub := rdb.Subscribe(ctx, "chat:"+roomID)
	defer pubsub.Close()
	ch := pubsub.Channel()

	// Start a goroutine to read messages from Redis and send them to the WebSocket
	go func() {
		for msg := range ch {
			conn.WriteMessage(websocket.TextMessage, []byte(msg.Payload))
		}
	}()

	// Main loop to read messages from the WebSocket and publish to Redis
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			break
		}

		// Store the message in Redis for history
		rdb.LPush(ctx, "history:"+roomID, string(msg))
		rdb.LTrim(ctx, "history:"+roomID, 0, 99) // Keep the last 100 messages

		// Publish the message to the Redis channel
		err = rdb.Publish(ctx, "chat:"+roomID, string(msg)).Err()
		if err != nil {
			log.Println("Publish error:", err)
		}
	}
}