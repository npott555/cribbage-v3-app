package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type GameStore struct {
	db *sql.DB
}

func NewGameStore(db *sql.DB) *GameStore {
	return &GameStore{db: db}
}

/**************************************************
***				games table helpers				***
**************************************************/

// CreateGame inserts a new game into the database
func (gs *GameStore) CreateGame(
	ctx context.Context, gameID uuid.UUID,
	state any, seed int64, status string) error {

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = gs.db.ExecContext(
		ctx,
		`INSERT INTO games (id, state, seed, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		gameID,
		stateJSON,
		seed,
		status,
		now,
		now,
	)
	return err
}

// GetGameState retrieves the game state from the database
func (gs *GameStore) GetGameState(ctx context.Context, gameID uuid.UUID) (json.RawMessage, error) {
	var state json.RawMessage
	row := gs.db.QueryRowContext(
		ctx,
		`SELECT state FROM games WHERE id = $1`,
		gameID,
	)
	err := row.Scan(&state)
	if err == sql.ErrNoRows {
		return nil, ErrGameNotFound
	}
	return state, err
}

// UpdateGameState updates the game state and updated_at timestamp
func (gs *GameStore) UpdateGameState(
	ctx context.Context, gameID uuid.UUID, state any) error {

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = gs.db.ExecContext(
		ctx,
		`UPDATE games SET state = $1, updated_at = $2 WHERE id = $3`,
		stateJSON,
		now,
		gameID,
	)
	return err
}

// UpdateGameStatus updates the game status
func (gs *GameStore) UpdateGameStatus(
	ctx context.Context, gameID uuid.UUID, status string) error {

	now := time.Now().UTC()
	_, err := gs.db.ExecContext(
		ctx,
		`UPDATE games SET status = $1, updated_at = $2 WHERE id = $3`,
		status,
		now,
		gameID,
	)
	return err
}

// GetActiveGames retrieves all active games from the database
func (gs *GameStore) GetActiveGames(ctx context.Context, activeStatuses []string) ([]struct {
	ID     uuid.UUID
	State  json.RawMessage
	Seed   int64
	Status string
}, error) {

	query := `SELECT id, state, seed, status FROM games
	WHERE status = ANY($1) ORDER BY created_at DESC`
	// use the activeStatuses whitelist of strings in a postgres format
	rows, err := gs.db.QueryContext(ctx, query, pq.Array(activeStatuses))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []struct {
		ID     uuid.UUID
		State  json.RawMessage
		Seed   int64
		Status string
	}
	for rows.Next() {
		var g struct {
			ID     uuid.UUID
			State  json.RawMessage
			Seed   int64
			Status string
		}
		if err := rows.Scan(&g.ID, &g.State, &g.Seed, &g.Status); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

/**************************************************
***			game_players table helpers			***
**************************************************/

// AddGamePlayer adds a player to a game
func (gs *GameStore) AddGamePlayer(ctx context.Context, gameID uuid.UUID, userID string, seatIndex int) error {
	_, err := gs.db.ExecContext(
		ctx,
		// TODO user_id must be uuid in Go as well?
		`INSERT INTO game_players (game_id, user_id, seat_index)
		 VALUES ($1, $2, $3)`,
		gameID,
		userID,
		seatIndex,
	)
	return err
}

// GetUserGames retrieves all games which one player currently participates in
func (gs *GameStore) GetUserGames(ctx context.Context, userID string) ([]uuid.UUID, error) {
	rows, err := gs.db.QueryContext(
		ctx,
		`SELECT game_id FROM game_players WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var gameIDs []uuid.UUID
	for rows.Next() {
		var gameID uuid.UUID
		if err := rows.Scan(&gameID); err != nil {
			return nil, err
		}
		gameIDs = append(gameIDs, gameID)
	}
	return gameIDs, rows.Err()
}

// GetGamePlayers retrieves all players which one game currently has
func (gs *GameStore) GetGamePlayers(ctx context.Context, gameID uuid.UUID) ([]struct {
	UserID    string
	SeatIndex int
}, error) {

	rows, err := gs.db.QueryContext(
		ctx,
		`SELECT user_id, seat_index FROM game_players WHERE game_id = $1 ORDER BY seat_index`,
		gameID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []struct {
		UserID    string
		SeatIndex int
	}
	for rows.Next() {
		var p struct {
			UserID    string
			SeatIndex int
		}
		if err := rows.Scan(&p.UserID, &p.SeatIndex); err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, rows.Err()
}

// UserInGame checks if a user participates in the provided game
func (gs *GameStore) UserInGame(ctx context.Context, gameID uuid.UUID, userID string) (bool, error) {
	var exists bool
	row := gs.db.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM game_players WHERE game_id = $1 AND user_id = $2)`,
		gameID,
		userID,
	)
	err := row.Scan(&exists)
	return exists, err
}

// GetUserSeatIndex gets the seat index for a user in a game
func (gs *GameStore) GetUserSeatIndex(ctx context.Context, gameID uuid.UUID, userID string) (int, error) {
	var seatIndex int
	row := gs.db.QueryRowContext(
		ctx,
		`SELECT seat_index FROM game_players WHERE game_id = $1 AND user_id = $2`,
		gameID,
		userID,
	)
	err := row.Scan(&seatIndex)
	if err == sql.ErrNoRows {
		return -1, ErrUserNotInGame
	}
	return seatIndex, err
}
