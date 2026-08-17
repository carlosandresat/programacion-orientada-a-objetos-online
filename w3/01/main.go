package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- ESPACIOS DE EQUIPO (ARRAYS) ---")

	// Declarando un array de tamaño fijo para el equipo: [Arma, Armadura, Accesorio]
	var equippedGear [3]string

	// Los arrays inician con valores cero (strings vacíos "")
	fmt.Printf("Estado por defecto del equipo: %q\n", equippedGear)

	// Asignando ítems a espacios específicos
	equippedGear[0] = "Iron Sword"
	equippedGear[1] = "Leather Armor"
	equippedGear[2] = "Ring of Health"

	// Recorriendo un array de tamaño fijo con un bucle tradicional
	for i := 0; i < len(equippedGear); i++ {
		fmt.Printf("Espacio [%d]: %s\n", i, equippedGear[i])
	}
}

/* El Reto de los Espacios Fijos de Hechizos
Declaren un array de tamaño 4 llamado spellBook para almacenar nombres de hechizos (string).
Deben inicializarlo directamente en una sola línea con los hechizos "Fireball" y "Heal",
dejando los otros dos espacios vacíos. Luego, deben simular que el jugador
aprende un tercer hechizo ("Ice Bolt") en la posición indexada libre
e imprimir todo el array.
*/
