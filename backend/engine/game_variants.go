package engine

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

var gameTypesByID = map[string]GameType{
	"standard":       GameStandard,
	"5-card":         Game5Card,
	"7-card":         Game7Card,
	"9-card":         Game9Card,
	"3-player-5":     Game3PlayerType1,
	"3-player-6":     Game3PlayerType2,
	"4-player":       Game4Player,
	"5-player":       Game5Player,
	"6-player":       Game6Player,
	"cheating":       GameCheating,
	"no-discard":     GameNoDiscard,
	"shotgun":        GameShotgun,
	"solo-1":         GameSoloType1,
	"solo-2":         GameSoloType2,
	"8-card":         Game8Card,
	"41":             Game41,
	"10-card-1":      Game10CardType1,
	"10-card-2":      Game10CardType2,
	"10-card-3":      Game10CardType3,
	"canadian":       GameCanadian,
	"2-team-2":       Game2Team2Player,
	"2-team-3":       Game2Team3Player,
	"3-team-2":       Game3Team2Player,
	"3-team-3":       Game3Team3Player,
	"noddy":          GameNoddy,
	"noddy-4":        GameNoddy4Card,
	"noddy-5":        GameNoddy5Card,
	"noddy-crib":     GameNoddyCrib,
	"costly-colours": GameCostly,
}
