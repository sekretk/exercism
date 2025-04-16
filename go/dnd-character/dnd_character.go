package dndcharacter

import "math/rand"

type Character struct {
	Strength     int
	Dexterity    int
	Constitution int
	Intelligence int
	Wisdom       int
	Charisma     int
	Hitpoints    int
}

// Modifier calculates the ability modifier for a given ability score
func Modifier(score int) int {
	v := score - 10
	if v >= 0 {
		return v / 2
	}
	return (v - 1) / 2

}

// Ability uses randomness to generate the score for an ability
func Ability() int {
	return rand.Intn(1000)%6 + rand.Intn(1000)%6 + rand.Intn(1000)%6 + 3
}

// GenerateCharacter creates a new Character with random scores for abilities
func GenerateCharacter() Character {
	cons := Ability()
	return Character{
		Strength:     Ability(),
		Dexterity:    Ability(),
		Constitution: cons,
		Intelligence: Ability(),
		Wisdom:       Ability(),
		Charisma:     Ability(),
		Hitpoints:    Modifier(cons) + 10,
	}
}
