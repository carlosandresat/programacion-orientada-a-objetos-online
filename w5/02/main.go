package main

import (
	"fmt"
)

type Character struct {
	name  string
	hp    int
	maxHP int
}

func NewCharacter(name string, maxHP int) *Character {
	return &Character{name: name, hp: maxHP, maxHP: maxHP}
}

// Setter with validation logic to protect object state
func (c *Character) SetHP(newHP int) {
	if newHP > c.maxHP {
		c.hp = c.maxHP
		fmt.Printf("⚠️ Overheal prevented! HP capped at max (%d).\n", c.maxHP)
		return
	}
	if newHP < 0 {
		c.hp = 0
		return
	}
	c.hp = newHP
}

func main() {
	player := NewCharacter("Legolas", 100)

	// Trying to set an invalid HP value
	player.SetHP(-10)
	fmt.Printf("Current valid HP: %d\n", player.hp)
}

// Agreguen el campo privado shield (int, máx 50) y su método SetShield(amount int).
// Si el valor ingresado es menor a 0, debe ajustar el escudo a 0
// e imprimir una advertencia; si sobrepasa 50, debe limitarlo a 50.
// Pruébenlo asignando valores extremos.
