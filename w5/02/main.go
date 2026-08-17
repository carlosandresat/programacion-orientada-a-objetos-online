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

// Setter con lógica de validación para proteger el estado del objeto
func (c *Character) SetHP(newHP int) {
	if newHP > c.maxHP {
		c.hp = c.maxHP
		fmt.Printf("⚠️ ¡Sobrecuración evitada! Vida limitada al máximo (%d).\n", c.maxHP)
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

	// Intentando establecer un valor de Vida inválido
	player.SetHP(-10)
	fmt.Printf("Vida actual válida: %d\n", player.hp)
}

// Agreguen el campo privado shield (int, máx 50) y su método SetShield(amount int).
// Si el valor ingresado es menor a 0, debe ajustar el escudo a 0
// e imprimir una advertencia; si sobrepasa 50, debe limitarlo a 50.
// Pruébenlo asignando valores extremos.
