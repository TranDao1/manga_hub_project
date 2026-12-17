# 🚀 How to Run MangaHub CLI

## Quick Start (3 Steps)

### 1️⃣ Install Dependencies
```bash
go mod download
```

### 2️⃣ Run the CLI
**Option A: Run Directly (Fastest)**
```bash
go run cmd/mangahub-cli/main.go
```

**Option B: Build First (Faster subsequent runs)**
```bash
# Build
go build -o mangahub-cli.exe cmd/mangahub-cli/main.go

# Run
./mangahub-cli.exe
```

**Option C: Use PowerShell Script (Windows)**
```powershell
./build-cli.ps1
```

### 3️⃣ Register & Login
- Select option 2 to Register
- Then login with your credentials

---

## 📁 Project Structure

```
manga_hub_project/
├── cmd/
│   ├── mangahub/main.go          ← Server (use: go run cmd/mangahub/main.go)
│   └── mangahub-cli/main.go      ← CLI (use: go run cmd/mangahub-cli/main.go)
├── internal/
│   └── cli/                      ← CLI implementation (Complete ✅)
│       ├── auth.go
│       ├── bookmarks.go
│       ├── chapters.go
│       ├── cli.go
│       ├── helpers.go
│       ├── library.go
│       ├── menu.go
│       ├── profile.go
│       ├── progress.go
│       ├── rating.go
│       ├── search.go
│       ├── settings.go
│       └── sync.go
├── docs/
│   └── CLI_QUICK_START.md        ← Detailed guide
└── build-cli.ps1                 ← Build script
```

---

## 🎯 Running Different Components

### CLI Only
```bash
go run cmd/mangahub-cli/main.go
```

### Server Only
```bash
go run cmd/mangahub/main.go
```

### CLI via Server
```bash
go run cmd/mangahub/main.go cli
```

### TCP Sync Server (Optional - for sync features)
```bash
go run cmd/tcp-sync/main.go
```

### UDP Notification Server (Optional - for notifications)
```bash
go run cmd/udp-server/main.go
```

---

## 🔧 Common Issues & Solutions

### Issue: Missing dependencies
```bash
# Solution: Download dependencies
go mod download
go mod tidy
```

### Issue: Database error
```bash
# Solution: Create .mangahub directory
mkdir ~/.mangahub  # Linux/Mac
md $env:USERPROFILE\.mangahub  # Windows PowerShell
```

### Issue: No manga found
```bash
# Solution: Seed database with sample data
go run helper/seeder/main.go
```

### Issue: Cannot connect to sync servers
**This is normal if servers aren't running!**
CLI works fine without them, you just won't have:
- Real-time progress sync
- New chapter notifications

To enable these features:
```bash
# Terminal 1: Start TCP server
go run cmd/tcp-sync/main.go

# Terminal 2: Start UDP server
go run cmd/udp-server/main.go

# Terminal 3: Run CLI
go run cmd/mangahub-cli/main.go
```

---

## 📚 Features Available in CLI

✅ **User Management**
- Register new account
- Login/Logout
- View profile & statistics
- Change password
- Update email

✅ **Manga Discovery**
- Search by title
- Filter by genre
- Filter by status (ongoing/completed)
- View detailed information

✅ **Library Management**
- Add manga with status:
  - 📖 Reading
  - ✅ Completed
  - 📝 Plan to Read
  - ⏸️  On Hold
  - ❌ Dropped
- View library by status
- Track reading progress

✅ **Reading Features**
- View chapter list
- Navigate chapters (next/prev)
- Auto-track progress
- View page count

✅ **Bookmarks**
- Bookmark chapters
- Add notes to bookmarks
- Quick access to bookmarks
- Delete bookmarks

✅ **Rating & Reviews**
- Rate manga (1-10 scale)
- Write text reviews
- View your ratings
- See average ratings

✅ **Sync & Notifications**
- Real-time progress sync (TCP)
- New chapter notifications (UDP)
- Multi-device support
- Configure server addresses

---

## 💡 Pro Tips

1. **First Time Setup:**
   - Register account
   - Add some manga to library
   - Start reading!

2. **Better Experience:**
   - Start TCP server for progress sync
   - Start UDP server for notifications
   - Use bookmarks for important chapters

3. **Web Interface:**
   For viewing actual manga images:
   ```bash
   go run cmd/api-server/main.go
   # Then open: http://localhost:8080
   ```

4. **Check Documentation:**
   Full guide: `docs/CLI_QUICK_START.md`

---

## 📖 Example Session

```bash
# 1. Start CLI
go run cmd/mangahub-cli/main.go

# 2. Register
Select: 2
Username: myusername
Email: me@email.com
Password: ******

# 3. Login
Select: 1
Username: myusername
Password: ******

# 4. Search Manga
Select: 1
Enter: naruto

# 5. Add to Library
Select manga: 1
Add to Library: 1 (Reading)

# 6. Read Chapter
View Chapters: 2
Select: 1

# 7. Bookmark
Add Bookmark: 3
```

---

## 🆘 Need Help?

- Read: `docs/CLI_QUICK_START.md`
- Check: `docs/TCP_SYNC_SERVER.md`
- Check: `docs/UDP_NOTIFICATION_SYSTEM.md`

---

**Happy Reading! 📚✨**
