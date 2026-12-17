package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	mangaService "manga_hub_project/internal/grpc"

	"manga_hub_project/pkg/config"
	"manga_hub_project/pkg/database"
	"manga_hub_project/pkg/pb"
)

func main() {
	log.Println("Starting MangaHub gRPC Service...")

	// Load configuration
	cfg := config.Get()

	// Initialize Database
	db, err := database.Initialize(cfg.Database.Path)
	if err != nil {
		log.Fatalf("FATAL: Could not connect to database: %v", err)
	}
	defer db.Close()

	// Listen on TCP Port
	listener, err := net.Listen("tcp", cfg.GRPCAddress())
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create the gRPC Server Engine (using standard grpc package)
	serverEngine := grpc.NewServer()

	// Create YOUR Service Implementation (using the aliased package)
	myMangaService := mangaService.NewServer(db)

	// Register your service with the engine
	pb.RegisterMangaServiceServer(serverEngine, myMangaService)

	log.Printf("✓ gRPC Server listening on tcp://%s%s", cfg.Server.Host, cfg.GRPCAddress())

	// Start Serving
	if err := serverEngine.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
