package db

import "errors"

var (
	ErrGameNotFound  = errors.New("game not found")
	ErrGameNotActive = errors.New("game not active")
	ErrUserNotInGame = errors.New("user does not belong to this game")
	ErrWrongSeat     = errors.New("user is not the correct player for this action")
	ErrInvalidGameID = errors.New("invalid game ID format")
)
