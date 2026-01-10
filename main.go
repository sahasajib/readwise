package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	portString := os.Getenv("HTTP_PORT")
	if portString == "" {
		log.Fatal("PORT is not found in the env")
	}

	// Initialize PostgreSQL storage
	storage, err := NewStorage()
	if err != nil {
		log.Fatal("DB init error:", err)
	}
	defer storage.Close()

	migrationDir := "./sql/schema"
	if err := goose.Up(storage.db.DB, migrationDir); err != nil {
		log.Fatal(err)
	}

	log.Println("Migrations applied successfully!")

	addr := ":" + portString
	apiServer := NewAPIServer(addr, storage)
	apiServer.Run()
}
