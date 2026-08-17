package main

import (
	"fmt"
)

// Definiendo una Struct para los ítems del juego
type Item struct {
	Name     string
	Category string
	Value    int
}

// Definiendo una Struct para el Jugador
type Character struct {
	Name   string
	Class  string
	HP     int
	MaxHP  int
	Weapon Item   // Composición de structs: Item embebido en Character
	Bag    []Item // Slice de Structs
}

func main() {
	fmt.Println("--- INICIALIZACIÓN DE STRUCTS ---")

	sword := Item{Name: "Iron Sword", Category: "Weapon", Value: 15}

	// Instanciando Character usando inicialización por nombre de campo
	player := Character{
		Name:   "Aragorn",
		Class:  "Warrior",
		HP:     100,
		MaxHP:  100,
		Weapon: sword,
		Bag:    []Item{{Name: "Health Potion", Category: "Consumable", Value: 25}, {Name: "Mega Potion", Category: "Consumable", Value: 100}},
	}

	fmt.Printf("Héroe: %s (%s) | Arma Equipada: %s (Daño: %d)\n",
		player.Name, player.Class, player.Weapon.Name, player.Weapon.Value)
}

// Agreguen un nuevo campo a la struct Character llamado Armor de tipo Item.
// Luego deben instanciar un nuevo jugador que lleve equipada una "Leather Armor" con un valor de protección de 8
// e imprimir el nombre de la armadura desde la instancia del personaje.
