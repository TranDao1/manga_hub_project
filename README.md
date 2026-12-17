# 📚 MangaHub - Manga Reading & Management Platform

## Net-centric Programming (IT096IU)

A full-featured manga reading platform with CLI, web interface, and real-time synchronization capabilities built with Go.

This project was built by Luong Tran Dao


[![Go Version](https://img.shields.io/badge/Go-1.25.1-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

## ✨ Features

### 🖥️ Multi-Interface Support
- **CLI Application** - Full-featured command-line interface
- **Web Application** - Modern web interface with real-time chat
- **REST API** - Complete HTTP API for third-party integrations
- **gRPC Service** - High-performance RPC endpoints
- **WebSocket** - Real-time chat and notifications

### 📖 Reading Features
- Browse and search manga collection
- Chapter-by-chapter reading with progress tracking
- Bookmarks with notes
- Multiple reading status types (Reading, Completed, Plan to Read, On Hold, Dropped)
- Rating and review system (1-10 scale)

### 🔄 Sync & Notifications
- **TCP Sync Server** - Real-time progress synchronization across devices
- **UDP Notifications** - Instant new chapter notifications
- Multi-device support with conflict resolution
- Heartbeat-based connection management

### 👤 User Management
- Secure authentication (bcrypt password hashing)
- User profiles with reading statistics
- Library management with custom organization
- Email and password management

### System Design (Component Diagram)
![Component Architecture Diagram - MangaHub](https://github.com/user-attachments/assets/566060b7-d4c8-4003-9b59-f1eefccb26a0)


## 🚀 Quick Start

### Prerequisites

- Go 1.25.1 or higher
- SQLite3

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/nbphuy/manga_hub_project.git
cd manga_hub_project
```

2. **Install dependencies**
```bash
go mod download
```

3. **Import MangaDex manga** (optional)
```powershell
Push-Location .\helper\mangadex
go run . -max-manga 10
Pop-Location

Push-Location .\helper\seeder
go run .
Pop-Location
```
`-max-manga 10` processes at most 10 new manga in that run. Use `-max-manga 0` (the default) for no limit. The seeder skips manga IDs already in the database.

### Running the Application

#### CLI Application

**Option 1: Direct Run**
```bash
go run cmd/mangahub-cli/main.go
```

**Option 2: Build and Run**
```bash
# Build
go build -o mangahub-cli.exe cmd/mangahub-cli/main.go

# Run
./mangahub-cli.exe
```

**Option 3: Windows PowerShell Script**
```powershell
./build-cli.ps1
```

#### Web Server

```bash
go run cmd/mangahub/main.go
```

Then open your browser to: `http://localhost:8080`

#### Optional Services

Start these in separate terminals for full functionality:

```bash
# TCP Sync Server (for progress synchronization)
go run cmd/tcp-sync/main.go

# UDP Notification Server (for chapter notifications)
go run cmd/udp-server/main.go
```

## 📁 Project Structure

```
manga_hub_project/
├── cmd/                          # Application entry points
│   ├── api-server/              # HTTP API server
│   ├── grpc-client/             # gRPC client example
│   ├── grpc-server/             # gRPC server
│   ├── mangahub/                # Main server (web + services)
│   ├── mangahub-cli/            # CLI application
│   ├── tcp-sync/                # TCP sync server
│   ├── udp-server/              # UDP notification server
│   └── websocket-server/        # WebSocket chat server
├── internal/                     # Internal packages
│   ├── auth/                    # Authentication
│   ├── cli/                     # CLI implementation
│   ├── grpc/                    # gRPC services
│   ├── manga/                   # Manga business logic
│   ├── tcp/                     # TCP sync implementation
│   ├── udp/                     # UDP notifications
│   ├── user/                    # User management
│   └── websocket/               # WebSocket chat
├── pkg/                         # Public packages
│   ├── config/                  # Configuration management
│   ├── database/                # Database utilities
│   ├── models/                  # Data models
│   └── pb/                      # Protocol Buffer definitions
├── helper/                      # Helper utilities
│   ├── mangadex/                # MangaDex API integration
│   ├── seeder/                  # Database seeder
│   ├── tcp-client/              # TCP client test utility
│   └── udp-client/              # UDP client test utility
├── web/                         # Web frontend
│   ├── index.html
│   ├── app.js
│   └── styles.css
├── docs/                        # Documentation
│   ├── CLI_QUICK_START.md
│   ├── TCP_SYNC_SERVER.md
│   └── UDP_NOTIFICATION_SYSTEM.md
├── data/                        # Data files
│   ├── manga_full_data.json
│   └── manga_links.json
├── config.yaml                  # Configuration file
└── go.mod                       # Go module definition
```

## 🎮 Usage

### CLI Quick Start

1. **Register an Account**
```
Select option (1-3): 2
Username: johndoe
Email: john@example.com
Password: ******
```

2. **Search for Manga**
```
Select option: 1
Enter manga title: one piece
```

3. **Add to Library**
```
Select manga: 1
Select action: 1 (Add to Library)
Select status: 1 (Reading)
```

4. **Read Chapters**
```
Select action: 2 (View Chapters)
Select chapter: 1
```

### Web Interface

1. Open `http://localhost:8080`
2. Register/Login
3. Search for manga
4. Add to library and start reading
5. Join chat rooms to discuss with other readers

## 🔧 Configuration

Configuration is stored in `config.yaml`:

```yaml
server:
  host: localhost
  http_port: 8080
  tcp_port: 9090
  udp_port: 9091
  grpc_port: 9092
  websocket_port: 9093

database:
  path: ~/.mangahub/data.db

sync:
  auto_sync: true
  conflict_resolution: latest

notifications:
  enabled: true
  sound: false

logging:
  level: info
  path: ~/.mangahub/logs
```

## 🛠️ Development

### Running Tests

```bash
# Test TCP sync
go run helper/tcp-client/main.go

# Test UDP notifications
go run helper/udp-client/main.go localhost:9091 testclient

# Test gRPC
go run cmd/grpc-client/main.go
```

### Building for Production

```bash
# Build CLI
go build -o mangahub-cli cmd/mangahub-cli/main.go

# Build Server
go build -o mangahub-server cmd/mangahub/main.go

# Build all services
go build -o tcp-sync cmd/tcp-sync/main.go
go build -o udp-server cmd/udp-server/main.go
```

### Cross-Platform Builds

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o mangahub-cli.exe cmd/mangahub-cli/main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o mangahub-cli cmd/mangahub-cli/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o mangahub-cli cmd/mangahub-cli/main.go
```

## 📚 API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user

### Users
- `GET /api/users/profile` - Get user profile
- `GET /api/users/stats` - Get reading statistics
- `GET /api/users/library` - Get user's manga library
- `POST /api/users/library` - Add manga to library

### Manga
- `GET /api/manga/search` - Search manga
- `GET /api/manga/:id` - Get manga details
- `GET /api/manga/:id/chapters` - Get chapters
- `POST /api/manga/:id/progress` - Update reading progress

### Reviews
- `POST /api/manga/:id/reviews` - Submit review
- `GET /api/manga/:id/reviews` - Get reviews

### Bookmarks
- `GET /api/bookmarks` - Get user bookmarks
- `POST /api/bookmarks` - Add bookmark
- `DELETE /api/bookmarks/:id` - Delete bookmark

## 🌐 Protocol Documentation

### TCP Sync Protocol

See [TCP_SYNC_SERVER.md](docs/TCP_SYNC_SERVER.md) for detailed protocol documentation.

**Message Types:**
- `progress` - Reading progress update
- `heartbeat` - Keep-alive signal
- `connect` - Client connection
- `disconnect` - Client disconnection

### UDP Notification Protocol

See [UDP_NOTIFICATION_SYSTEM.md](docs/UDP_NOTIFICATION_SYSTEM.md) for detailed protocol documentation.

**Message Types:**
- `register` - Client registration
- `unregister` - Client removal
- `notification` - New chapter alert
- `heartbeat` - Keep-alive signal

## 🆘 Support

For help and documentation:
- **Quick Start Guide**: [docs/CLI_QUICK_START.md](docs/CLI_QUICK_START.md)
- **How to Run**: [HOW_TO_RUN_CLI.md](HOW_TO_RUN_CLI.md)
- **TCP Sync**: [docs/TCP_SYNC_SERVER.md](docs/TCP_SYNC_SERVER.md)
- **UDP Notifications**: [docs/UDP_NOTIFICATION_SYSTEM.md](docs/UDP_NOTIFICATION_SYSTEM.md)

## 🙏 Acknowledgments

- Built with [Go](https://golang.org)
- SQLite for database
- [Gin](https://github.com/gin-gonic/gin) web framework
- [gRPC](https://grpc.io) for RPC
- [Gorilla WebSocket](https://github.com/gorilla/websocket) for real-time features

---

**Happy Reading! 📚✨**
