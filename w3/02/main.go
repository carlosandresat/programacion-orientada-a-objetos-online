package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- INVENTARIO DINÁMICO (SLICES) ---")

	// Declarando un slice dinámico para recolectar botín
	var backpack []string

	// Agregando ítems dinámicamente con append()
	backpack = append(backpack, "Health Potion")
	backpack = append(backpack, "Mana Potion")
	backpack = append(backpack, "Golden Key")

	fmt.Printf("Objetos en la mochila: %v | Total de objetos: %d | Capacidad actual: %d\n", backpack, len(backpack), cap(backpack))

	// Recortando (slicing) un slice existente [inicio:fin] (fin es exclusivo)
	potionsOnly := backpack[0:2]
	fmt.Printf("Espacios rápidos (solo pociones): %v\n", potionsOnly)
}

/*
Usen el slice backpack del ejemplo anterior.
Deben simular que el jugador consume la "Health Potion" (posición 0),
eliminándola del slice de manera que este solo contenga "Mana Potion" y "Golden Key".
Pista: Deben investigar o deducir cómo reasignar el slice uniendo dos sub-slices
mediante append(backpack[1:2], backpack[2:]...) o sobreescribiendo el índice.
*/
