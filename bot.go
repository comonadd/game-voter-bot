package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	tele "gopkg.in/telebot.v4"
)

type BotCreator func(settings tele.Settings) (*tele.Bot, error)

func Bot_Run(NewDB NewDBFunction, NewBot BotCreator) error {

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	// Initialize database
	db, err := NewDB("gamebot.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	pref := tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := NewBot(pref)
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
/vote-session-start - Create a new voting session (group chats only)
/vote-session-end - End the current voting session
/game <GameName> - Send to propose a game
/time <TimeSlot> - Send to propose time
/vote GameId,TimeId - Send to vote for game & time combination (use ids from /results)
/results - Show current vote results`
		return c.Send(helpText)
	})

	bot.Handle("/vote-session-start", func(c tele.Context) error {
		if c.Chat().Type != tele.ChatGroup && c.Chat().Type != tele.ChatSuperGroup {
			return c.Send("Voting is only available in group chats.")
		}

		sessionID, err := db.CreateSession(c.Chat().ID, c.Sender().ID)
		if err != nil {
			log.Printf("Failed to create session: %v", err)
			return c.Send("Failed to start voting session. Please try again.")
		}

		// Add the creator as a participant
		err = db.AddParticipant(sessionID, c.Sender().ID, c.Sender().Username)
		if err != nil {
			log.Printf("Failed to add participant: %v", err)
		}

		return c.Send(fmt.Sprintf("🗳️ Voting session started!\n\nPropose games with: game: GameName\nPropose times with: time: TimeSlot\nVote with: vote: gameID,timeID\n\nUse /results to see current status\nUse /end-vote to finish"))
	})

	bot.Handle("/vote-session-end", func(c tele.Context) error {
		session, err := db.GetActiveSession(c.Chat().ID)
		if err != nil || session == nil {
			return c.Send("No active voting session found.")
		}

		sessionID := session.ID

		consensus, err := db.FindConsensus(sessionID)
		if err != nil {
			log.Printf("Error checking consensus: %v", err)
			return c.Send("Error checking consensus.")
		}

		var message strings.Builder
		if len(consensus) == 0 {
			message.WriteString("❌ No consensus reached yet.\n\nCurrent votes:\n")

			games, err := db.GetGames(sessionID)
			if err == nil {
				for _, game := range games {
					votes, _ := db.GetGameVotes(sessionID, game.ID)
					message.WriteString(fmt.Sprintf("🎮 %s: %d votes\n", game.Name, len(votes)))
				}
			}

			timeSlots, err := db.GetTimeSlots(sessionID)
			if err == nil {
				message.WriteString("\n")
				for _, slot := range timeSlots {
					votes, _ := db.GetTimeVotes(sessionID, slot.ID)
					message.WriteString(fmt.Sprintf("⏰ %s: %d votes\n", slot.TimeText, len(votes)))
				}
			}
		} else {
			message.WriteString("🎉 Consensus reached!\n\n")
			for _, item := range consensus {
				message.WriteString(fmt.Sprintf("🎮 Game: %s\n⏰ Time: %s\n👥 Agreed by %d people\n\n", item.GameName, item.TimeText, item.UserCount))
			}

			err = db.EndSession(sessionID)
			if err != nil {
				log.Printf("Error ending session: %v", err)
			}
		}

		return c.Send(message.String())
	})

	bot.Handle("/all-past-games", func(c tele.Context) error {
		var message strings.Builder

		message.WriteString("These are all the games that have been voted for in the past\n")

		games, err := db.GetAllGames()
		if err != nil {
			return c.Send("Error retrieving games.")
		}

		message.WriteString("🎮 Games:\n")
		for _, game := range games {
			message.WriteString(fmt.Sprintf("%d. %s\n", game.ID, game.Name))
		}

		return c.Send(message.String())
	})

	bot.Handle("/results", func(c tele.Context) error {
		session, err := db.GetActiveSession(c.Chat().ID)
		if err != nil || session == nil {
			return c.Send("No active voting session found.")
		}

		sessionID := session.ID

		var message strings.Builder
		message.WriteString("📊 Current voting results:\n\n")

		games, err := db.GetGames(sessionID)
		if err != nil {
			return c.Send("Error retrieving games.")
		}

		timeSlots, err := db.GetTimeSlots(sessionID)
		if err != nil {
			return c.Send("Error retrieving time slots.")
		}

		message.WriteString("🎮 Games:\n")
		for _, game := range games {
			votes, _ := db.GetGameVotes(sessionID, game.ID)
			message.WriteString(fmt.Sprintf("%d. %s (%d votes)\n", game.ID, game.Name, len(votes)))
		}

		message.WriteString("\n⏰ Time slots:\n")
		for _, slot := range timeSlots {
			votes, _ := db.GetTimeVotes(sessionID, slot.ID)
			message.WriteString(fmt.Sprintf("%d. %s (%d votes)\n", slot.ID, slot.TimeText, len(votes)))
		}

		consensus, err := db.FindConsensus(sessionID)
		if err == nil && len(consensus) > 0 {
			message.WriteString("\n🎉 Consensus found:\n")
			for _, item := range consensus {
				message.WriteString(fmt.Sprintf("• %s at %s (%d people)\n", item.GameName, item.TimeText, item.UserCount))
			}
		} else {
			message.WriteString("\n❌ No consensus yet")
		}

		return c.Send(message.String())
	})

	bot.Handle("/game", func(c tele.Context) error {
		text := c.Text()

		session, err := db.GetActiveSession(c.Chat().ID)
		if err != nil || session == nil {
			return nil
		}

		sessionID := session.ID

		// Add participant if not already added
		err = db.AddParticipant(sessionID, c.Sender().ID, c.Sender().Username)
		if err != nil {
			log.Printf("Failed to add participant: %v", err)
		}

		gameName := strings.TrimSpace(strings.TrimPrefix(text, "/game"))
		if gameName == "" {
			return c.Send("Please specify a game name: game: GameName")
		}

		gameID, err := db.AddGame(sessionID, gameName, c.Sender().ID)
		if err != nil {
			log.Printf("Failed to add game: %v", err)
			return c.Send("Failed to add game.")
		}

		return c.Send(fmt.Sprintf("🎮 Added game: %s (ID: %d)", gameName, gameID))
	})

	bot.Handle("/time", func(c tele.Context) error {
		text := c.Text()

		session, err := db.GetActiveSession(c.Chat().ID)
		if err != nil || session == nil {
			return nil
		}

		sessionID := session.ID

		timeText := strings.TrimSpace(strings.TrimPrefix(text, "time:"))
		if timeText == "" {
			return c.Send("Please specify a time slot: time: TimeSlot")
		}

		timeID, err := db.AddTimeSlot(sessionID, timeText, c.Sender().ID)
		if err != nil {
			log.Printf("Failed to add time slot: %v", err)
			return c.Send("Failed to add time slot.")
		}

		return c.Send(fmt.Sprintf("⏰ Added time slot: %s (ID: %d)", timeText, timeID))
	})

	bot.Handle("/vote", func(c tele.Context) error {
		text := c.Text()

		session, err := db.GetActiveSession(c.Chat().ID)
		if err != nil || session == nil {
			return nil
		}

		sessionID := session.ID

		voteText := strings.TrimSpace(strings.TrimPrefix(text, "vote:"))
		parts := strings.Split(voteText, ",")

		if len(parts) != 2 {
			return c.Send("Vote format: vote: gameID,timeID")
		}

		gameID, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return c.Send("Invalid game ID")
		}

		timeID, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return c.Send("Invalid time ID")
		}

		err = db.VoteForGame(sessionID, gameID, c.Sender().ID)
		if err != nil {
			log.Printf("Failed to vote for game: %v", err)
			return c.Send("Failed to vote for game.")
		}

		err = db.VoteForTimeSlot(sessionID, timeID, c.Sender().ID)
		if err != nil {
			log.Printf("Failed to vote for time: %v", err)
			return c.Send("Failed to vote for time slot.")
		}

		return c.Send(fmt.Sprintf("✅ Voted for game %d and time %d", gameID, timeID))
	})

	log.Println("Bot is starting...")
	bot.Start()

	return nil
}
