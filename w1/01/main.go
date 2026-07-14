// Introducción a Go y Sintaxis Esencial

package main

import (
	"fmt"
)

func main() {
	// Character configuration using explicit and short declarations
	var characterName string = "Aragorn"
	characterLevel := 1
	var currentHP int // Demonstrating Zero-Value (Defaults to 0)

	// Setting starting HP after spawn
	currentHP = 100
	isAlive := true

	fmt.Printf("Hero: %s | Level: %d | HP: %d | Alive: %t\n", characterName, characterLevel, currentHP, isAlive)
}

/*
El Reto de las Estadísticas de Clase:
Agreguen tres nuevas variables para el personaje:
manaPoints (entero), gold (flotante de 64 bits usando float64) y characterClass (cadena de texto).
Deben inicializarlas usando la declaración corta := e imprimirlas en la consola usando fmt.Printf.
*/
