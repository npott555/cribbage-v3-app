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
