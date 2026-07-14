package main

import (
	"fmt"
)

// Estructuras Iterativas (El Bucle Único for)

func main() {
	stamina := 50
	monstersDefeated := 0

	// Using for as a conditional loop (classic "while" behavior)
	for stamina > 0 {
		stamina -= 15
		monstersDefeated++
		fmt.Printf("Monster defeated! Current Stamina: %d\n", stamina)

		if stamina < 15 {
			fmt.Println("Not enough stamina for another battle. Retreating to town!")
			break // Exiting the loop safely
		}
	}

	fmt.Printf("Training complete. Total monsters defeated: %d\n", monstersDefeated)
}

/*
El Reto del Combate por Turnos:
Simular una ráfaga de ataques usando un for indexado clásico (for i := 1; i <= 5; i++)
que represente 5 rondas de combate. En cada turno, si el número de ronda (i) es igual a 3,
deben usar la instrucción continue e imprimir "Turn 3: Enemy dodged the attack!".
Para las demás rondas, deben restar 10 puntos de salud a un enemigo imaginario.
*/
