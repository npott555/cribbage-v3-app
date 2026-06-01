package api

import (
	"cribbage-v3/backend/engine"
	"cribbage-v3/backend/models"
	"encoding/json"
	"net/http"
	"strings"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/game-variants", gameVariants)
	mux.HandleFunc("POST /api/analyze/discard", analyzeDiscard)
	mux.HandleFunc("POST /api/analyze/score", analyzeScore)
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, models.HealthResponse{Status: "ok"})
}

func gameVariants(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, engine.GameVariantSummaries())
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
	if len(req.Cards) != 4 && len(req.Cards) != 5 {
		writeError(w, http.StatusBadRequest, "score requires 4 hand cards plus a cut card, or 5 selected cards using the final card as cut")
		return
	}
	variant, ok := requestVariant(req.GameVariant)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown game variant")
		return
	}

	// Pull (Cards and Cut) from request, fallback to ([:4] and [4])
	cards := req.Cards
	cut := req.Cut
	if len(cards) == 5 {
		cut = cards[4]
		cards = cards[:4]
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
		Description: "Score for Hand of 4 Cards plus Starter",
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
