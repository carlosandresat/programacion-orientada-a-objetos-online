package main

import (
	"errors"
	"fmt"
)

type Character struct {
	hp      int
	potions int
}

// Method returning an error if action is invalid
func (c *Character) UsePotion() (int, error) {
	if c.potions <= 0 {
		// Returning 0 healed amount and a custom error
		return 0, errors.New("out of potions: cannot heal")
	}

	c.potions--
	c.hp += 30
	return 30, nil // nil means "no error occurred"
}

func main() {
	player := Character{hp: 50, potions: 0}

	// Classic Go error checking pattern
	healed, err := player.UsePotion()
	if err != nil {
		fmt.Printf("❌ Failed to use item: %s\n", err)
	} else {
		fmt.Printf("💖 Successfully healed %d HP!\n", healed)
	}
}

// Escribir un método para Character llamado CastSpell(manaCost int) (int, error).
// Si el personaje no tiene suficiente maná (c.mana < manaCost), debe retornar 0
// y errors.New("insufficient mana to cast spell").
// Si tiene suficiente, descuenta el maná y devuelve el daño (manaCost * 2, nil).
// Comprueben el comportamiento con y sin maná.
