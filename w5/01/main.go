package main

import (
	"01/entities"
	"fmt"
)

func main() {
	player := entities.NewHero("Aragorn", 100)

	// player.hp = 200 // ❌ ERROR DE COMPILACIÓN: hp no está exportado/es privado

	// Leyendo el campo privado a través del Getter idiomático
	fmt.Printf("Héroe: %s | Vida Protegida: %d\n", player.Name, player.HP())
}

/*
El Reto del Escudo Encantado:
Agreguen un campo privado shield int al struct Hero (en entities/hero.go), inicializado
en 0 desde NewHero. Creen un getter Shield() int y un método EnchantShield(amount int)
que sume amount al escudo. En el main, encanten el escudo del héroe con 25 puntos
e impriman su valor usando el getter.
*/
