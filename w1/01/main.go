// Introducción a Go y Sintaxis Esencial

package main

import (
	"fmt"
)

func main() {
	// Configuración del personaje usando declaración explícita y corta
	var characterName string = "Aragorn"
	characterLevel := 1
	var currentHP int // Demostrando el Valor Cero (por defecto es 0)

	// Estableciendo la vida inicial tras aparecer en el juego
	currentHP = 100
	isAlive := true

	fmt.Printf("Héroe: %s | Nivel: %d | Vida: %d | Vivo: %t\n", characterName, characterLevel, currentHP, isAlive)
}

/*
El Reto de las Estadísticas de Clase:
Agreguen tres nuevas variables para el personaje:
manaPoints (entero), gold (flotante de 64 bits usando float64) y characterClass (cadena de texto).
Deben inicializarlas usando la declaración corta := e imprimirlas en la consola usando fmt.Printf.
*/
