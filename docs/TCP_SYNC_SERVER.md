# TCP Progress Sync Server

A concurrent TCP server for broadcasting manga reading progress updates to multiple connected clients.

## Features

- ✅ **Multiple TCP Connections**: Accept and manage multiple simultaneous client connections
- ✅ **Broadcasting**: Real-time progress updates broadcast to all connected clients
- ✅ **Connection Management**: Automatic handling of client connections and disconnections
- ✅ **JSON Protocol**: Simple JSON-based message protocol for easy integration
- ✅ **Concurrent Handling**: Efficient goroutine-based concurrent connection handling
- ✅ **Heartbeat Support**: Keep-alive mechanism for connection monitoring

## Architecture

### Components

1. **Server** (`internal/tcp/server.go`)
   - Manages client connections
   - Broadcasts messages to all connected clients
   - Handles concurrent operations with goroutines and channels

2. **Client** (`internal/tcp/client.go`)
   - Reusable client library for connecting to the server
   - Event-driven message handling
   - Automatic reconnection support

3. **Main Server** (`cmd/tcp-sync/main.go`)
   - Entry point for the TCP server
   - Graceful shutdown handling

4. **Test Client** (`helper/tcp-client/main.go`)
   - Interactive CLI for testing the server
   - Demonstrates client usage

## Message Protocol

All messages are JSON objects with the following structure:

```json
{
  "type": "progress_update",
  "client_id": "client_xxx",
  "timestamp": 1702643200,
  "data": {
    "user_id": "user123",
    "manga_id": "manga456",
    "current_chapter": 25,
    "status": "reading"
  }
}
```

### Message Types

- `progress_update`: Reading progress update
- `connect`: Client connection notification
- `disconnect`: Client disconnection notification
- `broadcast`: General broadcast message
- `heartbeat`: Keep-alive message

## Running the Server

### Start the TCP Server

```bash
# Using default port (8081)
go run cmd/tcp-sync/main.go

# Using custom port
TCP_SYNC_ADDRESS=:9000 go run cmd/tcp-sync/main.go
```

### Start Test Clients

Open multiple terminal windows to test multiple connections:

```bash
# Terminal 1
go run helper/tcp-client/main.go

# Terminal 2
TCP_SYNC_ADDRESS=localhost:8081 go run helper/tcp-client/main.go

# Terminal 3
go run helper/tcp-client/main.go
```

## Usage Examples

### Test Client Commands

```bash
# Send progress update
> progress user123 manga456 25 reading

# Send heartbeat
> heartbeat

# Show help
> help

# Quit
> quit
```

### Programmatic Usage

```go
package main

import (
    "log"
    "time"
    "manga_hub_project/internal/tcp"
)

func main() {
    // Create client
    client := tcp.NewClient("localhost:8081")
    
    // Register handlers
    client.OnMessage(tcp.MsgTypeProgress, func(msg tcp.Message) {
        log.Printf("Progress: %+v", msg.Data)
    })
    
    // Connect
    if err := client.Connect(); err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // Send progress update
    err := client.SendProgress("user123", "manga456", 25, "reading")
    if err != nil {
        log.Fatal(err)
    }
    
    // Keep alive
    time.Sleep(time.Hour)
}
```

## How It Works

### 1. Connection Handling

When a client connects:
- Server accepts the TCP connection
- Creates a `Client` object with unique ID
- Starts two goroutines: `readPump` (receive) and `writePump` (send)
- Registers client in the server's client map
- Broadcasts connection notification to all clients

### 2. Message Broadcasting

When a message is received:
- `readPump` reads JSON from the connection
- Message is sent to the server's broadcast channel
- Server's `run()` goroutine processes the broadcast
- Message is sent to all clients' send channels
- `writePump` writes JSON to each client connection

### 3. Disconnection Handling

When a client disconnects:
- `readPump` detects connection closure
- Client is unregistered from server
- Send channel is closed
- `writePump` terminates
- Disconnection notification is broadcast

### 4. Concurrency Model

```
Server
├── run() goroutine (hub)
│   ├── Handles client registration
│   ├── Handles client unregistration
│   └── Broadcasts messages
├── acceptConnections() goroutine
│   └── Accepts new connections
└── Per-Client goroutines
    ├── readPump() - Reads from client
    └── writePump() - Writes to client
```

## Testing

### Test Multiple Clients

1. Start the server:
```bash
go run cmd/tcp-sync/main.go
```

2. Start client 1:
```bash
go run helper/tcp-client/main.go
> progress alice manga001 10 reading
```

3. Start client 2 (new terminal):
```bash
go run helper/tcp-client/main.go
> progress bob manga002 5 completed
```

Both clients should see each other's progress updates in real-time.

### Test with netcat

```bash
# Connect with netcat
nc localhost 8081

# Send progress update (paste this JSON)
{"type":"progress_update","data":{"user_id":"test","manga_id":"manga123","current_chapter":1,"status":"reading"}}
```

## Configuration

Environment variables:
- `TCP_SYNC_ADDRESS`: Server listen address (default: `:8081`)

## Error Handling

The server handles:
- Client disconnections (gracefully removes from client list)
- JSON parsing errors (logs and continues)
- Full send channels (logs warning and skips)
- Graceful shutdown (Ctrl+C)

## Performance Considerations

- **Buffered Channels**: 100-message broadcast buffer, 50-message per-client buffer
- **Non-blocking Sends**: Skips slow clients to prevent blocking
- **Goroutine-per-Client**: Scalable to hundreds of concurrent connections
- **JSON Encoding**: Fast streaming encoder/decoder

## Integration

### With HTTP Server

```go
// In your HTTP handler
func updateProgressHandler(w http.ResponseWriter, r *http.Request) {
    // Parse HTTP request
    var progress tcp.ProgressUpdate
    json.NewDecoder(r.Body).Decode(&progress)
    
    // Broadcast to TCP clients
    tcpServer.BroadcastProgress(progress)
    
    w.WriteHeader(http.StatusOK)
}
```

### With WebSocket

```go
// Relay TCP messages to WebSocket clients
client.OnMessage(tcp.MsgTypeProgress, func(msg tcp.Message) {
    wsServer.BroadcastToWebSocket(msg)
})
```

## Troubleshooting

### Port Already in Use
```bash
# Change port
TCP_SYNC_ADDRESS=:8082 go run cmd/tcp-sync/main.go
```

### Connection Refused
- Ensure server is running
- Check firewall settings
- Verify correct address/port

### Messages Not Broadcasting
- Check client connection status
- Verify JSON format
- Check server logs for errors

## Future Enhancements

- [ ] TLS/SSL support
- [ ] Authentication/authorization
- [ ] Message persistence
- [ ] Reconnection logic
- [ ] Rate limiting
- [ ] Client filtering (selective broadcasting)
- [ ] Message acknowledgments
