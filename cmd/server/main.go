package main

import (
	"log"
	"os"

	"github.com/ko4garM/experiment-comparator/internal/handler"
)

func main() {
	router := handler.NewRouter()

	router.Static("/docs", "./docs")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
