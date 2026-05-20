package engine

import (
	"fmt"

	"cribbage-v3/backend/models"
)

type Hand []Card

// Parse Hand from JSON array with rank, suit[, code]
func HandFromModels(cards []models.Card) (Hand, error) {
	hand := make(Hand, len(cards))
	seen := make(map[string]struct{}, len(cards))
	// Convert to Card and uniqueness at the Hand level
	for i, card := range cards {
		parsed, err := CardFromModel(card)
		if err != nil {
			return nil, fmt.Errorf("card %d (%s) parse failed: %w", i, parsed.Code(), err)
		}
		if _, exists := seen[parsed.Code()]; exists {
			return nil, fmt.Errorf("card %d (%s) is duplicate", i, parsed.Code())
		}
		seen[parsed.Code()] = struct{}{}
		hand[i] = parsed
	}
	return hand, nil
}

func (h Hand) ToModels() []models.Card {
	cards := make([]models.Card, len(h))
	for i, card := range h {
		cards[i] = card.ToModel()
	}
	return cards
}

func (hand Hand) Choose(k int) []Hand {
	var result []Hand
	var helper func(start int, current Hand)

	helper = func(start int, current Hand) {
		if len(current) == k {
			h := make(Hand, k)
			copy(h, current)
			result = append(result, h)
			return
		}
		for i := start; i <= len(hand)-(k-len(current)); i++ {
			helper(i+1, append(current, hand[i]))
		}
	}

	helper(0, Hand{})
	return result
}

func (hand Hand) Split(keepSize int) []DiscardOption {
	options := make([]DiscardOption, 0)
	for _, keep := range hand.Choose(keepSize) {
		options = append(options, DiscardOption{
			Keep:    keep,
			Discard: Difference(hand, keep),
		})
	}
	return options
}

func Difference(full, subset Hand) Hand {
	marked := make(map[Card]struct{}, len(subset))
	for _, card := range subset {
		marked[card] = struct{}{}
	}

	diff := make(Hand, 0, len(full)-len(subset))
	for _, card := range full {
		if _, exists := marked[card]; !exists {
			diff = append(diff, card)
		}
	}
	return diff
}
