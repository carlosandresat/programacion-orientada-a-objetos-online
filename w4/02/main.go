package main

import (
	"fmt"
)

type Character struct {
	Name string
	HP   int
}

// Value Receiver: READ-ONLY method (does not alter original character)
func (c Character) PrintStatus() {
	fmt.Printf("Character: %s | Current HP: %d\n", c.Name, c.HP)
}

// Pointer Receiver: MUTATING method (alters HP on the original struct in memory)
func (c *Character) TakeDamage(damage int) {
	c.HP -= damage
	if c.HP < 0 {
		c.HP = 0
	}
	fmt.Printf("%s took %d damage!\n", c.Name, damage)
}

func main() {
	hero := Character{Name: "Legolas", HP: 80}

	hero.PrintStatus()  // Reads state
	hero.TakeDamage(25) // Modifies state via pointer receiver
	hero.PrintStatus()  // Verifies updated state
}
