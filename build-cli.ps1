# MangaHub CLI - Build and Run Script
# PowerShell Script

Write-Host "╔════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║     MangaHub CLI Build Script         ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# Check if Go is installed
try {
    $goVersion = go version
    Write-Host "✅ Go installed: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "❌ Go is not installed. Please install Go first." -ForegroundColor Red
    exit 1
}

# Download dependencies
Write-Host ""
Write-Host "📦 Downloading dependencies..." -ForegroundColor Yellow
go mod download
if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Dependencies downloaded" -ForegroundColor Green
} else {
    Write-Host "❌ Failed to download dependencies" -ForegroundColor Red
    exit 1
}

# Build the CLI
Write-Host ""
Write-Host "🔨 Building MangaHub CLI..." -ForegroundColor Yellow
go build -o mangahub-cli.exe cmd/mangahub-cli/main.go
if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Build successful!" -ForegroundColor Green
    Write-Host "   Binary created: mangahub-cli.exe" -ForegroundColor Cyan
} else {
    Write-Host "❌ Build failed" -ForegroundColor Red
    exit 1
}

# Ask if user wants to run it
Write-Host ""
$run = Read-Host "Do you want to run the CLI now? (y/n)"
if ($run -eq "y" -or $run -eq "Y") {
    Write-Host ""
    Write-Host "🚀 Starting MangaHub CLI..." -ForegroundColor Cyan
    Write-Host ""
    ./mangahub-cli.exe
} else {
    Write-Host ""
    Write-Host "To run the CLI later, execute:" -ForegroundColor Yellow
    Write-Host "   .\mangahub-cli.exe" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Or run directly without building:" -ForegroundColor Yellow
    Write-Host "   go run cmd/mangahub-cli/main.go" -ForegroundColor Cyan
}
