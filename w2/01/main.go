package main

import (
	"fmt"
)

// Named and multiple returns: calculates base attack damage and if it was a critical hit
func calculateAttack(baseDamage int, critChance float64) (finalDamage int, isCrit bool) {
	// Hardcoded simulation for example purposes (20% crit chance achieved)
	isCrit = critChance >= 0.80

	if isCrit {
		max := baseDamage * 2
		return max, isCrit // Explicit return is also allowed
	}

	finalDamage = baseDamage
	return
}

func main() {
	fmt.Println("--- COMBAT LOG ---")

	// Receiving multiple values
	damage, crit := calculateAttack(15, 0.85)
	fmt.Printf("Player deals %d damage. Critical hit: %t\n", damage, crit)

	// Using the blank identifier to discard the boolean value
	onlyDamage, _ := calculateAttack(10, 0.10)
	fmt.Printf("Normal strike deals %d damage.\n", onlyDamage)
}
