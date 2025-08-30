# Real-Time Chat Application

This is a simple, scalable real-time chat application backend built with Go and Redis. It demonstrates how to leverage Redis's **Pub/Sub**, **Lists**, and **Sets** to handle live messaging, message history, and user management.

## Features

- **Real-time Messaging**: Uses Redis Pub/Sub to broadcast messages to all connected clients in a chat room.
- **Multiple Chat Rooms**: Supports multiple rooms by using dynamic Redis channel names.
- **Message History**: Stores the last 100 messages for each room in a Redis List, so new users can see previous conversations.
- **Online User Tracking**: Tracks online users in each room using a Redis Set.
- **WebSocket-based Communication**: Uses WebSockets for a persistent, two-way connection between the server and the client.

## Prerequisites

- **Go (1.21 or newer)**: Ensure Go is installed and configured on your system.
- **Redis Server**: You need a running Redis instance. The application connects to `localhost:6379` by default.
  - The easiest way to run Redis is with Docker: `docker run --name my-redis -p 6379:6379 -d redis`

## Getting Started

1.  **Initialize Go modules and download dependencies**:

    ```bash
    go mod init chat-app
    go get [github.com/go-redis/redis/v9](https://github.com/go-redis/redis/v9)
    go get [github.com/gorilla/websocket](https://github.com/gorilla/websocket)
    go mod tidy
    ```

2.  **Run the Go server**:
    ```bash
    go run main.go
    ```

The server will start on port `8080`.

## How It Works

- When a client connects via WebSocket, the server performs the following actions:

  - **Upgrades** the HTTP request to a WebSocket connection.
  - **Adds** the user to a Redis Set to track their online status.
  - **Retrieves** the last 100 messages from a Redis List and sends them to the client.
  - **Subscribes** the user's connection to a Redis Pub/Sub channel for the chat room.

- When a client sends a message:
  - The server **publishes** the message to the Redis Pub/Sub channel.
  - It also **pushes** the message to a Redis List to maintain chat history.

This architecture ensures that the application is both **real-time** and **scalable**, as multiple Go instances can connect to the same Redis instance without needing to communicate with each other directly.
