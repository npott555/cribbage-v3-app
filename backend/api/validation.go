package api

import (
	"context"
	"errors"

	"cribbage-v3/backend/db"
	"cribbage-v3/backend/models"

	"github.com/google/uuid"
)

// ValidationErrors
var (
	ErrGameNotFound  = errors.New("game not found")
	ErrUserNotInGame = errors.New("user does not belong to this game")
	ErrWrongSeat     = errors.New("user is not the correct player for this action")
	ErrInvalidGameID = errors.New("invalid game ID format")
)

// ValidateGameAccess validates that a user has access to a specific game
func ValidateGameAccess(
	ctx context.Context, gameID uuid.UUID,
	user models.User, gameStore *db.GameStore) error {
	// Check if user exists as some (game, user) in game_players table
	inGame, err := gameStore.UserInGame(ctx, gameID, user.ID)
	if err != nil {
		return err
	}
	if !inGame {
		return ErrUserNotInGame
	}
	return nil
}

// ValidatePlayerSeat validates that a user sent a request when it was their turn (=game_seat)
func ValidatePlayerSeat(
	ctx context.Context, gameID uuid.UUID,
	user models.User, expectedSeat int, gameStore *db.GameStore) error {
	if err := ValidateGameAccess(ctx, gameID, user, gameStore); err != nil {
		return err
	}
	seatIndex, err := gameStore.GetUserSeatIndex(ctx, gameID, user.ID)
	if err != nil {
		return err
	}
	// Verify the requested user's seat matches the Game struct's Turn
	if seatIndex != expectedSeat {
		return ErrWrongSeat
	}
	return nil
}
