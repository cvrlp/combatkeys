package player

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
)

var ErrInvalidNickname = errors.New("nickname must be 3-20 letters, digits, _ or -")

var nicknamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

var adjectives = []string{
	"Swift", "Fierce", "Silent", "Iron", "Steel", "Shadow", "Crimson", "Valiant",
	"Fearless", "Ruthless", "Rogue", "Grim", "Blazing", "Thunder", "Frost", "Mighty",
}

var warriors = []string{
	"Knight", "Ronin", "Duelist", "Gladiator", "Warlord", "Ranger", "Raider", "Sentinel",
	"Striker", "Paladin", "Champion", "Lancer", "Brawler", "Samurai", "Viking", "Spartan",
}

func RandomNickname() string {
	adjective := adjectives[rand.IntN(len(adjectives))]
	warrior := warriors[rand.IntN(len(warriors))]
	return fmt.Sprintf("%s%s%02d", adjective, warrior, rand.IntN(100))
}

func ValidateNickname(name string) error {
	if !nicknamePattern.MatchString(name) {
		return ErrInvalidNickname
	}
	if Blocked(name) {
		return ErrNameNotAllowed
	}
	return nil
}
