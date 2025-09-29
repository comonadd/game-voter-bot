package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB represents the database connection and operations
type DB struct {
	conn *sql.DB
}

// Session represents a voting session
type Session struct {
	ID        string
	ChatID    int64
	CreatorID int64
	Status    string
	CreatedAt time.Time
	EndedAt   *time.Time
}

// Participant represents a session participant
type Participant struct {
	SessionID string
	UserID    int64
	Username  string
	JoinedAt  time.Time
}

// Game represents a proposed game in a session
type Game struct {
	ID         int
	SessionID  string
	Name       string
	ProposedBy int64
	CreatedAt  time.Time
}

// TimeSlot represents a proposed time slot in a session
type TimeSlot struct {
	ID         int
	SessionID  string
	TimeText   string
	ProposedBy int64
	CreatedAt  time.Time
}

// GameVote represents a user's vote for a game
type GameVote struct {
	ID        int
	SessionID string
	GameID    int
	UserID    int64
	VotedAt   time.Time
}

// TimeVote represents a user's vote for a time slot
type TimeVote struct {
	ID         int
	TimeSlotID int
	UserID     int64
	VotedAt    time.Time
}

// ConsensusItem represents a game/time combination with consensus
type ConsensusItem struct {
	GameID     int
	GameName   string
	TimeSlotID int
	TimeText   string
	UserIDs    []int64
	UserCount  int
}

// NewDB creates a new database connection

type NewDBFunction func(dbPath string) (*DB, error)

func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}

	if err := db.initTables(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// initTables creates all necessary database tables
func (db *DB) initTables() error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			chat_id INTEGER NOT NULL,
			creator_id INTEGER NOT NULL,
			status TEXT DEFAULT 'active',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			ended_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS games (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			name TEXT NOT NULL,
			proposed_by INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(session_id) REFERENCES sessions(id)
		)`,
		`CREATE TABLE IF NOT EXISTS time_slots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			time_text TEXT NOT NULL,
			proposed_by INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(session_id) REFERENCES sessions(id)
		)`,
		`CREATE TABLE IF NOT EXISTS game_votes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			game_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			voted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(game_id, user_id),
			FOREIGN KEY(game_id) REFERENCES games(id)
		)`,
		`CREATE TABLE IF NOT EXISTS time_votes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			time_slot_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			voted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(time_slot_id, user_id),
			FOREIGN KEY(time_slot_id) REFERENCES time_slots(id)
		)`,
		`CREATE TABLE IF NOT EXISTS participants (
			session_id TEXT,
			user_id INTEGER NOT NULL,
			username TEXT,
			joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY(session_id, user_id),
			FOREIGN KEY(session_id) REFERENCES sessions(id)
		)`,
	}

	for _, tableSQL := range tables {
		if _, err := db.conn.Exec(tableSQL); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

// Session Operations

// CreateSession creates a new voting session
func (db *DB) CreateSession(chatID int64, creatorID int64) (string, error) {
	sessionID := generateUUID()

	query := `INSERT INTO sessions (id, chat_id, creator_id, status, created_at)
		VALUES (?, ?, ?, 'active', CURRENT_TIMESTAMP)`

	_, err := db.conn.Exec(query, sessionID, chatID, creatorID)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	return sessionID, nil
}

// GetActiveSession returns the active session for a chat
func (db *DB) GetActiveSession(chatID int64) (*Session, error) {
	query := `SELECT id, chat_id, creator_id, status, created_at, ended_at
		FROM sessions
		WHERE chat_id = ? AND status = 'active'
		LIMIT 1`

	var session Session
	err := db.conn.QueryRow(query, chatID).Scan(
		&session.ID, &session.ChatID, &session.CreatorID,
		&session.Status, &session.CreatedAt, &session.EndedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active session: %w", err)
	}

	return &session, nil
}

// EndSession marks a session as ended
func (db *DB) EndSession(sessionID string) error {
	query := `UPDATE sessions
		SET status = 'ended', ended_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'active'`

	result, err := db.conn.Exec(query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to end session: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("session not found or already ended")
	}

	return nil
}

// AddParticipant adds a participant to a session
func (db *DB) AddParticipant(sessionID string, userID int64, username string) error {
	var usernamePtr *string
	if username != "" {
		usernamePtr = &username
	}

	query := `INSERT OR IGNORE INTO participants (session_id, user_id, username, joined_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	_, err := db.conn.Exec(query, sessionID, userID, usernamePtr)
	if err != nil {
		return fmt.Errorf("failed to add participant: %w", err)
	}

	return nil
}

// GetParticipants returns all participants for a session
func (db *DB) GetParticipants(sessionID string) ([]Participant, error) {
	query := `SELECT session_id, user_id, username, joined_at
		FROM participants
		WHERE session_id = ?
		ORDER BY joined_at`

	rows, err := db.conn.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get participants: %w", err)
	}
	defer rows.Close()

	var participants []Participant
	for rows.Next() {
		var p Participant
		var username sql.NullString

		err := rows.Scan(&p.SessionID, &p.UserID, &username, &p.JoinedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan participant: %w", err)
		}

		if username.Valid {
			p.Username = username.String
		}

		participants = append(participants, p)
	}

	return participants, nil
}

// Game Operations

// AddGame adds a game to a session
func (db *DB) AddGame(sessionID string, gameName string, proposedBy int64) (int, error) {
	query := `INSERT INTO games (session_id, name, proposed_by, created_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	result, err := db.conn.Exec(query, sessionID, gameName, proposedBy)
	if err != nil {
		return 0, fmt.Errorf("failed to add game: %w", err)
	}

	gameID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get game ID: %w", err)
	}

	return int(gameID), nil
}

// GetGames returns all games for a session
func (db *DB) GetGames(sessionID string) ([]Game, error) {
	query := `SELECT id, session_id, name, proposed_by, created_at
		FROM games
		WHERE session_id = ?
		ORDER BY created_at`

	rows, err := db.conn.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get games: %w", err)
	}
	defer rows.Close()

	var games []Game
	for rows.Next() {
		var g Game
		err := rows.Scan(&g.ID, &g.SessionID, &g.Name, &g.ProposedBy, &g.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan game: %w", err)
		}
		games = append(games, g)
	}

	return games, nil
}

func (db *DB) GetAllGames() ([]Game, error) {
	query := `SELECT id, session_id, name, proposed_by, created_at
		FROM games
		ORDER BY created_at`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get games: %w", err)
	}
	defer rows.Close()

	var games []Game
	for rows.Next() {
		var g Game
		err := rows.Scan(&g.ID, &g.SessionID, &g.Name, &g.ProposedBy, &g.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan game: %w", err)
		}
		games = append(games, g)
	}

	return games, nil
}

// Time Slot Operations

// AddTimeSlot adds a time slot to a session
func (db *DB) AddTimeSlot(sessionID string, timeText string, proposedBy int64) (int, error) {
	query := `INSERT INTO time_slots (session_id, time_text, proposed_by, created_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	result, err := db.conn.Exec(query, sessionID, timeText, proposedBy)
	if err != nil {
		return 0, fmt.Errorf("failed to add time slot: %w", err)
	}

	timeSlotID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get time slot ID: %w", err)
	}

	return int(timeSlotID), nil
}

// GetTimeSlots returns all time slots for a session
func (db *DB) GetTimeSlots(sessionID string) ([]TimeSlot, error) {
	query := `SELECT id, session_id, time_text, proposed_by, created_at
		FROM time_slots
		WHERE session_id = ?
		ORDER BY created_at`

	rows, err := db.conn.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get time slots: %w", err)
	}
	defer rows.Close()

	var timeSlots []TimeSlot
	for rows.Next() {
		var ts TimeSlot
		err := rows.Scan(&ts.ID, &ts.SessionID, &ts.TimeText, &ts.ProposedBy, &ts.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan time slot: %w", err)
		}
		timeSlots = append(timeSlots, ts)
	}

	return timeSlots, nil
}

// Voting Operations

// VoteForGame adds a vote for a game
func (db *DB) VoteForGame(sessionID string, gameID int, userID int64) error {
	query := `INSERT OR IGNORE INTO game_votes (session_id, game_id, user_id, voted_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	_, err := db.conn.Exec(query, sessionID, gameID, userID)
	if err != nil {
		return fmt.Errorf("failed to vote for game: %w", err)
	}

	return nil
}

// VoteForTimeSlot adds a vote for a time slot
func (db *DB) VoteForTimeSlot(sessionID string, timeSlotID int, userID int64) error {
	query := `INSERT OR IGNORE INTO time_votes (session_id, time_slot_id, user_id, voted_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	_, err := db.conn.Exec(query, sessionID, timeSlotID, userID)
	if err != nil {
		return fmt.Errorf("failed to vote for time slot: %w", err)
	}

	return nil
}

// RemoveGameVote removes a user's vote for a game
func (db *DB) RemoveGameVote(sessionID string, gameID int, userID int64) error {
	query := `DELETE FROM game_votes WHERE session_id = ? AND game_id = ? AND user_id = ?`

	_, err := db.conn.Exec(query, sessionID, gameID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove game vote: %w", err)
	}

	return nil
}

// RemoveTimeVote removes a user's vote for a time slot
func (db *DB) RemoveTimeVote(sessionID string, timeSlotID int, userID int64) error {
	query := `DELETE FROM time_votes WHERE session_id = ? AND time_slot_id = ? AND user_id = ?`

	_, err := db.conn.Exec(query, sessionID, timeSlotID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove time vote: %w", err)
	}

	return nil
}

// GetGameVotes returns all votes for a specific game
func (db *DB) GetGameVotes(sessionID string, gameID int) ([]GameVote, error) {
	query := `SELECT id, session_id, game_id, user_id, voted_at
		FROM game_votes
		WHERE session_id = ? AND game_id = ?
		ORDER BY voted_at`

	rows, err := db.conn.Query(query, sessionID, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to get game votes: %w", err)
	}
	defer rows.Close()

	var votes []GameVote
	for rows.Next() {
		var v GameVote
		err := rows.Scan(&v.ID, &v.SessionID, &v.GameID, &v.UserID, &v.VotedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan game vote: %w", err)
		}
		votes = append(votes, v)
	}

	return votes, nil
}

// GetTimeVotes returns all votes for a specific time slot
func (db *DB) GetTimeVotes(sessionID string, timeSlotID int) ([]TimeVote, error) {
	query := `SELECT id, time_slot_id, user_id, voted_at
		FROM time_votes
		WHERE time_slot_id = ? AND session_id = ?
		ORDER BY voted_at`

	rows, err := db.conn.Query(query, timeSlotID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get time votes: %w", err)
	}
	defer rows.Close()

	var votes []TimeVote
	for rows.Next() {
		var v TimeVote
		err := rows.Scan(&v.ID, &v.TimeSlotID, &v.UserID, &v.VotedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan time vote: %w", err)
		}
		votes = append(votes, v)
	}

	return votes, nil
}

// Consensus Operations

// FindConsensus finds all game/time combinations with 2+ votes
func (db *DB) FindConsensus(sessionID string) ([]ConsensusItem, error) {
	query := `
		SELECT
			g.id as game_id,
			g.name as game_name,
			ts.id as time_slot_id,
			ts.time_text,
			COUNT(DISTINCT gv.user_id) as user_count,
			GROUP_CONCAT(DISTINCT gv.user_id) as user_ids
		FROM games g
		JOIN game_votes gv ON g.id = gv.game_id
		JOIN time_slots ts ON g.session_id = ts.session_id
		JOIN time_votes tv ON ts.id = tv.time_slot_id AND gv.user_id = tv.user_id
		WHERE g.session_id = ?
		GROUP BY g.id, ts.id
		HAVING COUNT(DISTINCT gv.user_id) >= 2
		ORDER BY user_count DESC, g.name, ts.time_text`

	rows, err := db.conn.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to find consensus: %w", err)
	}
	defer rows.Close()

	var consensus []ConsensusItem
	for rows.Next() {
		var item ConsensusItem
		var userIDsStr string

		err := rows.Scan(&item.GameID, &item.GameName, &item.TimeSlotID,
			&item.TimeText, &item.UserCount, &userIDsStr)
		if err != nil {
			return nil, fmt.Errorf("failed to scan consensus item: %w", err)
		}

		// Parse user IDs from comma-separated string
		if userIDsStr != "" {
			userIDStrings := strings.Split(userIDsStr, ",")
			item.UserIDs = make([]int64, 0, len(userIDStrings))
			for _, userIDStr := range userIDStrings {
				var userID int64
				if _, err := fmt.Sscanf(strings.TrimSpace(userIDStr), "%d", &userID); err == nil {
					item.UserIDs = append(item.UserIDs, userID)
				}
			}
		}

		consensus = append(consensus, item)
	}

	return consensus, nil
}

// CheckForNewConsensus checks if there is any consensus in the session
func (db *DB) CheckForNewConsensus(sessionID string) (bool, error) {
	consensus, err := db.FindConsensus(sessionID)
	if err != nil {
		return false, err
	}
	return len(consensus) > 0, nil
}

// GetNonVoters returns participants who haven't voted for any game or time slot
func (db *DB) GetNonVoters(sessionID string) ([]int64, error) {
	query := `
		SELECT p.user_id
		FROM participants p
		WHERE p.session_id = ?
		AND p.user_id NOT IN (
			SELECT DISTINCT gv.user_id
			FROM games g
			JOIN game_votes gv ON g.id = gv.game_id
			WHERE g.session_id = ?
		)
		AND p.user_id NOT IN (
			SELECT DISTINCT tv.user_id
			FROM time_slots ts
			JOIN time_votes tv ON ts.id = tv.time_slot_id
			WHERE ts.session_id = ?
		)`

	rows, err := db.conn.Query(query, sessionID, sessionID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get non-voters: %w", err)
	}
	defer rows.Close()

	var nonVoters []int64
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("failed to scan non-voter: %w", err)
		}
		nonVoters = append(nonVoters, userID)
	}

	return nonVoters, nil
}

// Utility Functions

// generateUUID generates a simple UUID for testing purposes
func generateUUID() string {
	return fmt.Sprintf("session-%d", time.Now().UnixNano())
}
