package api

import (
	"cribbage-v3/backend/engine"
	"sync"

	"github.com/google/uuid"
)

// GameManager manages the runtime state of active games
type GameManager struct {
	games map[uuid.UUID]*engine.CribbageGame
	mutex sync.RWMutex
}

// NewGameManager creates a new GameManager
func NewGameManager() *GameManager {
	return &GameManager{
		games: make(map[uuid.UUID]*engine.CribbageGame),
	}
}

// AddGame adds a game to the runtime store
func (gm *GameManager) AddGame(gameID uuid.UUID, game *engine.CribbageGame) {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()
	gm.games[gameID] = game
}

// RemoveGame removes a game from the runtime store
func (gm *GameManager) RemoveGame(gameID uuid.UUID) {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()
	delete(gm.games, gameID)
}

// GetGame retrieves a game from the runtime store
func (gm *GameManager) GetGame(gameID uuid.UUID) (*engine.CribbageGame, bool) {
	gm.mutex.RLock()
	defer gm.mutex.RUnlock()
	game, exists := gm.games[gameID]
	return game, exists
}

// GameExists checks if a game exists in the runtime store
func (gm *GameManager) GameExists(gameID uuid.UUID) bool {
	gm.mutex.RLock()
	defer gm.mutex.RUnlock()
	_, exists := gm.games[gameID]
	return exists
}

// AllGames returns all games (for debugging/monitoring)
func (gm *GameManager) AllGames() map[uuid.UUID]*engine.CribbageGame {
	gm.mutex.RLock()
	defer gm.mutex.RUnlock()
	result := make(map[uuid.UUID]*engine.CribbageGame, len(gm.games))
	for k, v := range gm.games {
		result[k] = v
	}
	return result
}
