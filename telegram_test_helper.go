package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	tele "gopkg.in/telebot.v4"
)

type TelegramTestHelper struct {
	Server     *httptest.Server
	Bot        *tele.Bot
	UpdateChan chan tele.Update
	t          *testing.T
}

type TelegramResponse struct {
	Ok     bool        `json:"ok"`
	Result interface{} `json:"result"`
}

func NewTelegramTestHelper(t *testing.T) *TelegramTestHelper {
	helper := &TelegramTestHelper{
		UpdateChan: make(chan tele.Update, 100),
		t:          t,
	}

	helper.Server = httptest.NewServer(http.HandlerFunc(helper.mockTelegramHandler))

	botSettings := tele.Settings{
		URL:    helper.Server.URL,
		Token:  "test:token",
		Poller: &tele.LongPoller{Timeout: 1 * time.Second},
	}

	bot, err := tele.NewBot(botSettings)
	if err != nil {
		t.Fatalf("Failed to create test bot: %v", err)
	}

	helper.Bot = bot
	return helper
}

func (h *TelegramTestHelper) mockTelegramHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/bottest:token/getMe":
		response := TelegramResponse{
			Ok: true,
			Result: map[string]interface{}{
				"id":         12345,
				"is_bot":     true,
				"first_name": "Test Bot",
				"username":   "testbot",
			},
		}
		json.NewEncoder(w).Encode(response)

	case "/bottest:token/getUpdates":
		updates := make([]tele.Update, 0)
		select {
		case update := <-h.UpdateChan:
			updates = append(updates, update)
		default:
		}

		response := TelegramResponse{
			Ok:     true,
			Result: updates,
		}
		json.NewEncoder(w).Encode(response)

	case "/bottest:token/sendMessage":
		response := TelegramResponse{
			Ok: true,
			Result: map[string]interface{}{
				"message_id": 1,
				"date":       time.Now().Unix(),
				"chat": map[string]interface{}{
					"id":   1,
					"type": "private",
				},
				"text": "Mock response",
			},
		}
		json.NewEncoder(w).Encode(response)

	default:
		response := TelegramResponse{Ok: true, Result: map[string]interface{}{}}
		json.NewEncoder(w).Encode(response)
	}
}

func (h *TelegramTestHelper) SendMessage(chatID int64, text string) {
	update := tele.Update{
		ID: int(time.Now().UnixNano()),
		Message: &tele.Message{
			ID:   int(time.Now().UnixNano()),
			Text: text,
			Chat: &tele.Chat{
				ID:   chatID,
				Type: tele.ChatPrivate,
			},
			Sender: &tele.User{
				ID:        12345,
				FirstName: "Test User",
				Username:  "testuser",
			},
			Unixtime: time.Now().Unix(),
		},
	}

	h.UpdateChan <- update
}

func (h *TelegramTestHelper) SendGroupMessage(chatID int64, text string) {
	update := tele.Update{
		ID: int(time.Now().UnixNano()),
		Message: &tele.Message{
			ID:   int(time.Now().UnixNano()),
			Text: text,
			Chat: &tele.Chat{
				ID:    chatID,
				Type:  tele.ChatGroup,
				Title: "Test Group",
			},
			Sender: &tele.User{
				ID:        12345,
				FirstName: "Test User",
				Username:  "testuser",
			},
			Unixtime: time.Now().Unix(),
		},
	}

	h.UpdateChan <- update
}

func (h *TelegramTestHelper) SendGroupMessageAsUser(chatID int64, userID int64, firstName, username, text string) {
	update := tele.Update{
		ID: int(time.Now().UnixNano()),
		Message: &tele.Message{
			ID:   int(time.Now().UnixNano()),
			Text: text,
			Chat: &tele.Chat{
				ID:    chatID,
				Type:  tele.ChatGroup,
				Title: "Test Group",
			},
			Sender: &tele.User{
				ID:        userID,
				FirstName: firstName,
				Username:  username,
			},
			Unixtime: time.Now().Unix(),
		},
	}

	h.UpdateChan <- update
}

func (h *TelegramTestHelper) SendCommand(chatID int64, command string) {
	h.SendMessage(chatID, command)
}

func (h *TelegramTestHelper) Cleanup() {
	if h.Bot != nil {
		h.Bot.Stop()
	}
	if h.Server != nil {
		h.Server.Close()
	}
	close(h.UpdateChan)
}

func (h *TelegramTestHelper) WaitForResponse(timeout time.Duration) error {
	select {
	case <-time.After(timeout):
		return fmt.Errorf("timeout waiting for bot response")
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}
