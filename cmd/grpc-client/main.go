// Testing file
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"manga_hub_project/pkg/config"
	"manga_hub_project/pkg/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Load configuration
	cfg := config.Get()

	// Connect to Server
	conn, err := grpc.Dial(cfg.FullGRPCAddress(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewMangaServiceClient(conn)

	// 2. Call SearchManga
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	fmt.Println("--- Searching for 'One Piece' ---")
	r, err := c.SearchManga(ctx, &pb.SearchRequest{Query: "One Piece", Limit: 5})
	if err != nil {
		log.Fatalf("could not search: %v", err)
	}

	for _, m := range r.Results {
		fmt.Printf("Found: %s (ID: %s) - %d chapters\n", m.Title, m.Id, m.TotalChapters)
	}

	// 3. Call UpdateProgress
	fmt.Println("\n--- Updating Progress ---")
	up, err := c.UpdateProgress(ctx, &pb.ProgressRequest{
		UserId:        "grpc-test-user",
		MangaId:       "one-piece",
		ChapterNumber: 100,
	})
	if err != nil {
		log.Fatalf("could not update: %v", err)
	}
	fmt.Printf("Status: %v - %s\n", up.Success, up.Message)
}
