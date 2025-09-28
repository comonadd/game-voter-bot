package main

import (
	"log"
	"os"
	"time"

	tele "gopkg.in/telebot.v4"
)

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	pref := tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	bot.Handle("/start", func(c tele.Context) error {
		return c.Send("Hello! I'm a game voter bot. Send /help to see available commands.")
	})

	bot.Handle("/help", func(c tele.Context) error {
		helpText := `Available commands:
/start - Start the bot
/help - Show this help message
/vote - Create a new vote
/results - Show vote results`
		return c.Send(helpText)
	})

	bot.Handle("/vote", func(c tele.Context) error {
		return c.Send("Vote functionality coming soon!")
	})

	bot.Handle("/results", func(c tele.Context) error {
		return c.Send("Results functionality coming soon!")
	})

	log.Println("Bot is starting...")
	bot.Start()
}
