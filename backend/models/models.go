package models

type Card struct {
	Rank  string `json:"rank"`
	Suit  string `json:"suit"`
	Value int    `json:"value"`
	Code  string `json:"code"`
}

type PlayState struct {
	Sum      int    `json:"sum"`
	CardPile []Card `json:"cardPile"`
}

type RandomPlayResponse struct {
	PlayState PlayState `json:"playState"`
	PlayHand  []Card    `json:"playHand"`
}

type PlayPhaseTestRequest struct {
	SelectedCard *Card     `json:"selectedCard,omitempty"`
	Go           bool      `json:"go,omitempty"`
	PlayState    PlayState `json:"playState"`
	PlayHand     []Card    `json:"playHand"`
}

type PlayPhaseTestResponse struct {
	Status       string `json:"status"`
	SelectedCard string `json:"selectedCard,omitempty"`
	Message      string `json:"message"`
}

type DealerCutRequest struct {
	SelectedIndex int `json:"selectedIndex"`
}

type DealerCutResponse struct {
	Status     string `json:"status"`
	HumanIndex int    `json:"humanIndex"`
	ComIndex   int    `json:"comIndex"`
	HumanCard  Card   `json:"humanCard"`
	ComCard    Card   `json:"comCard"`
	Dealer     string `json:"dealer"`
	Message    string `json:"message"`
}

type DiscardRequest struct {
	Cards       []Card `json:"cards"`
	IsDealer    bool   `json:"isDealer"`
	Strategy    string `json:"strategy"`
	GameVariant string `json:"gameVariant"`
}

type ScoreRequest struct {
	Cards       []Card `json:"cards"`
	Cut         Card   `json:"cut"`
	IsCrib      bool   `json:"isCrib"`
	GameVariant string `json:"gameVariant"`
}

type GameVariantSummary struct {
	ID                 string `json:"id"`
	Label              string `json:"label"`
	Description        string `json:"description"`
	DealToPlayers      int    `json:"dealToPlayers"`
	DiscardFromPlayers int    `json:"discardFromPlayers"`
	HandSize           int    `json:"handSize"`
}

type DiscardOptionResult struct {
	Expected float64 `json:"expected"`
	Min      int     `json:"min"`
	Max      int     `json:"max"`
	Discard  []Card  `json:"discard"`
	Keep     []Card  `json:"keep"`
}

type EvResult struct {
	Description string                `json:"description"`
	IsDealer    bool                  `json:"isDealer"`
	Cards       []Card                `json:"cards"`
	Options     []DiscardOptionResult `json:"options"`
}

type ScoreBreakdown struct {
	Fifteens int `json:"fifteens"`
	Pairs    int `json:"pairs"`
	Runs     int `json:"runs"`
	Flush    int `json:"flush"`
	Nobs     int `json:"nobs"`
	Total    int `json:"total"`
}

type ScoreResult struct {
	Description string         `json:"description"`
	Total       int            `json:"total"`
	Notes       []string       `json:"notes"`
	Cards       []Card         `json:"cards"`
	Cut         Card           `json:"cut"`
	IsCrib      bool           `json:"isCrib"`
	Breakdown   ScoreBreakdown `json:"breakdown"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
