package main

import (
	"fmt"
)

// Estructuras de Decisión (if/else y switch)

func main() {
	currentHP := 15
	characterClass := "Mage"
	var startingWeapon string

	// Sentencia if con una declaración corta en línea (el alcance queda limitado al IF)
	if remainingHP := currentHP; remainingHP <= 20 {
		fmt.Println("Advertencia: ¡Vida crítica! Usa una poción de inmediato.")
	} else {
		fmt.Println("Estado de salud: Estable.")
	}

	// Sentencia switch para la configuración de clase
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

	fmt.Printf("Clase: %s | Arma Equipada: %s\n", characterClass, startingWeapon)
}

/*
El Reto del Atributo Elemental:
Añadan una variable string llamada elementalType (por ejemplo, con el valor "Fire").
Deben implementar un nuevo bloque switch que evalúe esta variable: si es "Fire", debe imprimir "Weakness: Water";
si es "Ice", debe imprimir "Weakness: Fire"; para cualquier otro elemento, debe imprimir "No specific weaknesses".
*/
