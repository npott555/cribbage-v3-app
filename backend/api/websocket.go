package api

import (
	"log"
	"net/http"

	"cribbage-v3/backend/models"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// TODO: restrict to specific origins in production
		// dev allow all origins
		return true
	},
}

// webSocketHandler handles WebSocket connections for a game
func webSocketHandler(gameManager *GameManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Extract auth user from AuthenticateRequest middleware
		user, ok := ctx.Value("authenticatedUser").(models.User)
		if !ok {
			http.Error(w, "user not authenticated", http.StatusUnauthorized)
			return
		}

		// Extract GameID from AuthorizeGameAccess middleware
		gameID, ok := ctx.Value("GameID").(uuid.UUID)
		if !ok {
			http.Error(w, "invalid game ID", http.StatusBadRequest)
			return
		}
		// Verify existence in runtime lookup table
		game, exists := gameManager.GetGame(gameID)
		if !exists {
			http.Error(w, "game not active in runtime", http.StatusNotFound)
			return
		}

		// Upgrade HTTP to WebSocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("[WebSocket] Upgrade error game=%s user=%s: %v", gameID, user.Username, err)
			http.Error(w, "failed to upgrade connection", http.StatusInternalServerError)
			return
		}
		defer conn.Close()
		log.Printf("[WebSocket] Connected game=%s user=%s", gameID, user.Username)

		// [init and] store in connections map
		if game.Connections == nil {
			game.Connections = make(map[string]interface{})
		}
		game.Connections[user.ID] = conn

		// Send initial "connected" message
		err = conn.WriteJSON(map[string]string{
			"type":    "connected",
			"message": "WebSocket connection established",
		})
		if err != nil {
			log.Printf("[WebSocket] Failed to send connected message: %v", err)
			delete(game.Connections, user.ID)
			return
		}

		// Handle incoming messages
		for {
			var msg map[string]interface{}
			err := conn.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("[WebSocket] Unexpected Close Error for game %s user %s: %v", gameID, user.Username, err)
				} else {
					log.Printf("[WebSocket] Read Error for game %s user %s: %v", gameID, user.Username, err)
				}
				delete(game.Connections, user.ID)
				break
			}
			log.Printf("[WebSocket] Message from %s in game %s: %v", user.Username, gameID, msg)
		}

		log.Printf("[WebSocket] Disconnected game=%s user=%s", gameID, user.Username)
	}
}
