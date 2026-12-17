package main

import (
	"log"

	"manga_hub_project/internal/cli"
)

func main() {
	log.Println("🖥️  Starting MangaHub CLI...")

	app, err := cli.NewCLI()
	if err != nil {
		log.Fatalf("Failed to initialize CLI: %v", err)
	}
	defer app.Close()

	if err := app.Run(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}
