# MangaHub CLI - Quick Start Guide

## 🚀 Running the CLI

### Option 1: Run Directly (Recommended for Development)

```bash
# Navigate to project root
cd manga_hub_project

# Run the CLI
go run cmd/mangahub-cli/main.go
```

### Option 2: Via Main Server Binary

```bash
# Navigate to project root
cd manga_hub_project

# Run in CLI mode
go run cmd/mangahub/main.go cli
```

### Option 3: Build and Run (Recommended for Production)

```bash
# Build the CLI binary
go build -o mangahub-cli.exe cmd/mangahub-cli/main.go

# Run it
./mangahub-cli.exe

# Or on Linux/Mac:
go build -o mangahub-cli cmd/mangahub-cli/main.go
./mangahub-cli
```

## 📋 Prerequisites

### 1. Install Dependencies

```bash
go mod download
```

### 2. Start Backend Servers (Optional - for sync features)

In separate terminals:

```bash
# Terminal 1: Start TCP sync server
go run cmd/tcp-sync/main.go

# Terminal 2: Start UDP notification server
go run cmd/udp-server/main.go
```

If servers aren't running, CLI will still work but without real-time sync features.

## 🎯 First Time Usage

### Step 1: Register an Account

```
╔════════════════════════════════════════╗
║          Authentication Menu           ║
╠════════════════════════════════════════╣
║  1. Login                              ║
║  2. Register                           ║
║  3. Exit                               ║
╚════════════════════════════════════════╝

Select option (1-3): 2

═══ Register New Account ═══
Username: johndoe
Email: john@example.com
Password (min 6 chars): ******
Confirm Password: ******

✅ Registration successful! Please login.
```

### Step 2: Login

```
Select option (1-3): 1

═══ Login ═══
Username: johndoe
Password: ******

✅ Welcome back, johndoe!
✅ Connected to progress sync server
✅ Subscribed to notifications
```

### Step 3: Search for Manga

```
╔════════════════════════════════════════╗
║  👤 johndoe                            ║
╠════════════════════════════════════════╣
║  1. 🔍 Search Manga                    ║
║  2. 📚 My Library                      ║
║  3. 📖 Reading Progress                ║
║  4. 🔖 Bookmarks                       ║
║  5. ⭐ My Ratings & Reviews            ║
║  6. 👤 Profile                         ║
║  7. 🔄 Sync Progress                   ║
║  8. ⚙️  Settings                        ║
║  9. 🚪 Logout                          ║
╚════════════════════════════════════════╝

Select option (1-9): 1

Enter manga title (or 'back'): one piece

📋 Found 5 manga:

1. One Piece
   Author: Eiichiro Oda | Status: ongoing
   Genres: Action, Adventure, Fantasy
   Chapters: 1100
```

### Step 4: Add to Library

```
Select manga number for details (or 'back'): 1

📖 Title: One Piece
✍️  Author: Eiichiro Oda
📊 Status: ongoing
📚 Total Chapters: 1100
🏷️  Genres: Action, Adventure, Fantasy

--- Actions ---
1. Add to Library
2. View Chapters
3. Rate & Review
4. Add Bookmark
5. Back to Search

Select action (1-5): 1

--- Add to Library ---
Select reading status:
1. 📖 Reading
2. ✅ Completed
3. 📝 Plan to Read
4. ⏸️  On Hold
5. ❌ Dropped

Select (1-5): 1

✅ Added to library!
```

### Step 5: Read Chapters

```
Select action (1-5): 2

📖 Chapters (1100 total):

--- Page 1/74 ---

  1. Chapter 1: Romance Dawn
  2. Chapter 2: They Call Him Straw Hat Luffy
  3. Chapter 3: Introducing Pirate Hunter Roronoa Zoro
  ...
  15. Chapter 15: Gong

--- Navigation ---
n) Next Page
#) Enter chapter number to read
b) Back

Select: 1

╔════════════════════════════════════════╗
║  Chapter 1: Romance Dawn               ║
╚════════════════════════════════════════╝

📄 Total Pages: 54

💡 Note: This is a CLI - images cannot be displayed here.
   To read manga with images:
   1. Run the web server: go run cmd/api-server/main.go
   2. Open browser: http://localhost:8080
   3. Navigate to this chapter

✅ Progress updated!

--- Navigation ---
1. ▶️  Next Chapter
2. ◀️  Previous Chapter
3. 🔖 Add Bookmark Here
4. 📚 Back to Chapters

Select (1-4): 1
```

## 🔧 Troubleshooting

### Issue: "Failed to initialize database"

**Solution:**
```bash
# Ensure .mangahub directory exists
mkdir -p ~/.mangahub

# Check permissions
chmod 755 ~/.mangahub
```

### Issue: "TCP sync unavailable"

**Solution:**
```bash
# Start the TCP sync server
go run cmd/tcp-sync/main.go

# Or disable auto-sync in Settings
```

### Issue: "No manga found"

**Solution:**
```bash
# Seed the database with sample data
go run helper/seeder/main.go
```

## 📊 Features Overview

### ✅ Implemented Features

- ✅ User Authentication (Login/Register)
- ✅ Manga Search with Filters
- ✅ Library Management (5 status types)
- ✅ Chapter Reading (with auto-progress tracking)
- ✅ Bookmarks (with notes)
- ✅ Rating & Review System (1-10 scale)
- ✅ User Profile & Statistics
- ✅ Progress Sync (TCP)
- ✅ Real-time Notifications (UDP)
- ✅ Settings Management

### 📍 Data Location

- Database: `~/.mangahub/data.db`
- Config: `~/.mangahub/config.json` (future)

### 🌐 Server Endpoints

- HTTP API: `http://localhost:8080`
- TCP Sync: `tcp://localhost:9090`
- UDP Notify: `udp://localhost:9091`
- gRPC: `grpc://localhost:9092`
- WebSocket: `ws://localhost:9093/chat`

## 🎮 Advanced Usage

### Sync Progress Across Devices

1. Start TCP server on main device:
   ```bash
   go run cmd/tcp-sync/main.go
   ```

2. Configure CLI on other devices:
   ```
   Settings > 3. TCP Server
   Enter: main-device-ip:9090
   ```

3. All progress automatically syncs!

### Receive New Chapter Notifications

1. Start UDP server:
   ```bash
   go run cmd/udp-server/main.go
   ```

2. Subscribe in CLI (automatic on login)

3. Get notified when new chapters release!

## 🛠️ Development

### Run with Debug Logging

```bash
LOG_LEVEL=debug go run cmd/mangahub-cli/main.go
```

### Build for Different Platforms

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o mangahub-cli.exe cmd/mangahub-cli/main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o mangahub-cli cmd/mangahub-cli/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o mangahub-cli cmd/mangahub-cli/main.go
```

## 📝 Tips

1. **Use Tab Completion**: Many prompts accept partial input
2. **Type 'back'**: Return to previous menu anytime
3. **Bookmark Often**: Mark interesting chapters for later
4. **Sync Regularly**: Keep your progress updated across devices
5. **Rate Manga**: Help others discover great reads

## 🆘 Getting Help

- Check logs in `~/.mangahub/logs/`
- Report issues on GitHub
- Read full documentation in `/docs`

---

**Happy Reading! 📚✨**
