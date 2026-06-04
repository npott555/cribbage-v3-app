package engine

import "math/rand/v2"

type PlayResponse struct {
	Player int
	Card   *Card
}

type PlayState struct {
	CardPile       Hand
	Sum            int
	Turn           int
	LastCardPlayer int
	Passed         []bool
	PileNumber     int
}

func NewPlayState(dealer, playerCount int) PlayState {
	return PlayState{
		PileNumber:     1,
		CardPile:       make([]Card, 0),
		Sum:            0,
		Passed:         make([]bool, playerCount),
		LastCardPlayer: -1,
		Turn:           (dealer + 1) % playerCount,
	}
}

func GetRandomPlay() (PlayState, Hand) {
	deck := NewDeck()
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	deck.Shuffle(rng)

	game := &CribbageGame{
		Dealer: 0,
		Variant: GameVariant{
			Type:          GameStandard,
			ScoreStrategy: ScoreCribbage,
			NumPlayers:    2,
			Rules:         RuleFlags{PileLimit: 31},
		},
		//Players: make([]Player, 2),
	}
	//game.Phase = PhasePlay
	game.PlayState = NewPlayState(game.Dealer, 2)
	game.PlayState.CardPile = []Card{deck[0], deck[1]}
	game.PlayState.Sum = deck[0].ValueMax10() + deck[1].ValueMax10()
	game.PlayState.LastCardPlayer = 1
	game.PlayState.Turn = 0

	return game.PlayState, Hand(deck[2:5])
}
