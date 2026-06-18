package api

import (
	"context"
	"log"
	"net/http"

	"cribbage-v3/backend/db"
	"cribbage-v3/backend/models"

	"github.com/google/uuid"
)

// AuthorizeGameAccess returns a middleware that validates game access and enriches context
// It expects:
// - Path parameter "game_id" to be present
// - User to be authenticated (in context as "authenticatedUser")
// It adds to context:
// - "GameID": the parsed game UUID
// - "SeatIndex": the user's seat index in the game
// - "Game": the game state (optional, can be added by caller)
func AuthorizeGameAccess(gameStore *db.GameStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("[AuthorizeGameAccess] Started")
			ctx := r.Context()

			// Extract and validate game_id path parameter
			gameIDStr := r.PathValue("game_id")
			if gameIDStr == "" {
				http.Error(w, db.ErrInvalidGameID.Error(), http.StatusBadRequest)
				return
			}

			gameID, err := uuid.Parse(gameIDStr)
			if err != nil {
				http.Error(w, db.ErrInvalidGameID.Error(), http.StatusBadRequest)
				return
			}

			// Check that game exists
			_, err = gameStore.GetGameState(ctx, gameID)
			if err != nil {
				http.Error(w, db.ErrGameNotFound.Error(), http.StatusNotFound)
				return
			}

			// Extract authenticated user from context
			user, ok := ctx.Value("authenticatedUser").(models.User)
			if !ok {
				http.Error(w, "user not authenticated", http.StatusUnauthorized)
				return
			}

			// Validate user has access to this game
			if err := ValidateGameAccess(ctx, gameID, user, gameStore); err != nil {
				http.Error(w, db.ErrUserNotInGame.Error(), http.StatusForbidden)
				return
			}

			// Get user's seat index
			seatIndex, err := gameStore.GetUserSeatIndex(ctx, gameID, user.ID)
			if err != nil {
				http.Error(w, db.ErrUserNotInGame.Error(), http.StatusForbidden)
				return
			}

			// Enrich context with game information
			ctx = context.WithValue(ctx, "GameID", gameID)
			ctx = context.WithValue(ctx, "SeatIndex", seatIndex)

			next.ServeHTTP(w, r.WithContext(ctx))
			log.Printf("[AuthorizeGameAccess] Finished")
		})
	}
}
