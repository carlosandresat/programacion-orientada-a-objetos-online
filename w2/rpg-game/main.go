package main

import (
	"fmt"
	// Importing local package (assuming module name is "rpg_game")
	"rpg_game/combat"
)

func main() {
	fmt.Println("--- GAME START ---")

	// Accessing exported elements from the package
	combat.PerformAction()

	enemy := combat.Enemy{Name: "Orc Orcson", HP: 120}
	fmt.Printf("Spawned: %s with %d HP\n", enemy.Name, enemy.HP)
}
