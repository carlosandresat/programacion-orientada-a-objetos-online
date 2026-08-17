package main

import (
	"fmt"
)

// Estructuras Iterativas (El Bucle Único for)

func main() {
	stamina := 50
	monstersDefeated := 0

	// Usando for como bucle condicional (comportamiento clásico de "while")
	for stamina > 0 {
		stamina -= 15
		monstersDefeated++
		fmt.Printf("¡Monstruo derrotado! Resistencia actual: %d\n", stamina)

		if stamina < 15 {
			fmt.Println("No hay suficiente resistencia para otra batalla. ¡Retirándose al pueblo!")
			break // Saliendo del bucle de forma segura
		}
	}

	fmt.Printf("Entrenamiento completo. Total de monstruos derrotados: %d\n", monstersDefeated)
}

/*
El Reto del Combate por Turnos:
Simular una ráfaga de ataques usando un for indexado clásico (for i := 1; i <= 5; i++)
que represente 5 rondas de combate. En cada turno, si el número de ronda (i) es igual a 3,
deben usar la instrucción continue e imprimir "Turno 3: ¡El enemigo esquivó el ataque!".
Para las demás rondas, deben restar 10 puntos de salud a un enemigo imaginario.
*/
