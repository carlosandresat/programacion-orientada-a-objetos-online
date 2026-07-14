package main

import (
	"fmt"
)

// Tipos de Datos, Conversión Estricta y Apuntadores

func main() {
	var currentHP int = 100
	var maxHP float64 = 100.0

	// Explicit Type Conversion is MANDATORY to calculate percentage
	hpPercentage := (float64(currentHP) / maxHP) * 100
	fmt.Printf("Initial HP Percentage: %.1f%%\n", hpPercentage)

	// Pointers: Modifying the variable directly via its memory address
	var hpPointer *int = &currentHP
	*hpPointer = *hpPointer - 35 // Simulating taking trap damage

	fmt.Printf("After trap encounter, current HP updated via pointer: %d\n", currentHP)

	potionHealAmount := 25
	*hpPointer = *hpPointer + potionHealAmount

	fmt.Printf("After potion taken, current HP updated via pointer: %d\n", currentHP)
}

/*
El Reto de la Pócima de Restauración:
Su misión es crear una nueva variable llamada potionHealAmount := 25.
Luego, utilizando el puntero existente (hpPointer), deben sumarle ese valor a la salud actual del héroe
para simular que bebió una pócima. Al final, imprimirán el nuevo valor de currentHP.
*/
