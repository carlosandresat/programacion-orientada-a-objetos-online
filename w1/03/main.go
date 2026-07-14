package main

import (
	"fmt"
)

// Estructuras de Decisión (if/else y switch)

func main() {
	currentHP := 15
	characterClass := "Mage"
	var startingWeapon string

	// If statement with an inline short assignment (scope limited to the IF)
	if remainingHP := currentHP; remainingHP <= 20 {
		fmt.Println("Warning: Critical Health! Use a potion immediately.")
	} else {
		fmt.Println("Health status: Stable.")
	}

	// Switch statement for class setup
	switch characterClass {
	case "Warrior":
		startingWeapon = "Iron Sword"
	case "Mage":
		startingWeapon = "Wooden Staff"
	case "Rogue":
		startingWeapon = "Dual Daggers"
	default:
		startingWeapon = "Fists"
	}

	fmt.Printf("Class: %s | Equipped Weapon: %s\n", characterClass, startingWeapon)
}

/*
El Reto del Atributo Elemental:
Añadan una variable string llamada elementalType (por ejemplo, con el valor "Fire").
Deben implementar un nuevo bloque switch que evalúe esta variable: si es "Fire", debe imprimir "Weakness: Water";
si es "Ice", debe imprimir "Weakness: Fire"; para cualquier otro elemento, debe imprimir "No specific weaknesses".
*/
