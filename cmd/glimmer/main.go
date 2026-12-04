package main

import (
	"log"
	"os"

	"github.com/angelisntfunny/glimmer/internal/crawler"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("error loading .env file")
	}

	identifier := os.Getenv("IDENTIFIER")
	userAgent := os.Getenv("USER_AGENT")

	crawler, err := crawler.NewCrawler(identifier, userAgent)

	if err != nil {
		log.Fatalf("error creating crawler: %v", err)
	}

	crawler.ScrapeSite("https://crawler-test.com/")
}
