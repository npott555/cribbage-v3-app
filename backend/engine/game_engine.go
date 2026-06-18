package engine

import "math/rand/v2"

type CribbageGame struct {
	ID            string
	Phase         GamePhase
	Scores        []int
	Players       []Player
	DealtHands    []Hand
	KeptHands     []Hand
	PlayHands     []Hand
	Crib          Hand
	Dealer        int
	CutCard       Card
	RemainingDeck Deck
	PlayState     PlayState
	GameEnded     bool
	RandomSource  *rand.Rand
	Variant       GameVariant
	// WebSocket connections indexed by user ID (exclude from db)
	Connections map[string]any `json:"-"`
}

type GamePhase int

const (
	PhaseInit GamePhase = iota
	PhaseError
	PhaseFindDealer
	PhaseDiscard
	PhaseDiscardError
	PhaseMogging
	PhaseMoggingError
	PhasePlay
	PhasePlayError
	PhaseShow
	PhaseShowError
	PhaseMugginsWindow
	PhaseFinished
)

type Player interface {
	PostKeptHand(Hand)
	// RequestDiscard(Hand, int, bool) DiscardResponse
	RequestMogging(Hand) *Card
	RequestPlayMove(PlayState, Hand) PlayResponse
	// RequestHandScore(Hand, Card) ShowResponse
	// RequestCribScore(Hand, Card) ShowResponse
	QueryMuggins(int, Hand, Card, bool) int
	PostPointsAdded(int)
	// SetPrintDebug(DebugLevel)
	PostGameVariant(GameVariant)
	// RequestBurn(Hand, int, bool) DiscardResponse
	// Request10CardSplit(Hand, bool) MultiDiscardResponse
	PostHumanDiscard(Hand, Hand)
}
