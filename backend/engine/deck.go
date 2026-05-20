package engine

import "math/rand/v2"

type Deck []Card

func NewDeck() Deck {
	deck := make(Deck, 0, 52)
	// Clubs 0, Diamonds 1, Hearts 2, Spades 3
	for suit := Clubs; suit <= Spades; suit++ {
		color := Black
		if suit == Diamonds || suit == Hearts {
			color = Red
		}
		for rank := Ace; rank <= King; rank++ {
			deck = append(deck, Card{Rank: rank, Suit: suit, Color: color})
		}
	}
	return deck
}

// Fisher-Yates shuffle of the entire Deck (52)
func (d Deck) Shuffle(rng *rand.Rand) {
	n := len(d)
	// shuffle decreasing by choosing an index in [0,i] to swap
	for i := n - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		d[i], d[j] = d[j], d[i]
	}
}

/*
Deal cards from the top of the Deck to each player

Shuffle() should be called separately from this (beforehand)
*/
func (d Deck) Deal(playerCount, cardCount int) ([]Hand, Deck, bool) {
	if playerCount < 1 || cardCount < 1 {
		return []Hand{}, Deck{}, false
	}
	totalCards := playerCount * cardCount
	if totalCards > len(d) {
		return []Hand{}, Deck{}, false
	}
	hands := make([]Hand, playerCount)
	// Deal using a tumbling window, not "in ones" (alternating 1 card per player)
	// NOTE: assigning contiguous chunks after FY shuffle is no less biased than alternating
	for i := range playerCount {
		start := i * cardCount
		end := start + cardCount
		hand := make(Hand, cardCount)
		copy(hand, d[start:end])
		hands[i] = hand
	}
	return hands, d[totalCards:], true
}
