# UDP Notification System

A UDP-based notification system for broadcasting manga chapter release notifications to registered clients.

## Features

- ✅ **UDP Server**: Listening for client registrations on UDP protocol
- ✅ **Broadcast Notifications**: Send chapter release notifications to all registered clients
- ✅ **Client Management**: Track registered clients with heartbeat monitoring
- ✅ **Error Logging**: Comprehensive logging for debugging and monitoring
- ✅ **Auto-cleanup**: Remove inactive clients automatically (5-minute timeout)
- ✅ **JSON Protocol**: Simple JSON-based message format

## Architecture

### Components

1. **Server** (`internal/udp/server.go`)
   - Listens for UDP messages
   - Manages client registrations
   - Broadcasts notifications to all clients
   - Cleans up inactive clients

2. **Client Library** (`internal/udp/client.go`)
   - Registers with the server
   - Receives notifications
   - Sends heartbeat messages
   - Event-driven message handling

3. **Main Server** (`cmd/udp-server/main.go`)
   - Entry point for UDP notification server
   - Interactive CLI for sending notifications
   - Shows registered clients

4. **Test Client** (`helper/udp-client/main.go`)
   - Interactive client for testing
   - Automatic heartbeat
   - Real-time notification display

## Message Protocol

All messages are JSON objects sent via UDP packets.

### Message Structure

```json
{
  "type": "notification",
  "client_id": "client_xxx",
  "timestamp": 1702643200,
  "data": {
    "manga_id": "manga123",
    "manga_title": "One Piece",
    "chapter_num": 1095,
    "chapter_title": "A World in Turmoil",
    "release_date": 1702643200
  }
}
```

### Message Types

- `register`: Client registration request
- `unregister`: Client unregistration request
- `notification`: Chapter release notification (broadcast)
- `ack`: Server acknowledgment
- `heartbeat`: Keep-alive message

## Running the System

### Start the UDP Server

```bash
# Using default port (8082)
go run cmd/udp-server/main.go

# Using custom port (PowerShell)
$env:UDP_SERVER_ADDRESS=":9000"; go run cmd/udp-server/main.go

# Using custom port (Linux/Mac)
UDP_SERVER_ADDRESS=:9000 go run cmd/udp-server/main.go
```

### Start Notification Clients

Open multiple terminal windows to test multiple subscribers:

#### Method 1: Command-line Arguments (Recommended for Windows)

```bash
# Terminal 1 - Auto-generated client ID
go run helper/udp-client/main.go

# Terminal 2 - Client named "alice"
go run helper/udp-client/main.go localhost:8082 alice

# Terminal 3 - Client named "bob"
go run helper/udp-client/main.go localhost:8082 bob
```

#### Method 2: Environment Variables (PowerShell)

```powershell
# Terminal 1
go run helper/udp-client/main.go

# Terminal 2
$env:CLIENT_ID="alice"; go run helper/udp-client/main.go

# Terminal 3
$env:CLIENT_ID="bob"; $env:UDP_SERVER_ADDRESS="localhost:8082"; go run helper/udp-client/main.go
```

#### Method 3: Environment Variables (Linux/Mac)

```bash
# Terminal 1
go run helper/udp-client/main.go

# Terminal 2
CLIENT_ID=alice go run helper/udp-client/main.go

# Terminal 3
CLIENT_ID=bob UDP_SERVER_ADDRESS=localhost:8082 go run helper/udp-client/main.go
```

## Usage Examples

### Server Commands

From the server terminal, you can:

```bash
# Send notification to all registered clients
> notify manga123 "One Piece" 1095 "A World in Turmoil"

# Show all registered clients
> clients

# Show help
> help
```

### Client Commands

From client terminals:

```bash
# Send heartbeat manually
> heartbeat

# Unregister from server
> unregister

# Exit
> quit
```

## How It Works

### 1. Client Registration

```
Client                          Server
  |                               |
  |---- register message -------->|
  |                               | (adds to client list)
  |<---- ack message -------------|
  |                               |
```

When a client registers:
- Client sends `register` message with client ID
- Server adds client to registered list
- Server sends `ack` with registration confirmation
- Client starts receiving notifications

### 2. Notification Broadcasting

```
Server                          Clients
  |                           |  |  |
  |-- notification ---------> |  |  |
  |                           |  |  |
```

When server broadcasts a notification:
- Server creates notification message
- Sends to all registered client addresses
- Logs success/failure for each client
- No acknowledgment required (UDP fire-and-forget)

### 3. Heartbeat & Cleanup

```
Client                          Server
  |                               |
  |---- heartbeat message ------->|
  |                               | (updates LastSeen)
  |<---- ack message -------------|
  |                               |
  |  (after 5 minutes of no heartbeat)
  |                               | (removes from list)
```

- Clients send heartbeat every 60 seconds
- Server updates client's `LastSeen` timestamp
- Cleanup routine runs every minute
- Clients inactive for >5 minutes are removed

### 4. Architecture Flow

```
UDP Server (Port 8082)
├── handleMessages() goroutine
│   └── Receives all incoming UDP packets
│       ├── register → handleRegister()
│       ├── unregister → handleUnregister()
│       └── heartbeat → handleHeartbeat()
│
├── cleanupInactiveClients() goroutine
│   └── Runs every 1 minute
│       └── Removes clients with LastSeen > 5 min
│
└── BroadcastNotification()
    └── Sends to all registered clients
```

## Testing

### Test Basic Registration

1. Start the server:
```bash
go run cmd/udp-server/main.go
```

2. Start a client:
```bash
# Using command-line argument (works on all platforms)
go run helper/udp-client/main.go localhost:8082 testclient

# Or using environment variable (PowerShell)
$env:CLIENT_ID="testclient"; go run helper/udp-client/main.go

# Or using environment variable (Linux/Mac)
CLIENT_ID=testclient go run helper/udp-client/main.go
```

3. Check clients on server:
```bash
> clients
```

You should see "testclient" registered.

### Test Notification Broadcasting

1. Start server and multiple clients (3 terminals)

**Terminal 1 (Server):**
```bash
go run cmd/udp-server/main.go
```

**Terminal 2 (Client Alice):**
```bash
go run helper/udp-client/main.go localhost:8082 alice
```

**Terminal 3 (Client Bob):**
```bash
go run helper/udp-client/main.go localhost:8082 bob
```

2. From server terminal:
```bash
> notify manga001 Naruto 700 FinalChapter
```

3. All client terminals should display:
```
🔔 NEW CHAPTER NOTIFICATION!
   Manga: Naruto
   Chapter: 700 - FinalChapter
   Released: 2025-12-16T...
```

### Test Heartbeat & Cleanup

1. Start a client with heartbeat disabled (modify code to skip StartHeartbeat)

2. Wait 6 minutes

3. Check server clients list - the client should be removed

## Configuration

### Server

Environment variables:
- `UDP_SERVER_ADDRESS`: Server listen address (default: `:8082`)

### Client

**Command-line Arguments (Recommended):**
```bash
go run helper/udp-client/main.go [server_address] [client_id]

# Examples:
go run helper/udp-client/main.go                          # Uses defaults
go run helper/udp-client/main.go localhost:8082 alice     # Custom ID
```

**Environment Variables:**
- `UDP_SERVER_ADDRESS`: Server address to connect (default: `localhost:8082`)
- `CLIENT_ID`: Unique client identifier (default: auto-generated)

**Windows PowerShell:**
```powershell
$env:CLIENT_ID="alice"; go run helper/udp-client/main.go
```

**Linux/Mac:**
```bash
CLIENT_ID=alice go run helper/udp-client/main.go
```

## Error Handling

The system handles:

- **Malformed JSON**: Logs error and continues
- **Unknown message types**: Logs warning
- **Send failures**: Logs error per client
- **Inactive clients**: Auto-removed after 5 minutes
- **Connection errors**: Logged with details

All errors are logged with context for debugging.

## UDP vs TCP Comparison

| Feature | UDP (Notifications) | TCP (Progress Sync) |
|---------|---------------------|---------------------|
| Connection | Connectionless | Connection-oriented |
| Reliability | Best-effort | Guaranteed delivery |
| Ordering | No guarantee | Ordered |
| Overhead | Low | Higher |
| Use Case | Broadcasts | Critical updates |
| Speed | Faster | Slower |

**Why UDP for notifications?**
- Notifications are non-critical (missing one is acceptable)
- Fast broadcast to many clients
- Lower server resource usage
- Real-time delivery preferred over reliability

## Performance Considerations

- **Max Packet Size**: 8KB (8192 bytes)
- **Client Cleanup**: Every 1 minute
- **Inactive Timeout**: 5 minutes
- **Heartbeat Interval**: 60 seconds (client-side)
- **Concurrent Message Processing**: Each message in separate goroutine

## Integration

### Programmatic Usage

```go
package main

import (
    "manga_hub_project/internal/udp"
    "time"
)

func main() {
    // Create server
    server := udp.NewServer(":8082")
    server.Start()
    defer server.Shutdown()
    
    // Send notification
    notification := udp.ChapterNotification{
        MangaID:      "manga123",
        MangaTitle:   "One Piece",
        ChapterNum:   1095,
        ChapterTitle: "A World in Turmoil",
        ReleaseDate:  time.Now().Unix(),
    }
    
    server.BroadcastNotification(notification)
}
```

### With HTTP Server

```go
// In your HTTP handler
func newChapterHandler(w http.ResponseWriter, r *http.Request) {
    var notification udp.ChapterNotification
    json.NewDecoder(r.Body).Decode(&notification)
    
    // Broadcast to UDP clients
    udpServer.BroadcastNotification(notification)
    
    w.WriteHeader(http.StatusOK)
}
```

## Troubleshooting

### Clients Not Receiving Notifications

**Check:**
1. Client is registered (`clients` command on server)
2. Firewall allows UDP port 8082
3. Client and server addresses match
4. Client hasn't been cleaned up (check LastSeen)

**Solution:**
```bash
# Client: Send heartbeat
> heartbeat

# Server: Check registration
> clients
```

### Port Already in Use

```bash
# PowerShell
$env:UDP_SERVER_ADDRESS=":9000"; go run cmd/udp-server/main.go

# Linux/Mac
UDP_SERVER_ADDRESS=:9000 go run cmd/udp-server/main.go
```

### Notifications Not Broadcasting

**Check server logs for:**
- "No clients registered" - Register clients first
- "Error sending notification" - Check network connectivity

## Security Considerations

**Current Implementation:**
- No authentication
- No encryption
- Anyone can register
- Anyone can send messages

**For Production:**
- Add client authentication tokens
- Implement message signing
- Use DTLS (Datagram TLS) for encryption
- Rate limiting on registrations
- Whitelist client IPs

## Future Enhancements

- [ ] Client authentication tokens
- [ ] Message encryption (DTLS)
- [ ] Selective notifications (subscribe to specific manga)
- [ ] Message prioritization
- [ ] Delivery confirmations (optional reliable mode)
- [ ] Web dashboard for monitoring
- [ ] Metrics and analytics
- [ ] Multi-server clustering

## Comparison with TCP Progress Sync

Both systems work together in MangaHub:

**UDP Notification System:**
- One-way communication (server → clients)
- Broadcast chapter releases
- Fast, lightweight
- Acceptable to miss occasional messages

**TCP Progress Sync:**
- Two-way communication
- Sync reading progress
- Reliable delivery
- Every update matters

Use both for complete real-time experience!
