package engine

import (
	"cribbage-v3/backend/models"
	"fmt"
	"strconv"
)

type Rank int

const (
	Ace Rank = iota + 1
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
)

type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

type Color int

const (
	Black Color = iota
	Red
)

type Card struct {
	Rank  Rank
	Suit  Suit
	Color Color
}

func (c Card) ValueMax10() int {
	switch c.Rank {
	case Jack, Queen, King:
		return 10
	default:
		return int(c.Rank)
	}
}

func (c Card) Value() int {
	return int(c.Rank)
}

// e.g. Ace of Clubs -> "AC"
func (c Card) Code() string {
	return c.Rank.String() + c.Suit.Code()
}

// e.g. Ace of Clubs -> "A♣"
func (c Card) Symbol() string {
	return c.Rank.String() + c.Suit.Symbol()
}

func (c Card) ToModel() models.Card {
	return models.Card{
		Rank:  c.Rank.String(),
		Suit:  c.Suit.String(),
		Value: c.ValueMax10(),
		Code:  c.Code(),
	}
}

// Parse Card from JSON of rank, suit[, code]
func CardFromModel(card models.Card) (Card, error) {
	// enum Rank from string
	rank, err := rankFromString(card.Rank)
	if err != nil && card.Code != "" {
		// parse with suit removed
		rank, err = rankFromCode(card.Code)
	}
	if err != nil {
		return Card{}, err
	}

	// enum Suit from string
	suit, err := suitFromString(card.Suit)
	if err != nil && card.Code != "" {
		// parse with rank removed
		suit, err = suitFromCode(card.Code)
	}
	if err != nil {
		return Card{}, err
	}

	color := Black
	if suit == Diamonds || suit == Hearts {
		color = Red
	}
	return Card{Rank: rank, Suit: suit, Color: color}, nil
}

// e.g. Ace -> "A"
func (r Rank) String() string {
	switch r {
	case Ace:
		return "A"
	case Ten:
		return "10"
	case Jack:
		return "J"
	case Queen:
		return "Q"
	case King:
		return "K"
	default:
		return strconv.Itoa(int(r))
	}
}

// e.g. Clubs -> "clubs"
func (s Suit) String() string {
	switch s {
	case Clubs:
		return "clubs"
	case Diamonds:
		return "diamonds"
	case Hearts:
		return "hearts"
	case Spades:
		return "spades"
	default:
		return "unknown"
	}
}

// e.g. Clubs -> "C"
func (s Suit) Code() string {
	switch s {
	case Clubs:
		return "C"
	case Diamonds:
		return "D"
	case Hearts:
		return "H"
	case Spades:
		return "S"
	default:
		return "?"
	}
}

func (s Suit) Symbol() string {
	switch s {
	case Clubs:
		return "♣"
	case Diamonds:
		return "♦"
	case Hearts:
		return "♥"
	case Spades:
		return "♠"
	default:
		return "?"
	}
}

// e.g. "K" -> King
func rankFromString(rank string) (Rank, error) {
	switch rank {
	case "A", "1":
		return Ace, nil
	case "2":
		return Two, nil
	case "3":
		return Three, nil
	case "4":
		return Four, nil
	case "5":
		return Five, nil
	case "6":
		return Six, nil
	case "7":
		return Seven, nil
	case "8":
		return Eight, nil
	case "9":
		return Nine, nil
	case "10", "T":
		return Ten, nil
	case "J":
		return Jack, nil
	case "Q":
		return Queen, nil
	case "K":
		return King, nil
	default:
		return 0, fmt.Errorf("invalid rank %q", rank)
	}
}

// e.g. "KC" -> King
func rankFromCode(code string) (Rank, error) {
	if len(code) < 2 {
		return 0, fmt.Errorf("invalid card code %q", code)
	}
	// Parse after removing Suit
	return rankFromString(code[:len(code)-1])
}

// e.g. "clubs" -> Clubs
func suitFromString(suit string) (Suit, error) {
	switch suit {
	case "clubs":
		return Clubs, nil
	case "diamonds":
		return Diamonds, nil
	case "hearts":
		return Hearts, nil
	case "spades":
		return Spades, nil
	default:
		return 0, fmt.Errorf("invalid suit %q", suit)
	}
}

// e.g. "KC" -> Clubs
func suitFromCode(code string) (Suit, error) {
	if len(code) < 2 {
		return 0, fmt.Errorf("invalid card code %q", code)
	}
	// Parse after removing Rank
	switch code[len(code)-1:] {
	case "C":
		return Clubs, nil
	case "D":
		return Diamonds, nil
	case "H":
		return Hearts, nil
	case "S":
		return Spades, nil
	default:
		return 0, fmt.Errorf("invalid card code %q", code)
	}
}
