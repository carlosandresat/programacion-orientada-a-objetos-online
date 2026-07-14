package main

import (
	"fmt"
)

// Pass by value: operates on a memory copy
func takeDamageValue(hp int, damage int) {
	hp -= damage
	fmt.Printf("[Inside Function - Value] HP reduced to: %d\n", hp)
}

// Pass by reference: operates on the original memory address
func takeDamageReference(hp *int, damage int) {
	*hp -= damage // Modifying the value at the pointer address
	fmt.Printf("[Inside Function - Reference] HP reduced to: %d\n", *hp)
}

func main() {
	heroHP := 100

	fmt.Println("--- TRAP ENCOUNTER ---")
	// Testing Pass by Value
	takeDamageValue(heroHP, 30)
	fmt.Printf("HP in main after value function: %d (No change!)\n", heroHP)

	fmt.Println("--------------------------------------------------")

	// Testing Pass by Reference
	takeDamageReference(&heroHP, 30)
	fmt.Printf("HP in main after reference function: %d (Permanently changed!)\n", heroHP)
}

/*
El Reto de la Pócima de Maná:
Deben crear una función llamada drinkManaPotion(mana *int, potionType string).
Si el tipo de pócima es "Mega", debe sumar 50 puntos directamente al maná original
usando punteros; si es "Normal", suma 20.
Deben declarar currentMana := 10 en el main, pasar la referencia de la variable
a la función y verificar que el valor original cambie.
*/
