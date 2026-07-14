package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- EQUIPPED SLOTS (ARRAYS) ---")

	// Declaring a fixed array for equipped gear: [Weapon, Armor, Accessory]
	var equippedGear [3]string

	// Arrays start with zero-values (empty strings "")
	fmt.Printf("Default gear state: %q\n", equippedGear)

	// Assigning items to specific slots
	equippedGear[0] = "Iron Sword"
	equippedGear[1] = "Leather Armor"
	equippedGear[2] = "Ring of Health"

	// Iterating over a fixed array using traditional loop
	for i := 0; i < len(equippedGear); i++ {
		fmt.Printf("Slot [%d]: %s\n", i, equippedGear[i])
	}
}

/* El Reto de los Espacios Fijos de Hechizos
Declaren un array de tamaño 4 llamado spellBook para almacenar nombres de hechizos (string).
Deben inicializarlo directamente en una sola línea con los hechizos "Fireball" y "Heal",
dejando los otros dos espacios vacíos. Luego, deben simular que el jugador
aprende un tercer hechizo ("Ice Bolt") en la posición indexada libre
e imprimir todo el array.
*/
