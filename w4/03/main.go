package main

import (
	"fmt"
)

type Item struct {
	Name  string
	Value int
}

type Character struct {
	Name  string
	Class string
	HP    int
	MaxHP int
	Bag   []Item
}

// Constructor (Factory Function) returning a pointer to Character
func NewCharacter(name string, class string) *Character {
	// Enforcing valid default values upon creation
	return &Character{
		Name:  name,
		Class: class,
		HP:    100,
		MaxHP: 100,
		Bag:   make([]Item, 0), // Pre-allocating slice to avoid nil-pointer errors
	}
}

func main() {
	fmt.Println("--- CONSTRUCTOR EXECUTION ---")

	// Using the factory function
	hero := NewCharacter("Gimli", "Dwarf Warrior")

	fmt.Printf("Created: %s (%s) | HP: %d/%d | Bag items: %d\n",
		hero.Name, hero.Class, hero.HP, hero.MaxHP, len(hero.Bag))
}

/*
	Creen una struct Enemy y su respectiva función constructora NewEnemy(name string, level int) *Enemy. Si el nivel es 1, la vida base debe ser 30 y el daño 5. Si el nivel es superior a 1, la vida debe calcularse como level * 30 y el daño como level * 5. Genera dos enemigos de diferentes niveles para probar la lógica.
*/
