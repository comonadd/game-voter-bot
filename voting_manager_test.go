package main

import (
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// setupVotingTestDB creates an in-memory SQLite database for voting tests
func setupVotingTestDB(t *testing.T) *DB {
	db, err := NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

func TestDB_AddGame(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	tests := []struct {
		name       string
		sessionID  string
		gameName   string
		proposedBy int64
		wantErr    bool
	}{
		{
			name:       "Add valid game",
			sessionID:  sessionID,
			gameName:   "Among Us",
			proposedBy: 123456789,
			wantErr:    false,
		},
		{
			name:       "Add another game",
			sessionID:  sessionID,
			gameName:   "Valorant",
			proposedBy: 987654321,
			wantErr:    false,
		},
		{
			name:       "Add game with long name",
			sessionID:  sessionID,
			gameName:   "Super Mega Ultra Long Game Name That Goes On Forever",
			proposedBy: 555666777,
			wantErr:    false,
		},
		{
			name:       "Add game to non-existent session",
			sessionID:  "non-existent",
			gameName:   "Test Game",
			proposedBy: 123456789,
			wantErr:    false, // SQLite allows FK constraint violation with INSERT
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gameID, err := db.AddGame(tt.sessionID, tt.gameName, tt.proposedBy)

			if (err != nil) != tt.wantErr {
				t.Errorf("AddGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if gameID == 0 {
					t.Error("AddGame() returned invalid game ID")
				}

				// Verify game was added using GetGames
				games, err := db.GetGames(tt.sessionID)
				if err != nil {
					t.Errorf("Failed to get games: %v", err)
				}

				found := false
				for _, g := range games {
					if g.ID == gameID && g.Name == tt.gameName && g.ProposedBy == tt.proposedBy {
						found = true
						break
					}
				}

				if !found {
					t.Errorf("Game with ID %d not found in session", gameID)
				}
			}
		})
	}
}

func TestDB_AddTimeSlot(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	tests := []struct {
		name       string
		sessionID  string
		timeText   string
		proposedBy int64
		wantErr    bool
	}{
		{
			name:       "Add valid time slot",
			sessionID:  sessionID,
			timeText:   "7-9 PM",
			proposedBy: 123456789,
			wantErr:    false,
		},
		{
			name:       "Add another time slot",
			sessionID:  sessionID,
			timeText:   "8-10 PM",
			proposedBy: 987654321,
			wantErr:    false,
		},
		{
			name:       "Add time slot with date",
			sessionID:  sessionID,
			timeText:   "Tomorrow 3-5 PM",
			proposedBy: 555666777,
			wantErr:    false,
		},
		{
			name:       "Add time slot to non-existent session",
			sessionID:  "non-existent",
			timeText:   "6-8 PM",
			proposedBy: 123456789,
			wantErr:    false, // SQLite allows FK constraint violation with INSERT
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timeSlotID, err := db.AddTimeSlot(tt.sessionID, tt.timeText, tt.proposedBy)

			if (err != nil) != tt.wantErr {
				t.Errorf("AddTimeSlot() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if timeSlotID == 0 {
					t.Error("AddTimeSlot() returned invalid time slot ID")
				}

				// Verify time slot was added using GetTimeSlots
				timeSlots, err := db.GetTimeSlots(tt.sessionID)
				if err != nil {
					t.Errorf("Failed to get time slots: %v", err)
				}

				found := false
				for _, ts := range timeSlots {
					if ts.ID == timeSlotID && ts.TimeText == tt.timeText && ts.ProposedBy == tt.proposedBy {
						found = true
						break
					}
				}

				if !found {
					t.Errorf("Time slot with ID %d not found in session", timeSlotID)
				}
			}
		})
	}
}

func TestDB_VoteForGame(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session and game
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	gameID, err := db.AddGame(sessionID, "Among Us", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test game: %v", err)
	}

	tests := []struct {
		name    string
		gameID  int
		userID  int64
		wantErr bool
	}{
		{
			name:    "Vote for game first time",
			gameID:  gameID,
			userID:  987654321,
			wantErr: false,
		},
		{
			name:    "Vote for game by different user",
			gameID:  gameID,
			userID:  111222333,
			wantErr: false,
		},
		{
			name:    "Vote for non-existent game",
			gameID:  99999,
			userID:  444555666,
			wantErr: false, // SQLite allows FK constraint violation
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.VoteForGame(sessionID, tt.gameID, tt.userID)

			if (err != nil) != tt.wantErr {
				t.Errorf("VoteForGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.gameID == gameID {
				// Verify vote was recorded using GetGameVotes
				votes, err := db.GetGameVotes(sessionID, tt.gameID)
				if err != nil {
					t.Errorf("Failed to get game votes: %v", err)
				}

				found := false
				for _, v := range votes {
					if v.UserID == tt.userID {
						found = true
						break
					}
				}

				if !found {
					t.Errorf("Vote for user %d not found", tt.userID)
				}
			}
		})
	}
}

func TestDB_VoteForTimeSlot(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session and time slot
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	timeSlotID, err := db.AddTimeSlot(sessionID, "7-9 PM", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test time slot: %v", err)
	}

	tests := []struct {
		name       string
		timeSlotID int
		userID     int64
		wantErr    bool
	}{
		{
			name:       "Vote for time slot first time",
			timeSlotID: timeSlotID,
			userID:     987654321,
			wantErr:    false,
		},
		{
			name:       "Vote for time slot by different user",
			timeSlotID: timeSlotID,
			userID:     111222333,
			wantErr:    false,
		},
		{
			name:       "Vote for non-existent time slot",
			timeSlotID: 99999,
			userID:     444555666,
			wantErr:    false, // SQLite allows FK constraint violation
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.VoteForTimeSlot(sessionID, tt.timeSlotID, tt.userID)

			if (err != nil) != tt.wantErr {
				t.Errorf("VoteForTimeSlot() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.timeSlotID == timeSlotID {
				// Verify vote was recorded using GetTimeVotes
				votes, err := db.GetTimeVotes(sessionID, tt.timeSlotID)
				if err != nil {
					t.Errorf("Failed to get time votes: %v", err)
				}

				found := false
				for _, v := range votes {
					if v.UserID == tt.userID {
						found = true
						break
					}
				}

				if !found {
					t.Errorf("Vote for user %d not found", tt.userID)
				}
			}
		})
	}
}

func TestDB_DuplicateVotes(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session, game, and time slot
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	gameID, err := db.AddGame(sessionID, "Among Us", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test game: %v", err)
	}

	timeSlotID, err := db.AddTimeSlot(sessionID, "7-9 PM", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test time slot: %v", err)
	}

	userID := int64(987654321)

	// Vote for game first time
	err = db.VoteForGame(sessionID, gameID, userID)
	if err != nil {
		t.Fatalf("Failed to vote for game first time: %v", err)
	}

	// Try to vote for same game again - should not error but not duplicate
	err = db.VoteForGame(sessionID, gameID, userID)
	if err != nil {
		t.Errorf("VoteForGame() with duplicate should not error: %v", err)
	}

	// Verify only one game vote exists
	gameVotes, err := db.GetGameVotes(sessionID, gameID)
	if err != nil {
		t.Errorf("Failed to get game votes: %v", err)
	}

	userGameVotes := 0
	for _, v := range gameVotes {
		if v.UserID == userID {
			userGameVotes++
		}
	}

	if userGameVotes != 1 {
		t.Errorf("Expected 1 game vote after duplicate, got %d", userGameVotes)
	}

	// Vote for time slot first time
	err = db.VoteForTimeSlot(sessionID, timeSlotID, userID)
	if err != nil {
		t.Fatalf("Failed to vote for time slot first time: %v", err)
	}

	// Try to vote for same time slot again - should not error but not duplicate
	err = db.VoteForTimeSlot(sessionID, timeSlotID, userID)
	if err != nil {
		t.Errorf("VoteForTimeSlot() with duplicate should not error: %v", err)
	}

	// Verify only one time vote exists
	timeVotes, err := db.GetTimeVotes(sessionID, timeSlotID)
	if err != nil {
		t.Errorf("Failed to get time votes: %v", err)
	}

	userTimeVotes := 0
	for _, v := range timeVotes {
		if v.UserID == userID {
			userTimeVotes++
		}
	}

	if userTimeVotes != 1 {
		t.Errorf("Expected 1 time vote after duplicate, got %d", userTimeVotes)
	}
}

func TestDB_RemoveVote(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session, game, and time slot
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	gameID, err := db.AddGame(sessionID, "Among Us", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test game: %v", err)
	}

	timeSlotID, err := db.AddTimeSlot(sessionID, "7-9 PM", 123456789)
	if err != nil {
		t.Fatalf("Failed to create test time slot: %v", err)
	}

	userID := int64(987654321)

	// Add votes to remove
	err = db.VoteForGame(sessionID, gameID, userID)
	if err != nil {
		t.Fatalf("Failed to add game vote: %v", err)
	}

	err = db.VoteForTimeSlot(sessionID, timeSlotID, userID)
	if err != nil {
		t.Fatalf("Failed to add time vote: %v", err)
	}

	tests := []struct {
		name     string
		voteType string
		itemID   int
		userID   int64
		wantErr  bool
	}{
		{
			name:     "Remove game vote",
			voteType: "game",
			itemID:   gameID,
			userID:   userID,
			wantErr:  false,
		},
		{
			name:     "Remove time vote",
			voteType: "time",
			itemID:   timeSlotID,
			userID:   userID,
			wantErr:  false,
		},
		{
			name:     "Remove non-existent game vote",
			voteType: "game",
			itemID:   99999,
			userID:   userID,
			wantErr:  false, // Should not error, just no rows affected
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.voteType == "game" {
				err = db.RemoveGameVote(sessionID, tt.itemID, tt.userID)
			} else if tt.voteType == "time" {
				err = db.RemoveTimeVote(sessionID, tt.itemID, tt.userID)
			} else {
				t.Skip("Invalid vote type test case - using direct DB methods")
			}

			if (err != nil) != tt.wantErr {
				t.Errorf("RemoveVote() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.name == "Remove game vote" {
				// Verify game vote was removed using GetGameVotes
				votes, err := db.GetGameVotes(sessionID, tt.itemID)
				if err != nil {
					t.Errorf("Failed to get game votes after removal: %v", err)
				}

				found := false
				for _, v := range votes {
					if v.UserID == tt.userID {
						found = true
						break
					}
				}

				if found {
					t.Error("Game vote should have been removed")
				}
			}

			if !tt.wantErr && tt.name == "Remove time vote" {
				// Verify time vote was removed using GetTimeVotes
				votes, err := db.GetTimeVotes(sessionID, tt.itemID)
				if err != nil {
					t.Errorf("Failed to get time votes after removal: %v", err)
				}

				found := false
				for _, v := range votes {
					if v.UserID == tt.userID {
						found = true
						break
					}
				}

				if found {
					t.Error("Time vote should have been removed")
				}
			}
		})
	}
}

func TestDB_MultipleUsersVoting(t *testing.T) {
	db := setupVotingTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)
	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	// Add multiple games and time slots
	game1ID, err := db.AddGame(sessionID, "Among Us", 123456789)
	if err != nil {
		t.Fatalf("Failed to create game 1: %v", err)
	}

	game2ID, err := db.AddGame(sessionID, "Valorant", 987654321)
	if err != nil {
		t.Fatalf("Failed to create game 2: %v", err)
	}

	time1ID, err := db.AddTimeSlot(sessionID, "7-9 PM", 123456789)
	if err != nil {
		t.Fatalf("Failed to create time slot 1: %v", err)
	}

	time2ID, err := db.AddTimeSlot(sessionID, "8-10 PM", 987654321)
	if err != nil {
		t.Fatalf("Failed to create time slot 2: %v", err)
	}

	// Multiple users vote for different combinations
	users := []int64{111111, 222222, 333333, 444444}

	// User 1 votes for game1 and time1
	err = db.VoteForGame(sessionID, game1ID, users[0])
	if err != nil {
		t.Errorf("Failed user 1 game vote: %v", err)
	}
	err = db.VoteForTimeSlot(sessionID, time1ID, users[0])
	if err != nil {
		t.Errorf("Failed user 1 time vote: %v", err)
	}

	// User 2 votes for game1 and time1 (consensus forming)
	err = db.VoteForGame(sessionID, game1ID, users[1])
	if err != nil {
		t.Errorf("Failed user 2 game vote: %v", err)
	}
	err = db.VoteForTimeSlot(sessionID, time1ID, users[1])
	if err != nil {
		t.Errorf("Failed user 2 time vote: %v", err)
	}

	// User 3 votes for game2 and time2
	err = db.VoteForGame(sessionID, game2ID, users[2])
	if err != nil {
		t.Errorf("Failed user 3 game vote: %v", err)
	}
	err = db.VoteForTimeSlot(sessionID, time2ID, users[2])
	if err != nil {
		t.Errorf("Failed user 3 time vote: %v", err)
	}

	// User 4 votes for game1 and time2 (mixed preferences)
	err = db.VoteForGame(sessionID, game1ID, users[3])
	if err != nil {
		t.Errorf("Failed user 4 game vote: %v", err)
	}
	err = db.VoteForTimeSlot(sessionID, time2ID, users[3])
	if err != nil {
		t.Errorf("Failed user 4 time vote: %v", err)
	}

	// Verify vote counts using GetGameVotes and GetTimeVotes
	game1Votes, err := db.GetGameVotes(sessionID, game1ID)
	if err != nil {
		t.Errorf("Failed to get game 1 votes: %v", err)
	}
	if len(game1Votes) != 3 {
		t.Errorf("Expected 3 votes for game 1, got %d", len(game1Votes))
	}

	game2Votes, err := db.GetGameVotes(sessionID, game2ID)
	if err != nil {
		t.Errorf("Failed to get game 2 votes: %v", err)
	}
	if len(game2Votes) != 1 {
		t.Errorf("Expected 1 vote for game 2, got %d", len(game2Votes))
	}

	time1Votes, err := db.GetTimeVotes(sessionID, time1ID)
	if err != nil {
		t.Errorf("Failed to get time 1 votes: %v", err)
	}
	if len(time1Votes) != 2 {
		t.Errorf("Expected 2 votes for time 1, got %d", len(time1Votes))
	}

	time2Votes, err := db.GetTimeVotes(sessionID, time2ID)
	if err != nil {
		t.Errorf("Failed to get time 2 votes: %v", err)
	}
	if len(time2Votes) != 2 {
		t.Errorf("Expected 2 votes for time 2, got %d", len(time2Votes))
	}
}
