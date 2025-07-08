package main

import (
	"forum/backend/database"
	"forum/frontend"
	"log"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	server := frontend.ForumServer{}

	server.Run()
}
