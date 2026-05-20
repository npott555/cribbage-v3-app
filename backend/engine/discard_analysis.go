package engine

import (
	"cribbage-v3/backend/models"
	"sort"
)

type DiscardOption struct {
	Keep    Hand
	Discard Hand
}

func AnalyzeDiscard(hand Hand, isDealer bool) models.EvResult {
	options := hand.Split(4)
	domain := Difference(Hand(NewDeck()), hand)
	results := make([]models.DiscardOptionResult, len(options))

	for i, option := range options {
		baseScore := averageShowScore(domain, option.Keep)
		cribValue := heuristicCribValue(option.Discard)
		expected := baseScore + cribValue
		if !isDealer {
			expected = baseScore - cribValue
		}

		min, max := option.MinMax(domain, isDealer)
		results[i] = models.DiscardOptionResult{
			Keep:     option.Keep.ToModels(),
			Discard:  option.Discard.ToModels(),
			Expected: round2(expected),
			Min:      min,
			Max:      max,
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Expected > results[j].Expected
	})

	return models.EvResult{
		Cards:       hand.ToModels(),
		IsDealer:    isDealer,
		Options:     results,
		Description: "Rank each of 15 keep/discard options by average show score plus crib heuristic",
	}
}

// Number of points in Show averaged over all other Starter cards
func averageShowScore(domain, hand Hand) float64 {
	if len(domain) == 0 {
		return 0
	}
	total := 0
	for _, cut := range domain {
		total += hand.ScoreBreakdown(cut, false).Total
	}
	return float64(total) / float64(len(domain))
}

func (opt DiscardOption) MinMax(domain Hand, isDealer bool) (int, int) {
	min, max := 300, 0
	v := GameVariant{Type: GameType(ScoreCribbage), Rules: RuleFlags{MinimumFlush: 4}}
	for _, cut := range domain {
		hand := opt.Keep.Score(cut, false, v)
		crib := opt.Discard.Score(cut, true, v)
		if !isDealer {
			crib = -crib
		}
		points := hand + crib
		if points < min {
			min = points
		}
		if points > max {
			max = points
		}
	}
	return min, max
}

func heuristicCribValue(discard Hand) float64 {
	points := 0.0
	for i := 0; i < len(discard)-1; i++ {
		for j := i + 1; j < len(discard); j++ {
			if discard[i].ValueMax10()+discard[j].ValueMax10() == 15 {
				points += 2
			}
			if discard[i].Rank == discard[j].Rank {
				points += 2
			}
			if absInt(int(discard[i].Rank)-int(discard[j].Rank)) <= 2 {
				points += 0.5
			}
		}
	}
	return points
}

// Convert to 2-digit precision
func round2(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// a if a>b else b
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
