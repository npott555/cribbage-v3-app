package api

import (
	"cribbage-v3/backend/auth"
	"cribbage-v3/backend/db"
	"cribbage-v3/backend/engine"
	"cribbage-v3/backend/models"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func RegisterRoutes(mux *http.ServeMux, authStore *auth.Store, gameStore *db.GameStore, gameManager *GameManager) {
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("POST /api/auth/register", register(authStore))
	mux.HandleFunc("POST /api/auth/login", login(authStore))
	mux.HandleFunc("GET /api/game-variants", gameVariants)
	mux.HandleFunc("POST /api/analyze/discard", analyzeDiscard)
	mux.HandleFunc("POST /api/analyze/score", analyzeScore)
	mux.HandleFunc("GET /api/play-phase-test/random", randomPlayPhaseTest)
	mux.HandleFunc("POST /api/play-phase-test/play", submitPlayPhaseTest)
	mux.HandleFunc("POST /api/game/dealer-cut", dealerCut)
	// gameID, "created", seed
	mux.Handle(
		"POST /api/game/new",
		authStore.AuthenticateRequest(
			newGameHandler(gameStore, gameManager)),
	)
	mux.Handle(
		"POST /api/game/{game_id}/dealer-select",
		authStore.AuthenticateRequest(
			AuthorizeGameAccess(gameStore)(
				chooseDealerHandler(gameStore, gameManager)),
		),
	)
	mux.Handle(
		"GET /api/games/{game_id}/ws",
		authStore.AuthenticateRequest(
			AuthorizeGameAccess(gameStore)(
				webSocketHandler(gameManager)),
		),
	)
}

func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:4200")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, models.HealthResponse{Status: "ok"})
}

func register(authStore *auth.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAuthError(w, http.StatusBadRequest, "invalid JSON request")
			return
		}

		if err := authStore.Register(r.Context(), req.Username, req.Password); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, auth.ErrUsernameTaken) {
				status = http.StatusConflict
			}
			writeAuthError(w, status, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, models.AuthResponse{
			Success: true,
			Message: "Account created",
		})
	}
}

func login(authStore *auth.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAuthError(w, http.StatusBadRequest, "invalid JSON request")
			return
		}

		response, err := authStore.Login(r.Context(), req.Username, req.Password)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, auth.ErrInvalidCredentials) {
				status = http.StatusUnauthorized
			}
			writeAuthError(w, status, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, response)
	}
}

func gameVariants(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, engine.GameVariantSummaries())
}

func dealerCut(w http.ResponseWriter, r *http.Request) {
	var req models.DealerCutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	result, err := engine.SelectFirstDealer(req.SelectedIndex)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// TODO start game.Deal and include in response
	writeJSON(w, http.StatusOK, models.DealerCutResponse{
		Status:     "ok",
		HumanIndex: result.HumanIndex,
		ComIndex:   result.ComIndex,
		HumanCard:  result.HumanCard.ToModel(),
		ComCard:    result.ComCard.ToModel(),
		Dealer:     result.Dealer,
		Message:    dealerCutMessage(result),
	})
}

func dealerCutMessage(result engine.DealerCutResult) string {
	if result.Dealer == "human" {
		return fmt.Sprintf("%s has a lower rank than %s, you deal first!", result.HumanCard.Symbol(), result.ComCard.Symbol())
	}
	return fmt.Sprintf("%s has a higher rank than %s, COM deals first!", result.HumanCard.Symbol(), result.ComCard.Symbol())
}

func randomPlayPhaseTest(w http.ResponseWriter, r *http.Request) {
	playState, playHand := engine.GetRandomPlay()
	writeJSON(w, http.StatusOK, models.RandomPlayResponse{
		PlayState: models.PlayState{
			Sum:      playState.Sum,
			CardPile: playState.CardPile.ToModels(),
		},
		PlayHand: playHand.ToModels(),
	})
}

func submitPlayPhaseTest(w http.ResponseWriter, r *http.Request) {
	var req models.PlayPhaseTestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	if (req.SelectedCard == nil && !req.Go) || (req.SelectedCard != nil && req.Go) {
		writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
			Status:  "rejected",
			Message: "choose exactly one card or Go",
		})
		return
	}

	cardPile, err := engine.HandFromModels(req.PlayState.CardPile)
	if err != nil {
		writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
			Status:  "rejected",
			Message: err.Error(),
		})
		return
	}
	playHand, err := engine.HandFromModels(req.PlayHand)
	if err != nil {
		writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
			Status:  "rejected",
			Message: err.Error(),
		})
		return
	}

	game := engine.CribbageGame{
		Phase: engine.PhasePlay,
		PlayState: engine.PlayState{
			CardPile:       cardPile,
			Sum:            req.PlayState.Sum,
			Turn:           0,
			LastCardPlayer: 1,
			Passed:         []bool{false, false},
			PileNumber:     1,
		},
		PlayHands: []engine.Hand{playHand, nil},
		Variant:   engine.GameVariant{Type: engine.GameStandard}.Normalize(),
	}

	var card *engine.Card
	if req.SelectedCard != nil {
		parsedCard, err := engine.CardFromModel(*req.SelectedCard)
		if err != nil {
			writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
				Status:  "rejected",
				Message: err.Error(),
			})
			return
		}
		card = &parsedCard
	}

	move := engine.PlayResponse{Player: game.PlayState.Turn, Card: card}
	if err := game.ValidateMove(move); err != nil {
		writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
			Status:       "rejected",
			SelectedCard: selectedCardCode(req.SelectedCard),
			Message:      err.Error(),
		})
		return
	}
	if _, err := game.ApplyPlayMove(move); err != nil {
		writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
			Status:       "rejected",
			SelectedCard: selectedCardCode(req.SelectedCard),
			Message:      err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, models.PlayPhaseTestResponse{
		Status:       "accepted",
		SelectedCard: selectedCardCode(req.SelectedCard),
		Message:      acceptedPlayMessage(req),
	})
}

func selectedCardCode(card *models.Card) string {
	if card == nil {
		return ""
	}
	return card.Code
}

func acceptedPlayMessage(req models.PlayPhaseTestRequest) string {
	if req.Go {
		return "Go accepted"
	}
	return "play accepted"
}

func analyzeDiscard(w http.ResponseWriter, r *http.Request) {
	var req models.DiscardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if len(req.Cards) != 6 {
		writeError(w, http.StatusBadRequest, "discard analysis requires exactly 6 cards")
		return
	}
	variant, ok := requestVariant(req.GameVariant)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown game variant")
		return
	}

	hand, err := engine.HandFromModels(req.Cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, engine.AnalyzeDiscard(hand, req.IsDealer, req.Strategy, variant))
}

func analyzeScore(w http.ResponseWriter, r *http.Request) {
	var req models.ScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	variant, ok := requestVariant(req.GameVariant)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown game variant")
		return
	}
	// check for n or n+1 cards in the request to match GameVariant
	size := engine.HandSize(variant.Normalize())
	if len(req.Cards) != size && len(req.Cards) != size+1 {
		m := fmt.Sprintf("score can be only requested by (%d Cards, Cut) or (%d Cards) and the final card is assumed as cut", size, size+1)
		writeError(w, http.StatusBadRequest, m)
		return
	}
	// Pull (Cards and Cut) from request, fallback to ([:4] and [4])
	cards := req.Cards
	cut := req.Cut
	if len(cards) == size+1 {
		cards = cards[:size]
		cut = cards[size]
	}
	hand, err := engine.HandFromModels(cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cutCard, err := engine.CardFromModel(cut)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	count := hand.ShowCount(cutCard, req.IsCrib, variant)
	writeJSON(w, http.StatusOK, models.ScoreResult{
		Cards:       hand.ToModels(),
		Cut:         cutCard.ToModel(),
		IsCrib:      req.IsCrib,
		Breakdown:   count.ScoreBreakdown().ToModel(),
		Notes:       strings.Split(count.ScoringNote(), "; "),
		Total:       count.TotalPoints(),
		Description: fmt.Sprintf("Score for Hand of %d Cards plus Starter", size),
	})
}

func requestVariant(id string) (engine.GameVariant, bool) {
	return engine.GameVariantFromID(id)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:4200")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: message})
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.AuthResponse{
		Success: false,
		Message: message,
	})
}

/*
Read POST request with gameVariant[, seed] from authenticated user.

Create a new Game struct and add it to the database and hashmap.
*/
func newGameHandler(gameStore *db.GameStore, gameManager *GameManager) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get authenticated user from context
		user, ok := auth.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "user not authenticated")
			return
		}
		// Parse into request struct for a valid user
		var req models.NewGameRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON request")
			return
		}
		// Get enum game variant from string
		variant, ok := requestVariant(req.GameVariant)
		if !ok {
			writeError(w, http.StatusBadRequest, "unknown game variant")
			return
		}
		// Generate seed or take user-provided value
		var seed int64
		if req.Seed != nil {
			seed = *req.Seed
		} else {
			seed = rand.Int64()
		}

		// Create new game
		gameID := uuid.New()
		game := &engine.CribbageGame{
			ID:           gameID.String(),
			Variant:      variant.Normalize(),
			Dealer:       0,
			Phase:        engine.PhaseInit,
			Scores:       []int{0, 0},
			Players:      []engine.Player{},
			RandomSource: rand.New(rand.NewPCG(uint64(seed), uint64(seed+1))),
			GameEnded:    false,
			Connections: make(map[string]interface{}),
		}
		// Use DATABASE service to insert new game and human player
		if err := gameStore.CreateGame(r.Context(), gameID, game, seed, "active"); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create game")
			return
		}
		if err := gameStore.AddGamePlayer(r.Context(), gameID, user.ID, 0); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to add player to game")
			return
		}
		// Use RUNTIME service to add to hashmap
		gameManager.AddGame(gameID, game)
		// Return HTTP response
		writeJSON(w, http.StatusCreated, models.NewGameResponse{
			GameID: gameID.String(),
			Status: "created",
			Seed:   seed,
		})
	})
}

func chooseDealerHandler(gameStore *db.GameStore, gameManager *GameManager) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse into request struct for a valid user
		var req models.DealerCutRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON request")
			return
		}
		result, err := engine.SelectFirstDealer(req.SelectedIndex)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, models.DealerCutResponse{
			Status:     "ok",
			HumanIndex: result.HumanIndex,
			ComIndex:   result.ComIndex,
			HumanCard:  result.HumanCard.ToModel(),
			ComCard:    result.ComCard.ToModel(),
			Dealer:     result.Dealer,
			Message:    dealerCutMessage(result),
		})
	})
}

func foo(w http.ResponseWriter, r *http.Request) http.Handler {
	_ = r.PathValue("game_id")
	/*
		1. AuthenticateRequest
		token in session table
		sessions.user_id -> authenticated user

		2. Load game metadata
		select from games table WHERE id = $1, id

		3. Verify that status column is in "active" whitelist

		4. Verify player participation
		seat_index from game_players where game_id=id and user_id from auth token

		5. Load runtime game from hashmap (game_id key)

		6. Use existing validation from game.Players[seat_index]

		7. Apply move if valid

		8. Persist snapshot (do not include yet)
	*/

	/*
		Session finds the user_id
		User finds the game_id
		Game finds the runtime Struct and seat
		Seat gets game.Players[i] for existing validation
	*/
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {},
	)
}
