package pokeapi

import (
	"math/rand"
)

func DoesCatch(experience int) bool {
	random := rand.Intn(experience)

	if random < (experience / 2) {
		return false
	}

	return true
}
