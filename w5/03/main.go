package main

import (
	"errors"
	"fmt"
)

type Character struct {
	hp      int
	potions int
}

// Método que retorna un error si la acción es inválida
func (c *Character) UsePotion() (int, error) {
	if c.potions <= 0 {
		// Retornando 0 de curación y un error personalizado
		return 0, errors.New("sin pociones disponibles: no se puede curar")
	}

	c.potions--
	c.hp += 30
	return 30, nil // nil significa "no ocurrió ningún error"
}

func main() {
	player := Character{hp: 50, potions: 0}

	// Patrón clásico de manejo de errores en Go
	healed, err := player.UsePotion()
	if err != nil {
		fmt.Printf("❌ No se pudo usar el objeto: %s\n", err)
	} else {
		fmt.Printf("💖 ¡Curación exitosa de %d de Vida!\n", healed)
	}
}

// Escribir un método para Character llamado CastSpell(manaCost int) (int, error).
// Si el personaje no tiene suficiente maná (c.mana < manaCost), debe retornar 0
// y errors.New("insufficient mana to cast spell").
// Si tiene suficiente, descuenta el maná y devuelve el daño (manaCost * 2, nil).
// Comprueben el comportamiento con y sin maná.
