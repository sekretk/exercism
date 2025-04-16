package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {

	cardValues := map[string]int{
		"ace":   11,
		"two":   2,
		"three": 3,
		"four":  4,
		"five":  5,
		"six":   6,
		"seven": 7,
		"eight": 8,
		"nine":  9,
		"ten":   10,
		"jack":  10,
		"queen": 10,
		"king":  10,
	}

	switch card {
	case "ace":
		return 11
	default:
		if _, ok := cardValues[card]; ok {
			return cardValues[card]
		}
		return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	var c1 int = ParseCard(card1)
	var c2 int = ParseCard(card2)
	var d int = ParseCard(dealerCard)
	switch {
	case c1 == 11 && c2 == 11:
		{
			return "P"
		}
	case c1+c2 == 21:
		{
			switch {
			case d < 10:
				return "W"
			default:
				return "S"
			}
		}
	case c1+c2 >= 17 && c1+c2 <= 20:
		{
			return "S"
		}
	case c1+c2 >= 12 && c1+c2 <= 16:
		switch {
		case ParseCard(dealerCard) >= 7:
			return "H"
		default:
			return "S"
		}
	case c1+c2 <= 11:
		return "H"
	default:
		{
			return "H"
		}
	}
}
