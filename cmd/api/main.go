package main

import (
	"log"
	"mtuanvu/personal-data-vault/internal/platform/db"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../../configs/.env")
	if err != nil {
		log.Println("no .env not found")
	}

	if err := db.InitDB(); err != nil {
		log.Fatal("unable to connect to db")
	}

	log.Println(db.DB)

	r := gin.Default()

	port := os.Getenv("SERVER_PORT")

	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
