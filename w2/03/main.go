package main

import (
	"fmt"
)

// A function that returns another function (Higher-Order Function / Closure)
func createStatBuff(buffAmount int) func(int) int {
	// The returned anonymous function "closes over" the buffAmount variable
	return func(currentStat int) int {
		return currentStat + buffAmount
	}
}

func main() {
	fmt.Println("--- ENCHANTMENT SYSTEM ---")

	// Creating a specific closure instance for a permanent "+15 Attack" spell
	attackEnchantment := createStatBuff(15)

	warriorAttack := 20
	fmt.Printf("Original Attack: %d\n", warriorAttack)

	// Applying the closure
	warriorAttack = attackEnchantment(warriorAttack)
	fmt.Printf("Enchanted Attack: %d\n", warriorAttack)
}

/*
Crea un closure llamado createPoisonTicks(damagePerTick int) func() int.
Debe rastrear internamente un acumulador de daño.
Cada vez que la función retornada sea llamada, debe sumar el damagePerTick
al daño total acumulado y devolverlo.
Pruébenlo llamando al generador 3 veces seguidas en un fmt.Println.
*/
