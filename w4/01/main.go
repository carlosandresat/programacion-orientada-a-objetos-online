package main

import (
	"fmt"
)

// Defining a Struct for game items
type Item struct {
	Name     string
	Category string
	Value    int
}

// Defining a Struct for the Player
type Character struct {
	Name   string
	Class  string
	HP     int
	MaxHP  int
	Weapon Item   // Struct composition: Item embedded in Character
	Bag    []Item // Slice of Structs
}

func main() {
	fmt.Println("--- STRUCT INITIALIZATION ---")

	sword := Item{Name: "Iron Sword", Category: "Weapon", Value: 15}

	// Instantiating Character using field-name initialization
	player := Character{
		Name:   "Aragorn",
		Class:  "Warrior",
		HP:     100,
		MaxHP:  100,
		Weapon: sword,
		Bag:    []Item{{Name: "Health Potion", Category: "Consumable", Value: 25}, {Name: "Mega Potion", Category: "Consumable", Value: 100}},
	}

	fmt.Printf("Hero: %s (%s) | Equipped Weapon: %s (Damage: %d)\n",
		player.Name, player.Class, player.Weapon.Name, player.Weapon.Value)
}

// Agreguen un nuevo campo a la struct Character llamado Armor de tipo Item.
// Luego deben instanciar un nuevo jugador que lleve equipada una "Leather Armor" con un valor de protección de 8
// e imprimir el nombre de la armadura desde la instancia del personaje.
