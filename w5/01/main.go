package main

import (
	"01/entities"
	"fmt"
)

func main() {
	player := entities.NewHero("Aragorn", 100)

	// player.hp = 200 // ❌ COMPILE ERROR: hp is unexported/private

	// Reading private field via Idiomatic Getter
	fmt.Printf("Hero: %s | Protected HP: %d\n", player.Name, player.HP())
}
