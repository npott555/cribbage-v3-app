package engine

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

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

type PlayResult struct {
	Player      int
	CardPlayed  *Card
	Points      int
	ScoringNote string

	NewState PlayState
	Reset    bool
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
	n := 3
	game.PlayState.CardPile = []Card(deck[:n])
	sum := 0
	for i := range n {
		sum += deck[i].ValueMax10()
	}
	game.PlayState.Sum = sum
	game.PlayState.LastCardPlayer = 1
	game.PlayState.Turn = 0

	return game.PlayState, Hand(deck[n:5])
}

func (game *CribbageGame) RemoveCard(player int, card Card) {
	hand := game.PlayHands[player]
	for i, c := range hand {
		if c == card {
			hand = slices.Delete(hand, i, i+1)
			break
		}
	}
	game.PlayHands[player] = hand
}

func (game CribbageGame) CheckCardOwnership(player int, card Card) bool {
	for _, c := range game.PlayHands[player] {
		if c == card {
			return true
		}
	}
	return false
}

func (game CribbageGame) ValidateMove(move PlayResponse) error {
	state := game.PlayState
	player := move.Player
	if game.Phase != PhasePlay {
		return fmt.Errorf("game is not in play phase")
	}
	if player != state.Turn {
		return fmt.Errorf("not this player's turn")
	}
	if move.Card == nil {
		return nil
	}
	if !game.CheckCardOwnership(player, *move.Card) {
		return fmt.Errorf("player should not currently have this card")
	}
	return nil
}

func (game CribbageGame) PlayMovePossible(player int, state PlayState) bool {
	for _, card := range game.PlayHands[player] {
		if card.ValueMax10()+state.Sum <= game.Variant.Rules.PileLimit {
			return true
		}
	}
	return false
}

func (game *CribbageGame) ApplyPlayMove(move PlayResponse) (PlayResult, error) {
	state := game.PlayState
	player := move.Player
	if move.Card == nil && game.PlayMovePossible(player, state) {
		return PlayResult{}, fmt.Errorf("cannot Go while holding valid card(s)")
	}
	result, err := state.ApplyPlayMove(
		move,
		len(game.PlayHands),
		game.Variant.Rules.PileLimit,
		game.Variant.ScoreStrategy,
	)
	if err != nil {
		return PlayResult{}, err
	}
	if move.Card != nil {
		game.RemoveCard(player, *move.Card)
	}
	return result, nil
}

func (state PlayState) ApplyPlayMove(move PlayResponse, playerCount int, pileLimit int, scoreType ScoreStrategy) (PlayResult, error) {
	player := move.Player
	card := move.Card
	result := PlayResult{
		Player:   player,
		NewState: state,
	}

	if card == nil {
		if state.Passed[player] {
			return result, fmt.Errorf("player already passed")
		}
		result.NewState.Passed[player] = true
		result.Reset = true
		for _, pass := range result.NewState.Passed {
			if !pass {
				result.Reset = false
				break
			}
		}
		result.NewState.Turn = (player + 1) % playerCount
		return result, nil
	}

	if state.Sum+card.ValueMax10() > pileLimit {
		return result, fmt.Errorf("pile sum exceeds %d", pileLimit)
	}

	nextState := state.AddCard(*card, scoreType != ScoreCribbage41)
	result = PlayResult{
		Player:      player,
		CardPlayed:  card,
		Points:      0,
		ScoringNote: "",
		NewState:    nextState,
		Reset:       nextState.Sum == pileLimit,
	}
	result.NewState.LastCardPlayer = player
	result.NewState.Turn = (player + 1) % playerCount
	return result, nil
}

func (state PlayState) AddCard(card Card, clamp bool) PlayState {
	state.CardPile = append(state.CardPile, card)
	if clamp {
		state.Sum += card.ValueMax10()
	} else {
		state.Sum += card.Value()
	}
	return state
}
