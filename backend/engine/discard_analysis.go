package engine

import (
	"cribbage-v3/backend/models"
	"sort"
)

type DiscardOption struct {
	Keep    Hand
	Discard Hand
}

func AnalyzeDiscard(hand Hand, isDealer bool, strategy string) models.EvResult {
	options := hand.Split(4)
	domain := Difference(Hand(NewDeck()), hand)
	results := make([]models.DiscardOptionResult, len(options))
	v := GameVariant{
		Type:          GameStandard,
		ScoreStrategy: ScoreCribbage,
		Rules:         RuleFlags{MinimumFlush: 4},
	}

	for i, option := range options {
		ev := option.ExpectedValue(domain, isDealer, v)
		if strategy == "static" {
			ev = option.ExpectedValueStatic(domain, isDealer, v)
		}
		min, max := option.MinMax(domain, isDealer, v)
		results[i] = models.DiscardOptionResult{
			Keep:     option.Keep.ToModels(),
			Discard:  option.Discard.ToModels(),
			Expected: round2(ev),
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
		Description: "Rank each of 15 keep/discard options by their average show score plus crib heuristic",
	}
}

/*
Return E[points] for a DiscardOption (average over all possible cut cards)

Average points from Show plus known points from Crib contribution (no heuristic)
*/
func (opt DiscardOption) ExpectedValue(domain Hand, isDealer bool, v GameVariant) float64 {
	// Expectation is the average of Show points from every possible Starter card
	// Anything in Keep/Discard cannot be a Starter, and we do not know opponent's hand
	show := averageShowScore(domain, opt.Keep, v)
	crib := averageCribScore(domain, opt.Discard, v)
	if isDealer {
		return show + crib
	} else {
		return show - crib
	}
}

func (opt DiscardOption) ExpectedValueStatic(domain Hand, isDealer bool, v GameVariant) float64 {
	show := averageShowScore(domain, opt.Keep, v)
	staticEVs := StaticExpectation(opt.Discard, isDealer)
	if staticEVs == nil {
		return 0
	}
	crib := staticEVs[3] // use Schell numbers
	if isDealer {
		return show + crib
	} else {
		return show - crib
	}
}

// Number of points in Show averaged over all other Starter cards
func averageShowScore(domain, hand Hand, v GameVariant) float64 {
	if len(domain) == 0 {
		return 0
	}
	total := 0
	for _, cut := range domain {
		total += hand.Score(cut, false, v)
	}
	return float64(total) / float64(len(domain))
}

func averageCribScore(domain, discard Hand, v GameVariant) float64 {
	if len(domain) == 0 {
		return 0
	}
	total := 0
	for _, cut := range domain {
		total += discard.Score(cut, true, v)
	}
	return float64(total) / float64(len(domain))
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

func (opt DiscardOption) MinMax(domain Hand, isDealer bool, v GameVariant) (int, int) {
	min, max := 300, 0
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
