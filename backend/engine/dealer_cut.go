package engine

import (
	"fmt"
	"math/rand/v2"
)

type DealerCutResult struct {
	HumanIndex int
	ComIndex   int
	HumanCard  Card
	ComCard    Card
	Dealer     string
}

func SelectFirstDealer(humanIndex int) (DealerCutResult, error) {
	deck := NewDeck()
	if humanIndex < 0 || humanIndex >= len(deck) {
		return DealerCutResult{}, fmt.Errorf("selected index must be between 0 and 51")
	}

	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	deck.Shuffle(rng)
	humanCard := deck[humanIndex]

	comIndex := rng.IntN(len(deck))
	for comIndex == humanIndex || deck[comIndex].Rank == humanCard.Rank {
		comIndex = rng.IntN(len(deck))
	}
	comCard := deck[comIndex]

	dealer := "human"
	if comCard.Rank < humanCard.Rank {
		dealer = "computer"
	}

	return DealerCutResult{
		HumanIndex: humanIndex,
		ComIndex:   comIndex,
		HumanCard:  humanCard,
		ComCard:    comCard,
		Dealer:     dealer,
	}, nil
}
