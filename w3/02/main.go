package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- DYNAMIC INVENTORY (SLICES) ---")

	// Declaring a dynamic slice for loot collection
	var backpack []string

	// Adding items dynamically using append()
	backpack = append(backpack, "Health Potion")
	backpack = append(backpack, "Mana Potion")
	backpack = append(backpack, "Golden Key")

	fmt.Printf("Backpack items: %v | Total items: %d | Current Capacity: %d\n", backpack, len(backpack), cap(backpack))

	// Slicing an existing slice [start:end] (end is exclusive)
	potionsOnly := backpack[0:2]
	fmt.Printf("Quick slots (Potions only): %v\n", potionsOnly)
}

/*
Usen el slice backpack del ejemplo anterior.
Deben simular que el jugador consume la "Health Potion" (posición 0),
eliminándola del slice de manera que este solo contenga "Mana Potion" y "Golden Key".
Pista: Deben investigar o deducir cómo reasignar el slice uniendo dos sub-slices
mediante append(backpack[1:2], backpack[2:]...) o sobreescribiendo el índice.
*/
