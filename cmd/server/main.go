package main

import (
	"log"


	"myproject/internal/db"

	"github.com/joho/godotenv"

	httpServer "myproject/internal/http"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	

	pool, err := db.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	log.Println("Database connected!")

	server := httpServer.NewServer(pool)

	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
