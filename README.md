# Multi-Room Chat Application

A real-time chat application with multiple rooms, user management, and Redis persistence built with Go and WebSockets.

## Features

- **Multiple Chat Rooms**: Create and join different chat rooms
- **Real-time Messaging**: Instant message delivery using WebSockets
- **User Management**: User authentication and online status tracking
- **Message History**: Persistent message storage in Redis
- **Modern UI**: Responsive, modern chat interface
- **Room Management**: Create new rooms dynamically

## Architecture

### Backend (Go)

- **WebSocket Server**: Handles real-time communication
- **Redis Integration**: Persistent storage for rooms, users, and messages
- **Room Management**: Dynamic room creation and user assignment
- **Message Broadcasting**: Efficient message delivery to room members

### Frontend (HTML/CSS/JavaScript)

- **Modern UI**: Clean, responsive design
- **Real-time Updates**: Live message updates and room changes
- **User Interface**: Intuitive room selection and messaging

## Redis Data Structure

| Key Pattern               | Data Type | Description                |
| ------------------------- | --------- | -------------------------- |
| `rooms:{room_id}`         | Hash      | Room information           |
| `rooms:list`              | Set       | List of all room IDs       |
| `users:{user_id}`         | Hash      | User information           |
| `users:list`              | Set       | List of all user IDs       |
| `room:{room_id}:users`    | Set       | Users currently in room    |
| `room:{room_id}:messages` | List      | Message history (last 100) |
| `user:{user_id}:rooms`    | Set       | Rooms user has joined      |
| `online_users`            | Set       | Currently online users     |

## Setup Instructions

### 1. Install Redis on macOS

```bash
# Install Redis using Homebrew
brew install redis

# Start Redis server
brew services start redis

# Verify Redis is running
redis-cli ping
# Should return: PONG

# Stop Redis (when needed)
brew services stop redis
```

### 2. Install Go Dependencies

```bash
# Navigate to project directory
cd chat-room

# Install dependencies
go mod tidy
```

### 3. Run the Application

```bash
# Start the server
go run main.go

# The application will be available at:
# http://localhost:8080
```

## Usage

### Getting Started

1. **Open the Application**: Navigate to `http://localhost:8080`
2. **Set Username**: Enter your username and click "Set"
3. **Join a Room**: Click on any available room to join
4. **Start Chatting**: Type messages and press Enter or click Send

### Creating Rooms

1. **Enter Room Name**: Type a name for your new room
2. **Create Room**: Click "Create Room" button
3. **Join New Room**: The new room will appear in the room list

### Features

- **Real-time Messaging**: Messages appear instantly for all users in the room
- **Message History**: Previous messages are loaded when joining a room
- **User Status**: See when users join or leave rooms
- **Responsive Design**: Works on desktop and mobile devices

## API Reference

### WebSocket Messages

#### Client to Server

```json
{
  "type": "join_room",
  "room_id": "general",
  "username": "john",
  "user_id": "user_123"
}
```

```json
{
  "type": "send_message",
  "room_id": "general",
  "username": "john",
  "user_id": "user_123",
  "content": "Hello everyone!"
}
```

```json
{
  "type": "create_room",
  "room_id": "room_456",
  "room_name": "New Room"
}
```

#### Server to Client

```json
{
  "type": "room_list",
  "data": {
    "rooms": [
      {
        "id": "general",
        "name": "General",
        "description": "General discussion"
      }
    ]
  },
  "success": true
}
```

```json
{
  "type": "message",
  "data": {
    "id": "msg_123",
    "username": "john",
    "user_id": "user_123",
    "room_id": "general",
    "content": "Hello everyone!",
    "timestamp": "2024-01-01T12:00:00Z",
    "type": "message"
  }
}
```

## Project Structure

```
chat-room/
├── main.go              # Application entry point
├── go.mod               # Go module file
├── go.sum               # Go dependencies checksum
├── README.md            # This file
├── server/
│   ├── server.go        # Main server logic
│   ├── client.go        # WebSocket client handling
│   ├── room.go          # Room management
│   ├── redis.go         # Redis connection
│   ├── redis_service.go # Redis operations
│   └── types.go         # Data structures
└── client/
    ├── index.html       # Main chat interface
    └── home.html        # Legacy interface
```

## Development

### Adding New Features

1. **Backend Changes**: Modify server files in the `server/` directory
2. **Frontend Changes**: Update `client/index.html`
3. **Redis Schema**: Update data structures in `redis_service.go`

### Testing

```bash
# Test Redis connection
redis-cli ping

# Test WebSocket connection
# Open browser console and check for connection status
```

## Troubleshooting

### Common Issues

1. **Redis Connection Failed**

   - Ensure Redis is running: `brew services start redis`
   - Check Redis port: `redis-cli ping`

2. **WebSocket Connection Failed**

   - Check server is running: `go run main.go`
   - Verify port 8080 is available

3. **Messages Not Appearing**
   - Check browser console for errors
   - Verify WebSocket connection status

### Logs

The server logs connection events and errors to the console. Check the terminal where you ran `go run main.go` for debugging information.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is open source and available under the MIT License.
