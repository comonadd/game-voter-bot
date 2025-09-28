package main

import (
	"testing"
	"time"

	tele "gopkg.in/telebot.v3"
)

func setupBot(t *testing.T, helper *TelegramTestHelper) {
	bot := helper.Bot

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

	go bot.Start()
}

func TestStartCommand(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendCommand(1, "/start")

	err := helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from /start command: %v", err)
	}
}

func TestHelpCommand(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendCommand(1, "/help")

	err := helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from /help command: %v", err)
	}
}

func TestVoteCommand(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendCommand(1, "/vote")

	err := helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from /vote command: %v", err)
	}
}

func TestResultsCommand(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendCommand(1, "/results")

	err := helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from /results command: %v", err)
	}
}

func TestUnknownCommand(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendCommand(1, "/unknown")

	time.Sleep(1 * time.Second)
}

func TestGroupVsPrivateChat(t *testing.T) {
	helper := NewTelegramTestHelper(t)
	defer helper.Cleanup()

	setupBot(t, helper)

	helper.SendMessage(1, "/start")
	err := helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from private chat: %v", err)
	}

	helper.SendGroupMessage(-1, "/start")
	err = helper.WaitForResponse(5 * time.Second)
	if err != nil {
		t.Errorf("Expected response from group chat: %v", err)
	}
}
