package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/mysql"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	db, err := mysql.Connect()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Successful connection with MySQL")
	defer db.Close()
}
