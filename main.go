package main

import (
	"log"
	"os"

	tele "gopkg.in/telebot.v4"
)

func NewDatabase(path string) (*DB, error) {
	return NewDB("./real_database.db")
}

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	Bot_Run(NewDatabase, tele.NewBot, token)
}
