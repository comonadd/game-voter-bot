package main

import (
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *DB {
	db, err := NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

func TestDB_CreateSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tests := []struct {
		name      string
		chatID    int64
		creatorID int64
		wantErr   bool
	}{
		{
			name:      "Valid session creation",
			chatID:    -1001234567890,
			creatorID: 123456789,
			wantErr:   false,
		},
		{
			name:      "Private chat session",
			chatID:    987654321,
			creatorID: 123456789,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessionID, err := db.CreateSession(tt.chatID, tt.creatorID)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateSession() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if sessionID == "" {
					t.Error("CreateSession() returned empty session ID")
				}

				// Verify session was created using GetActiveSession
				session, err := db.GetActiveSession(tt.chatID)
				if err != nil {
					t.Errorf("Failed to get created session: %v", err)
				}
				if session == nil {
					t.Error("Expected session to be created")
				} else {
					if session.ID != sessionID {
						t.Errorf("Expected session ID %s, got %s", sessionID, session.ID)
					}
					if session.ChatID != tt.chatID {
						t.Errorf("Expected chat ID %d, got %d", tt.chatID, session.ChatID)
					}
					if session.CreatorID != tt.creatorID {
						t.Errorf("Expected creator ID %d, got %d", tt.creatorID, session.CreatorID)
					}
					if session.Status != "active" {
						t.Errorf("Expected status 'active', got '%s'", session.Status)
					}
				}
			}
		})
	}
}

func TestDB_GetActiveSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)

	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	tests := []struct {
		name    string
		chatID  int64
		want    *Session
		wantErr bool
	}{
		{
			name:   "Get existing active session",
			chatID: chatID,
			want: &Session{
				ID:        sessionID,
				ChatID:    chatID,
				CreatorID: creatorID,
				Status:    "active",
			},
			wantErr: false,
		},
		{
			name:    "Get session for non-existent chat",
			chatID:  -999999999,
			want:    nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := db.GetActiveSession(tt.chatID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetActiveSession() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.want == nil && session != nil {
				t.Error("GetActiveSession() expected nil session")
			} else if tt.want != nil {
				if session == nil {
					t.Error("GetActiveSession() expected session, got nil")
				} else {
					if session.ID != tt.want.ID {
						t.Errorf("GetActiveSession() ID = %v, want %v", session.ID, tt.want.ID)
					}
					if session.ChatID != tt.want.ChatID {
						t.Errorf("GetActiveSession() ChatID = %v, want %v", session.ChatID, tt.want.ChatID)
					}
					if session.CreatorID != tt.want.CreatorID {
						t.Errorf("GetActiveSession() CreatorID = %v, want %v", session.CreatorID, tt.want.CreatorID)
					}
					if session.Status != tt.want.Status {
						t.Errorf("GetActiveSession() Status = %v, want %v", session.Status, tt.want.Status)
					}
				}
			}
		})
	}
}

func TestDB_EndSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)

	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	tests := []struct {
		name      string
		sessionID string
		wantErr   bool
	}{
		{
			name:      "End existing session",
			sessionID: sessionID,
			wantErr:   false,
		},
		{
			name:      "End non-existent session",
			sessionID: "non-existent-id",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.EndSession(tt.sessionID)

			if (err != nil) != tt.wantErr {
				t.Errorf("EndSession() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify session is no longer active
				session, err := db.GetActiveSession(chatID)
				if err != nil {
					t.Errorf("Failed to check session after ending: %v", err)
				}
				if session != nil {
					t.Error("Expected session to be ended (not active)")
				}
			}
		})
	}
}

func TestDB_AddParticipant(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)

	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	tests := []struct {
		name      string
		sessionID string
		userID    int64
		username  string
		wantErr   bool
	}{
		{
			name:      "Add new participant",
			sessionID: sessionID,
			userID:    987654321,
			username:  "testuser",
			wantErr:   false,
		},
		{
			name:      "Add participant without username",
			sessionID: sessionID,
			userID:    111222333,
			username:  "",
			wantErr:   false,
		},
		{
			name:      "Add participant to non-existent session",
			sessionID: "non-existent",
			userID:    444555666,
			username:  "anotheruser",
			wantErr:   false, // SQLite allows INSERT OR IGNORE with FK constraint
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.AddParticipant(tt.sessionID, tt.userID, tt.username)

			if (err != nil) != tt.wantErr {
				t.Errorf("AddParticipant() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.sessionID == sessionID {
				// Verify participant was added using GetParticipants
				participants, err := db.GetParticipants(tt.sessionID)
				if err != nil {
					t.Errorf("Failed to get participants: %v", err)
				}

				found := false
				for _, p := range participants {
					if p.UserID == tt.userID {
						found = true
						if tt.username != "" && p.Username != tt.username {
							t.Errorf("Expected username '%s', got '%s'", tt.username, p.Username)
						}
						if tt.username == "" && p.Username != "" {
							t.Errorf("Expected empty username, got '%s'", p.Username)
						}
						break
					}
				}

				if !found {
					t.Errorf("Participant with user ID %d not found", tt.userID)
				}
			}
		})
	}
}

func TestDB_DuplicateParticipant(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create test session
	chatID := int64(-1001234567890)
	creatorID := int64(123456789)

	sessionID, err := db.CreateSession(chatID, creatorID)
	if err != nil {
		t.Fatalf("Failed to create test session: %v", err)
	}

	userID := int64(987654321)
	username := "testuser"

	// Add participant first time
	err = db.AddParticipant(sessionID, userID, username)
	if err != nil {
		t.Fatalf("Failed to add participant first time: %v", err)
	}

	// Try to add same participant again - should not error but not duplicate
	err = db.AddParticipant(sessionID, userID, "updatedusername")
	if err != nil {
		t.Errorf("AddParticipant() with duplicate should not error: %v", err)
	}

	// Verify only one participant record exists
	participants, err := db.GetParticipants(sessionID)
	if err != nil {
		t.Errorf("Failed to get participants: %v", err)
	}

	userParticipants := 0
	for _, p := range participants {
		if p.UserID == userID {
			userParticipants++
		}
	}

	if userParticipants != 1 {
		t.Errorf("Expected 1 participant after duplicate add, got %d", userParticipants)
	}
}

func TestDB_MultipleActiveSessions(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create multiple sessions in different chats
	chatID1 := int64(-1001111111)
	chatID2 := int64(-1002222222)
	creatorID := int64(123456789)

	session1ID, err := db.CreateSession(chatID1, creatorID)
	if err != nil {
		t.Fatalf("Failed to create session 1: %v", err)
	}

	session2ID, err := db.CreateSession(chatID2, creatorID)
	if err != nil {
		t.Fatalf("Failed to create session 2: %v", err)
	}

	// Verify both sessions are active and separate
	session1, err := db.GetActiveSession(chatID1)
	if err != nil {
		t.Errorf("Failed to get session 1: %v", err)
	}
	if session1 == nil || session1.ID != session1ID {
		t.Error("Session 1 not found or incorrect")
	}

	session2, err := db.GetActiveSession(chatID2)
	if err != nil {
		t.Errorf("Failed to get session 2: %v", err)
	}
	if session2 == nil || session2.ID != session2ID {
		t.Error("Session 2 not found or incorrect")
	}

	// End session 1
	err = db.EndSession(session1ID)
	if err != nil {
		t.Errorf("Failed to end session 1: %v", err)
	}

	// Verify session 1 is ended but session 2 is still active
	session1After, err := db.GetActiveSession(chatID1)
	if err != nil {
		t.Errorf("Failed to get session 1 after ending: %v", err)
	}
	if session1After != nil {
		t.Error("Session 1 should be nil after ending")
	}

	session2After, err := db.GetActiveSession(chatID2)
	if err != nil {
		t.Errorf("Failed to get session 2 after ending session 1: %v", err)
	}
	if session2After == nil || session2After.ID != session2ID {
		t.Error("Session 2 should still be active")
	}
}
