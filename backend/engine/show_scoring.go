package engine

import (
	"sort"

	"cribbage-v3/backend/models"
)

type ScoreBreakdown struct {
	Fifteens int
	Runs     int
	Pairs    int
	Flush    int
	Nobs     int
	Total    int
}

func (hand Hand) ScoreBreakdown(cut Card, isCrib bool) ScoreBreakdown {
	breakdown := ScoreBreakdown{
		Fifteens: hand.FifteenPoints(cut),
		Pairs:    hand.PairPoints(cut),
		Runs:     hand.RunPoints(cut),
		Flush:    hand.FlushPoints(cut, isCrib),
		Nobs:     hand.NobsPoints(cut),
	}
	breakdown.Total = breakdown.Fifteens + breakdown.Pairs + breakdown.Runs + breakdown.Flush + breakdown.Nobs
	return breakdown
}

func (sb ScoreBreakdown) ToModel() models.ScoreBreakdown {
	return models.ScoreBreakdown{
		Fifteens: sb.Fifteens,
		Pairs:    sb.Pairs,
		Runs:     sb.Runs,
		Flush:    sb.Flush,
		Nobs:     sb.Nobs,
		Total:    sb.Total,
	}
}

func (hand Hand) FifteenPoints(cut Card) int {
	cards := append(append(Hand{}, hand...), cut)
	values := make([]int, len(cards))
	for i, card := range cards {
		values[i] = card.ValueMax10()
	}

	points := 0
	for mask := 3; mask < (1 << len(cards)); mask++ {
		sum := 0
		for i := range cards {
			if mask&(1<<i) != 0 {
				sum += values[i]
			}
		}
		if sum == 15 {
			points += 2
		}
	}
	return points
}

func (hand Hand) RunPoints(cut Card) int {
	cards := append(append(Hand{}, hand...), cut)
	counts := make(map[Rank]int)
	for _, card := range cards {
		counts[card.Rank]++
	}

	ranks := make([]int, 0, len(counts))
	for rank := range counts {
		ranks = append(ranks, int(rank))
	}
	sort.Ints(ranks)

	maxPoints := 0
	for i := range ranks {
		runLen := 1
		multiplier := counts[Rank(ranks[i])]
		for j := i + 1; j < len(ranks); j++ {
			if ranks[j] != ranks[j-1]+1 {
				break
			}
			runLen++
			multiplier *= counts[Rank(ranks[j])]
		}
		if runLen >= 3 {
			points := runLen * multiplier
			if points > maxPoints {
				maxPoints = points
			}
		}
	}
	return maxPoints
}

func (hand Hand) PairPoints(cut Card) int {
	cards := append(append(Hand{}, hand...), cut)
	counts := make(map[Rank]int)
	for _, card := range cards {
		counts[card.Rank]++
	}

	points := 0
	for _, count := range counts {
		if count > 1 {
			points += count * (count - 1)
		}
	}
	return points
}

func (hand Hand) FlushPoints(cut Card, isCrib bool) int {
	if len(hand) == 0 {
		return 0
	}

	suit := hand[0].Suit
	for _, card := range hand {
		if card.Suit != suit {
			return 0
		}
	}
	if cut.Suit == suit {
		return len(hand) + 1
	}
	if isCrib {
		return 0
	}
	return len(hand)
}

func (hand Hand) NobsPoints(cut Card) int {
	for _, card := range hand {
		if card.Rank == Jack && card.Suit == cut.Suit {
			return 1
		}
	}
	return 0
}
