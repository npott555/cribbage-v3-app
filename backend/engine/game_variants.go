package engine

import "cribbage-v3/backend/models"

/*
Variants of Cribbage are split into:
- core configuration
- rule toggles
- pluggable behaviors
e.g. deal amount, misere scoring, different play rules
*/
type GameVariant struct {
	Type GameType
	// variants are usually only for 2, but include explicitly
	NumPlayers int
	// amount of cards to deal
	DealToPlayers int
	DealPerPlayer []int // optional for distinct values
	// amount expected from discard
	DiscardFromPlayers int
	DiscardPerPlayer   []int // optional for distinct values
	BurnFromPlayers    int
	// amount of cards = numPlayers * discard + extra
	CribSize int
	// extra cards to complete crib, or 0
	DealToCrib int
	// dealer drops some cards for a smaller crib
	BurnFromCrib int
	// points to win and end Game
	TargetScore int
	// number of card piles before Play phase ends
	NumPiles int
	// sum of cards before pile reset
	Rules         RuleFlags
	ScoreStrategy ScoreStrategy
}

type GameType int

const (
	// Normal
	GameStandard GameType = iota // (121) deal 6, discard 2
	// Larger deals
	Game5Card // (61) deal 5, discard 2, one pile per play
	Game7Card // (181) deal 7, discard 2, play normally with 5
	Game9Card // (363) deal 9, discard 3, play normally with 6
	// Multiplayer
	Game3PlayerType1 // (121) deal 5, discard 1 and 1 to crib
	Game3PlayerType2 // (121) deal 6, discard 2, dealer burn 2 from crib
	Game4Player      // (121) deal 5, discard 1
	Game5Player      // (121) deal 5, dealer burns 1
	Game6Player      // (121) deal 5, dealer burns 2 from crib
	// Special (e.g. Solitaire)
	GameCheating  // COM can see HumanPlayer's deal and discard decision
	GameNoDiscard // (121) deal 4 to players and crib
	GameShotgun   // (31) deal 4 to player, no crib
	GameSoloType1 // score 2 hands, 1 crib
	GameSoloType2 // score 1 hand, 1 crib and reuse starter card
	Game8Card     // (121) deal 8, discard 2, burn 2, play normally with 4
	Game41        // TODO Play pile to 41 and other stuff
	// 10-Card
	Game10CardType1 // (121) deal 10, discard 2 and keep 2x4, select 1x4 for play phase
	Game10CardType2 // Play 2x4, Show 2x4
	Game10CardType3 // Play 8, Show 2x4
	GameCanadian    // deal 10 to dealer and player on the left, split goes to teammate
	// Teams
	Game2Team2Player // Game4Player with 2x2
	Game2Team3Player // Game6Player with 2x3
	Game3Team2Player // Game6Player with 3x2
	Game3Team3Player // (181) 3x3, deal 5, burn 3 from crib
	// Cousin games
	GameNoddy      // (31) deal 3, noddy (counts, play, no crib)
	GameNoddy4Card // (61) deal 4, noddy with special scoring
	GameNoddy5Card // (61) deal 5, burn 2, noddy
	GameNoddyCrib  // (61) deal 5, discard 2, noddy + crib
	GameCostly
)

type ScoreStrategy int

const (
	ScoreCribbage ScoreStrategy = iota
	ScoreNoddy
	ScoreNoddy4Card
	ScoreCostly
	ScoreCribbage41
)

type RuleFlags struct {
	Muggins  bool
	Lowball  bool
	SkipPlay bool
	// both Hands and Crib
	SkipShow bool
	// only Crib in Show
	SkipHands bool
	// only Hands in Show
	SkipCrib       bool
	AutoScore      bool
	ZeroPenalty    int
	PileLimit      int
	OnePile        bool
	Skunk          int
	DoubleSkunk    int
	ExtraHands     []Hand
	ExtraPlayHands []Hand
	MinimumFlush   int
}

func GameVariantFromID(id string) (GameVariant, bool) {
	if id == "" {
		return GameVariant{Type: GameStandard}.Normalize(), true
	}
	gameType, ok := gameTypesByID[id]
	if !ok {
		return GameVariant{}, false
	}
	return GameVariant{Type: gameType}.Normalize(), true
}

// Simplified Variant to use on frontend
func GameVariantSummaries() []models.GameVariantSummary {
	summaries := make([]models.GameVariantSummary, len(gameVariantOptions))
	for i, option := range gameVariantOptions {
		variant := GameVariant{Type: option.Type}.Normalize()
		summaries[i] = models.GameVariantSummary{
			ID:                 option.ID,
			Label:              option.Label,
			Description:        option.Description,
			DealToPlayers:      variant.DealToPlayers,
			DiscardFromPlayers: variant.DiscardFromPlayers,
			HandSize:           option.handSize(variant),
		}
	}
	return summaries
}

func (g GameVariant) Normalize() GameVariant {
	g.NumPlayers = 2
	g.TargetScore = 121
	g.NumPiles = 20
	g.Rules.PileLimit = 31
	g.ScoreStrategy = ScoreCribbage
	g.Rules.MinimumFlush = 4

	switch g.Type {
	case GameStandard:
		g.DealToPlayers = 6
		g.DiscardFromPlayers = 2
		g.CribSize = 4
	case Game5Card:
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 2
		g.CribSize = 4
		g.Rules.OnePile = true
		g.TargetScore = 61
	case Game7Card:
		g.DealToPlayers = 7
		g.DiscardFromPlayers = 2
		g.DealToCrib = 1
		g.CribSize = 5
		g.TargetScore = 181
	case Game9Card:
		g.DealToPlayers = 9
		g.DiscardFromPlayers = 3
		g.CribSize = 6
		g.TargetScore = 363
	case Game3PlayerType1:
		g.NumPlayers = 3
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.DealToCrib = 1
		g.CribSize = 4
	case Game3PlayerType2:
		g.NumPlayers = 3
		g.DealToPlayers = 6
		g.DiscardFromPlayers = 2
		g.BurnFromCrib = 2
		g.CribSize = 4
	case Game4Player:
		g.NumPlayers = 4
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.CribSize = 4
	case Game5Player:
		g.NumPlayers = 5
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.BurnFromCrib = 1
		g.CribSize = 4
	case Game6Player:
		g.NumPlayers = 6
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.BurnFromCrib = 2
		g.CribSize = 4
	case GameNoDiscard:
		g.DealToPlayers = 4
		g.DiscardFromPlayers = 0
		g.DealToCrib = 4
		g.CribSize = 4
	case GameShotgun:
		g.DealToPlayers = 4
		g.DiscardFromPlayers = 0
		g.CribSize = 0
		g.TargetScore = 31
		g.Rules.SkipShow = true
	case GameSoloType1, GameSoloType2:
		g.NumPlayers = 1
		g.DealToPlayers = 6
		g.DiscardFromPlayers = 2
		if g.Type == GameSoloType2 {
			g.DealToCrib = 2
		}
		g.CribSize = 4
	case Game8Card:
		g.DealToPlayers = 8
		g.BurnFromPlayers = 2
		g.DiscardFromPlayers = 2
		g.CribSize = 4
	case Game41:
		g.DealToPlayers = 6
		g.DiscardFromPlayers = 2
		g.CribSize = 4
		g.ScoreStrategy = ScoreCribbage41
		g.Rules.OnePile = true
		g.Rules.PileLimit = 41
	case Game10CardType1, Game10CardType2, Game10CardType3:
		g.DealToPlayers = 10
		g.DiscardFromPlayers = 2
		g.CribSize = 4
	case GameCanadian:
		g.NumPlayers = 4
		g.DealToPlayers = 10
		g.DiscardFromPlayers = 1
		g.CribSize = 4
	case Game2Team2Player:
		g.NumPlayers = 4
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.CribSize = 4
	case Game2Team3Player, Game3Team2Player:
		g.NumPlayers = 6
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.BurnFromCrib = 2
		g.CribSize = 4
		g.TargetScore = 181
	case Game3Team3Player:
		g.NumPlayers = 9
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 1
		g.BurnFromCrib = 3
		g.CribSize = 6
		g.TargetScore = 363
	case GameNoddy:
		g.DealToPlayers = 3
		g.CribSize = 0
		g.TargetScore = 31
		g.ScoreStrategy = ScoreNoddy
		g.Rules.MinimumFlush = 3
		g.Rules.OnePile = true
	case GameNoddy4Card:
		g.DealToPlayers = 4
		g.CribSize = 0
		g.TargetScore = 61
		g.ScoreStrategy = ScoreNoddy4Card
		g.Rules.MinimumFlush = 3
		g.Rules.OnePile = true
	case GameNoddy5Card:
		g.DealToPlayers = 5
		g.BurnFromPlayers = 2
		g.CribSize = 0
		g.TargetScore = 61
		g.ScoreStrategy = ScoreNoddy
		g.Rules.MinimumFlush = 3
		g.Rules.OnePile = true
	case GameNoddyCrib:
		g.DealToPlayers = 5
		g.DiscardFromPlayers = 2
		g.CribSize = 4
		g.TargetScore = 61
		g.ScoreStrategy = ScoreNoddy
		g.Rules.MinimumFlush = 3
	case GameCostly:
		g.DealToPlayers = 3
		g.CribSize = 0
		g.ScoreStrategy = ScoreCostly
	case GameCheating:
		g.DealToPlayers = 6
		g.DiscardFromPlayers = 2
		g.CribSize = 4
	}

	if g.CribSize == 0 {
		g.Rules.SkipCrib = true
	}
	g.Rules.Skunk = g.TargetScore - 31
	g.Rules.DoubleSkunk = g.TargetScore - 61

	return g
}

type gameVariantOption struct {
	ID          string
	Label       string
	Description string
	Type        GameType
	HandSize    int
}

func (option gameVariantOption) handSize(variant GameVariant) int {
	if option.HandSize > 0 {
		return option.HandSize
	}
	return variant.DealToPlayers - variant.DiscardFromPlayers - variant.BurnFromPlayers
}

var gameVariantOptions = []gameVariantOption{
	{ID: "standard", Label: "Standard Cribbage", Description: "121 points, deal 6, discard 2, hand of 4.", Type: GameStandard},
	{ID: "5-card", Label: "5-Card Cribbage", Description: "61 points, deal 5, discard 2, one pile per play.", Type: Game5Card},
	{ID: "7-card", Label: "7-Card Cribbage", Description: "181 points, deal 7, discard 2, hand of 5.", Type: Game7Card},
	{ID: "9-card", Label: "9-Card Cribbage", Description: "363 points, deal 9, discard 3, hand of 6.", Type: Game9Card},
	{ID: "3-player-5", Label: "3 Player (5-Card)", Description: "121 points, deal 5, discard 1, one card dealt to crib.", Type: Game3PlayerType1},
	{ID: "3-player-6", Label: "3 Player (6-Card)", Description: "121 points, deal 6, discard 2, dealer burns 2 from crib.", Type: Game3PlayerType2},
	{ID: "4-player", Label: "4 Player", Description: "121 points, deal 5, discard 1.", Type: Game4Player},
	{ID: "5-player", Label: "5 Player", Description: "121 points, deal 5, discard 1, dealer burns 1 from crib.", Type: Game5Player},
	{ID: "6-player", Label: "6 Player", Description: "121 points, deal 5, discard 1, dealer burns 2 from crib.", Type: Game6Player},
	{ID: "no-discard", Label: "Random Cribbage", Description: "121 points, deal 4, no player discard, crib is dealt.", Type: GameNoDiscard},
	{ID: "shotgun", Label: "Shotgun Cribbage", Description: "31 points, deal 4, no crib, show scoring skipped.", Type: GameShotgun},
	{ID: "solo-1", Label: "Solitaire Cribbage #1", Description: "Score 2 hands and 1 crib (sequential discard).", Type: GameSoloType1},
	{ID: "solo-2", Label: "Solitaire Cribbage #2", Description: "Score 1 hand and 1 crib, reusing starter card.", Type: GameSoloType2},
	{ID: "8-card", Label: "8-Card Cribbage", Description: "121 points, deal 8, discard 2, burn 2, hand of 4.", Type: Game8Card},
	{ID: "41", Label: "Cribbage 41", Description: "121 points, standard show scoring with play pile limit of 41.", Type: Game41},
	{ID: "10-card-1", Label: "10-Card Cribbage #1", Description: "Deal 10, discard 2, keep two hands of 4.", Type: Game10CardType1, HandSize: 4},
	{ID: "10-card-2", Label: "10-Card Cribbage #2", Description: "Play two hands of 4, show two hands of 4.", Type: Game10CardType2, HandSize: 4},
	{ID: "10-card-3", Label: "10-Card Cribbage #3", Description: "Play 8 cards, show two hands of 4.", Type: Game10CardType3, HandSize: 4},
	{ID: "canadian", Label: "Canadian Doubles", Description: "Four-player 10-card variant.", Type: GameCanadian, HandSize: 4},
	{ID: "2-team-2", Label: "Doubles Cribbage", Description: "Two teams of two, using 4-player deal and discard rules.", Type: Game2Team2Player},
	{ID: "2-team-3", Label: "Two Teams (6 Player)", Description: "Two teams of three, 181 points.", Type: Game2Team3Player},
	{ID: "3-team-2", Label: "Three Teams (6 Player)", Description: "Three teams of two, 181 points.", Type: Game3Team2Player},
	{ID: "3-team-3", Label: "Three Teams (9 Player)", Description: "Three teams of three, 363 points.", Type: Game3Team3Player},
	{ID: "noddy", Label: "Noddy", Description: "31 points, deal 3, no crib, noddy scoring.", Type: GameNoddy},
	{ID: "noddy-4", Label: "4-Card Noddy", Description: "61 points, deal 4, noddy scoring without 25/31 show sums.", Type: GameNoddy4Card},
	{ID: "noddy-5", Label: "5-Card Noddy", Description: "61 points, deal 5, burn 2, noddy scoring.", Type: GameNoddy5Card},
	{ID: "noddy-crib", Label: "Noddy with Crib", Description: "61 points, deal 5, discard 2, noddy scoring with crib.", Type: GameNoddyCrib},
	{ID: "costly-colours", Label: "Costly Colours", Description: "Three-card cousin game with colour, jack, deuce, and sum scoring.", Type: GameCostly},
	{ID: "cheating", Label: "Cheating Computer", Description: "Standard cribbage variant for computer-player experiments.", Type: GameCheating},
}

var gameTypesByID = map[string]GameType{}

func init() {
	for _, option := range gameVariantOptions {
		gameTypesByID[option.ID] = option.Type
	}
}
