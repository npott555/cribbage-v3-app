package engine

import (
	"fmt"
	"sort"
	"strings"
)

type ShowCount interface {
	TotalPoints() int
	ScoringNote() string
	ScoreBreakdown() ScoreBreakdown
}

type CribbageCount struct {
	Features []ScoreFeature
}

// Score as a hand or crib, using the cut Card and Variant's rules
func (h Hand) Score(cut Card, isCrib bool, v GameVariant) int {
	return h.ShowCount(cut, isCrib, v).TotalPoints()
}

func (h Hand) ShowCount(cut Card, isCrib bool, v GameVariant) CribbageCount {
	switch v.ScoreStrategy {
	case ScoreNoddy, ScoreNoddy4Card:
		return h.NoddyCount(cut, v)
	case ScoreCostly:
		return h.CostlyCount(cut)
	default:
		return h.CribbageCount(cut, isCrib, v.Rules.MinimumFlush)
	}
}

func (h Hand) CribbageCount(cut Card, isCrib bool, minFlush int) CribbageCount {
	raw := []RawFeature{h.FifteenFeature(cut)}
	raw = append(raw, h.RunFeature(cut))
	pair, ok := MergePairs(h.PairFeatures(cut))
	if ok {
		raw = append(raw, pair...)
	}
	raw = append(raw, h.FlushFeature(cut, isCrib, minFlush))
	raw = append(raw, h.NobsFeature(cut))

	features := []ScoreFeature{}
	for _, rf := range raw {
		if rf.Amount > 0 {
			f, ok := rf.toScoreFeature(ScoreCribbage)
			// ignore invalid or worthless features
			if ok {
				features = append(features, f)
			}
		}
	}
	return CribbageCount{Features: features}
}

func (h Hand) NoddyCount(cut Card, v GameVariant) CribbageCount {
	raw := []RawFeature{h.FifteenFeature(cut)}
	if v.ScoreStrategy != ScoreNoddy4Card {
		// pagat has no sum points in 4-Card Noddy
		raw = append(raw, h.SumFeatures(cut, 25, false)...)
		raw = append(raw, h.SumFeatures(cut, 31, false)...)
	}
	raw = append(raw, h.RunFeature(cut))
	pair, ok := MergePairs(h.PairFeatures(cut))
	if ok {
		raw = append(raw, pair...)
	}
	raw = append(raw, h.FlushFeature(cut, false, v.Rules.MinimumFlush))
	raw = append(raw, h.KnaveNoddyFeature(cut))

	features := []ScoreFeature{}
	for _, rf := range raw {
		if rf.Amount > 0 {
			if f, ok := rf.toScoreFeature(v.ScoreStrategy); ok {
				features = append(features, f)
			}
		}
	}
	return CribbageCount{Features: features}
}

func (h Hand) CostlyCount(cut Card) CribbageCount {
	raw := h.SumFeatures(cut, 15, false)
	raw = append(raw, h.SumFeatures(cut, 25, true)...)
	raw = append(raw, h.SumFeatures(cut, 31, true)...)
	// 2,J matching cut suit is 4 to holder, otherwise 2 to holder
	raw = append(raw, h.JackDeuceFeatures(cut)...)
	raw = append(raw, h.ColoursFeature(cut))
	pair, ok := MergePairs(h.PairFeatures(cut))
	if ok {
		raw = append(raw, pair...)
	}

	features := []ScoreFeature{}
	for _, rf := range raw {
		if rf.Amount > 0 {
			if f, ok := rf.toScoreFeature(ScoreCostly); ok {
				features = append(features, f)
			}
		}
	}
	return CribbageCount{Features: features}
}

func (c CribbageCount) TotalPoints() int {
	total := 0
	for _, f := range c.Features {
		total += f.Points
	}
	return total
}

func (c CribbageCount) ScoringNote() string {
	var sb strings.Builder
	for _, f := range c.Features {
		sb.WriteString(f.Note)
	}
	return sb.String()
}

func (c CribbageCount) ScoreBreakdown() ScoreBreakdown {
	b := ScoreBreakdown{}
	for _, f := range c.Features {
		switch f.Type {
		case ScoreSum15:
			b.Fifteens += f.Points
		case ScoreRun:
			b.Runs += f.Points
		case ScorePair, ScoreThreeKind, ScoreFourKind:
			b.Pairs += f.Points
		case ScoreFlush:
			b.Flush += f.Points
		case ScoreNobs:
			b.Nobs += f.Points
		default:
			// cancel conversion upon Noddy score types?
			// 25, 31, Knave Noddy
		}
		b.Total += f.Points
	}
	return b
}

// ------------------------------------------------------- //

type ScoreFeature struct {
	Type   ScoreType
	Note   string
	Points int
}

type ScoreType int

const (
	ScoreSum15 ScoreType = iota // +2 in Crib and Noddy, card count in Costly
	ScoreRun
	ScorePair
	ScoreThreeKind
	ScoreFourKind
	ScoreFlush
	ScoreNobs
	// Additional for Noddy
	ScoreSum25
	ScoreSum31
	ScoreKnaveNoddy
	// Additional for Costly Colours
	ScoreColours
	ScoreJack
	ScoreRightJack
	ScoreDeuce
	ScoreRightDeuce
)

func (st ScoreType) String() string {
	return []string{
		"Fifteen",
		"Run",
		"Pair",
		"Three of a kind (pair royal)",
		"Four of a kind (double pair royal)",
		"Flush",
		"Nobs",
		"Twenty-five",
		"Thirty-one",
		"Knave Noddy",
		"Colours",
		"Jack",
		"His Nob (Right Jack)",
		"Deuce",
		"Right Deuce",
	}[st]
}

type RawFeature struct {
	Type   ScoreType
	Amount int
	/* Overloaded interpretation:
	- Run Length for Runs
	- Sum Constituents for 15/25/31 (Noddy, Costly only)
	- Flush size
	- 2/3/4 matching to Pair, ThreeKind, FourKind
	*/
	Length int
}

// Convert any Raw Feature after passing a basic sanity check
func (f RawFeature) toScoreFeature(scoreType ScoreStrategy) (ScoreFeature, bool) {
	converted := ScoreFeature{
		Type:   f.Type,
		Note:   f.String(scoreType),
		Points: f.value(scoreType),
	}
	switch f.Type {
	case ScoreSum15:
		// Max 12 fifteens from 5555ff in 9-Card
		// if length==0 (default) || length>2 (costly)
		if 1 <= f.Amount && f.Amount < 13 {
			return converted, true
		}
	case ScoreSum25, ScoreSum31:
		if f.Length > 2 {
			return converted, true
		}
	case ScoreRun:
		// Minimum run of 3, but up to 6 in the 9-Card variant
		if 3 <= f.Length && f.Length < 7 {
			return converted, true
		}
	case ScorePair:
		// Deck has up to 4 cards of the same Rank (unique Suits)
		if 1 <= f.Amount && f.Amount < 5 {
			return converted, true
		}
	case ScoreThreeKind:
		if 1 <= f.Amount && f.Amount < 3 {
			return converted, true
		}
	case ScoreFourKind:
		if f.Amount == 1 {
			return converted, true
		}
	case ScoreFlush:
		if f.Length >= 3 {
			return converted, true
		}
	case ScoreNobs, ScoreKnaveNoddy, ScoreJack, ScoreRightJack, ScoreDeuce, ScoreRightDeuce:
		if f.Amount == 1 {
			return converted, true
		}
	case ScoreColours:
		if 2 <= f.Amount && f.Amount < 7 {
			return converted, true
		}
	}
	return ScoreFeature{}, false
}

func (f RawFeature) String(scoreType ScoreStrategy) string {
	// Handle unique feature in Costly Colours first
	if f.Type == ScoreColours && f.Amount > 0 {
		// get ScoringNote using the Amount as index
		note := []string{
			"[X]",
			"Three in colour",
			"Three in suit",
			"Four in colour and two in suit",
			"Four in color and three in suit",
			"Four in suit (Costly Colours)",
		}
		return fmt.Sprintf("%s for %d; ", note[f.Amount-1], f.Amount)
	}
	// else handle other Types normally
	switch f.Amount {
	case 0:
		// indicate that an unwanted feature got through
		return "[X]; "
	case 1:
		// One instance of this feature in the Hand
		// e.g. Nobs or Knave Noddy can only be here
		if f.Type == ScoreRun {
			return fmt.Sprintf("Run of %d for %d; ", f.Length, f.value(scoreType))
		} else {
			return fmt.Sprintf("%s for %d; ", f.Type, f.value(scoreType))
		}
	default:
		// Multiple instances of this feature in the Hand (use plural)
		var feature string
		switch f.Type {
		case ScoreSum15:
			feature = "fifteens"
		case ScoreSum25:
			feature = "twenty-fives"
		case ScoreSum31:
			feature = "thirty-ones"
		case ScoreRun:
			feature = fmt.Sprintf("runs of %d", f.Length)
		case ScorePair:
			feature = "pairs"
		case ScoreThreeKind:
			// 9-Card variant has a hand of 6 where 2x3 of a Rank is possible
			feature = "pairs royal"
		default:
			// no multiplicity for Flush, Nobs, Knave Noddy
			// not possible for 4 of a kind
		}
		return fmt.Sprintf("%d %s for %d; ", f.Amount, feature, f.value(scoreType))
	}
}

func (f RawFeature) value(scoreType ScoreStrategy) int {
	switch f.Type {
	case ScoreSum15:
		if f.Length == 0 {
			// Normal 15, worth +2 each in Cribbage and Noddy
			return f.Amount * 2
		} else {
			// Count of cards like 25 and 31
			// TODO need another Merge helper
			return f.Length
		}
	case ScoreSum25, ScoreSum31:
		return f.Length
	case ScoreRun:
		if f.Length == 3 {
			switch scoreType {
			case ScoreNoddy, ScoreNoddy4Card:
				f.Length = 2
			}
		}
		// Run of N * Multiplicity
		return f.Length * f.Amount
	case ScorePair:
		return 2 * f.Amount
	case ScoreThreeKind:
		if scoreType == ScoreCostly {
			// no need for amount, always a Hand of 3 plus 1 cut
			return 9
		}
		return 6 * f.Amount
	case ScoreFourKind:
		if scoreType == ScoreCostly {
			return 18
		}
		return 12 * f.Amount
	case ScoreFlush:
		return f.Length
	case ScoreNobs, ScoreKnaveNoddy:
		return 1
	case ScoreColours:
		return f.Amount
	case ScoreJack, ScoreDeuce:
		return 2
	case ScoreRightJack, ScoreRightDeuce:
		return 4
	}

	return 0
}

// ------------------------------------------------------- //

func (h Hand) FifteenFeature(cut Card) RawFeature {
	h = append(h, cut)
	n := len(h)
	values := make([]int, n)
	for i, card := range h {
		values[i] = card.ValueMax10()
	}

	count := 0
	for mask := 3; mask < (1 << n); mask++ {
		sum := 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				sum += values[i]
			}
		}
		if sum == 15 {
			count++
		}
	}
	return RawFeature{
		Type:   ScoreSum15,
		Amount: count,
		Length: 0,
	}
}

// TODO will not distinguish possible 2 runs of 3 in 9-Card variant
func (h Hand) RunFeature(cut Card) RawFeature {
	// multiplicity of any runs found
	counts := make(map[Rank]int)
	for _, card := range h {
		counts[card.Rank]++
	}
	counts[cut.Rank]++
	// only need rank from each card; extract and sort
	ranks := make([]int, 0)
	for r := range counts {
		ranks = append(ranks, int(r))
	}
	sort.Ints(ranks)

	maxPoints := 0
	bestAmount := 0 // run multiplicity
	bestLength := 0 // run length
	for i := 0; i < len(ranks); i++ {
		runLen := 1
		multiplier := counts[Rank(ranks[i])]
		// look for runs starting at every index
		for j := i + 1; j < len(ranks); j++ {
			// current card is 1 rank above the previous
			if ranks[j] == 1+ranks[j-1] {
				runLen++
				multiplier *= counts[Rank(ranks[j])]
			} else {
				// run broken
				break
			}
		}
		if runLen >= 3 {
			points := runLen * multiplier
			if points > maxPoints {
				maxPoints = points
				bestLength = runLen
				bestAmount = multiplier
			}
		}
	}
	return RawFeature{
		Type:   ScoreRun,
		Amount: bestAmount,
		Length: bestLength,
	}
}

func (h Hand) PairFeatures(cut Card) []RawFeature {
	// Count occurrences of Card ranks
	counts := make(map[Rank]int)
	for _, card := range h {
		counts[card.Rank]++
	}
	counts[cut.Rank]++

	features := make([]RawFeature, 0)
	for _, n := range counts {
		switch n {
		case 2:
			features = append(features, RawFeature{Type: ScorePair, Amount: 1, Length: 2})
		case 3:
			features = append(features, RawFeature{Type: ScoreThreeKind, Amount: 1, Length: 3})
		case 4:
			features = append(features, RawFeature{Type: ScoreFourKind, Amount: 1, Length: 4})
		}
	}
	return features
}

// Collapse identical Pairs into a single feature with larger 'amount'
func MergePairs(f []RawFeature) ([]RawFeature, bool) {
	if len(f) == 0 {
		return []RawFeature{}, false
	}
	// Pair Features are identical when they share Type
	// Normalize by using the sum of Amount for any identical features
	nums := make([]int, 3)
	for _, rf := range f {
		// TODO amount is always 1?
		switch rf.Type {
		case ScorePair:
			nums[0] += rf.Amount
		case ScoreThreeKind:
			nums[1] += rf.Amount
		case ScoreFourKind:
			nums[2] += rf.Amount
		default:
			// other ScoreTypes cause failure
			return []RawFeature{}, false
		}
	}
	// 9-Card variant allows for hand size of 6+1
	// Merge any combinations of 1x2, 2x2, 3x2, 1x3, 2x3, 1x4
	features := make([]RawFeature, 0)
	for i, n := range nums {
		if n > 0 {
			f := RawFeature{
				Type:   ScoreType(int(ScorePair) + i),
				Amount: n,
				Length: i + 2,
			}
			features = append(features, f)
		}
	}
	return features, true
}

func (h Hand) FlushFeature(cut Card, isCrib bool, min int) RawFeature {
	n := len(h)
	if n == 0 {
		return RawFeature{Type: ScoreFlush, Amount: 0}
	}
	// Generalized flush rule: require entire Hand to match suit
	suit := h[0].Suit
	count := 0
	for _, c := range h {
		if c.Suit == suit {
			count++
		}
	}
	// Cribbage requires whole hand, Noddy will be 3/3 or 3/4 or 4/4
	if count < min {
		return RawFeature{Type: ScoreFlush, Amount: 0}
	}
	// More points possible when Starter card matches
	if cut.Suit == suit {
		if count == n {
			// always fire for Cribbage at this point
			// flush in hand and starter
			return RawFeature{Type: ScoreFlush, Amount: 1, Length: n + 1}
		} else {
			// flush of 3 in 4-Card Noddy, isCrib does not matter
			// flush smaller than hand, cannot include matching starter
			return RawFeature{Type: ScoreFlush, Amount: 1, Length: count}
		}
	} else {
		// flush in hand, no matching starter
		// not counted for Show Crib
		if isCrib {
			return RawFeature{Type: ScoreFlush, Amount: 0}
		}
		return RawFeature{Type: ScoreFlush, Amount: 1, Length: count}
	}
}

func (h Hand) NobsFeature(cut Card) RawFeature {
	for _, card := range h {
		if card.Rank == Jack && card.Suit == cut.Suit {
			return RawFeature{Type: ScoreNobs, Amount: 1}
		}
	}
	return RawFeature{Type: ScoreNobs, Amount: 0}
}

func (h Hand) KnaveNoddyFeature(cut Card) RawFeature {
	f := h.NobsFeature(cut)
	f.Type = ScoreKnaveNoddy
	return f
}

// should not be used for 15s unless features can be folded into Amount
func (h Hand) SumFeatures(cut Card, target int, acesEleven bool) []RawFeature {
	h = append(h, cut)
	n := len(h)
	values := make([]int, n)
	for i, card := range h {
		values[i] = card.ValueMax10()
		if acesEleven && card.Rank == Ace {
			values[i] = 11
		}
	}

	features := make([]RawFeature, 0)
	for mask := 3; mask < (1 << n); mask++ {
		// subset sum of included cards
		sum := 0
		// count of constituent cards making the target sum
		cards := 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				sum += values[i]
				cards++
			}
		}
		if sum == target {
			switch target {
			case 15:
				f := RawFeature{Type: ScoreSum15, Amount: 1, Length: cards}
				features = append(features, f)
			case 25:
				f := RawFeature{Type: ScoreSum25, Amount: 1, Length: cards}
				features = append(features, f)
			case 31:
				f := RawFeature{Type: ScoreSum31, Amount: 1, Length: cards}
				features = append(features, f)
			}
		}
	}
	return features
}

func (h Hand) JackDeuceFeatures(cut Card) []RawFeature {
	features := []RawFeature{}
	for _, card := range h {
		switch card.Rank {
		case Jack:
			// Jack matching Starter is 4, otherwise 2
			j := RawFeature{
				Type:   ScoreJack,
				Amount: 1,
			}
			if card.Suit == cut.Suit {
				j.Type = ScoreRightJack
			}
			features = append(features, j)
		case Two:
			d := RawFeature{
				Type:   ScoreDeuce,
				Amount: 1,
			}
			if card.Suit == cut.Suit {
				d.Type = ScoreRightDeuce
			}
			features = append(features, d)
		}
	}
	return features
}

func (h Hand) ColoursFeature(cut Card) RawFeature {
	/* Points from 3 cards plus Starter:
	- Three in colour 2
	- Three in suit 3
	- Four in colour, two in suit 4
	- Four in colour, three in suit 5
	- Four in suit 6 for "Costly Colours"
	*/
	hand := append(h, cut)
	colors := make(map[Color]int)
	suits := make(map[Suit]int)
	// count amount per Suit and Red/Black
	for _, c := range hand {
		// TODO just use the Card's field?
		color := Black
		if c.Suit == Diamonds || c.Suit == Hearts {
			color = Red
		}
		colors[color]++
		suits[c.Suit]++
	}
	// score based on highest color and suit
	maxColor := 0
	for _, n := range colors {
		if n > maxColor {
			maxColor = n
		}
	}
	maxSuit := 0
	for _, n := range suits {
		if n > maxSuit {
			maxSuit = n
		}
	}

	points := 0
	switch {
	case maxColor == 4 && maxSuit == 4:
		points = 6
	case maxColor == 4 && maxSuit == 3:
		points = 5
	case maxColor == 4 && maxSuit == 2:
		points = 4
	case maxSuit == 3:
		points = 3
	case maxColor == 3:
		points = 2
	}
	return RawFeature{Type: ScoreColours, Amount: points}
}
