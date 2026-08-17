package main

import (
	"fmt"
)

type Character struct {
	Name string
	HP   int
}

// Receptor por valor: método DE SOLO LECTURA (no altera al personaje original)
func (c Character) PrintStatus() {
	fmt.Printf("Personaje: %s | Vida Actual: %d\n", c.Name, c.HP)
}

// Receptor por puntero: método QUE MUTA (altera la Vida en la struct original en memoria)
func (c *Character) TakeDamage(damage int) {
	c.HP -= damage
	if c.HP < 0 {
		c.HP = 0
	}
	fmt.Printf("¡%s recibió %d de daño!\n", c.Name, damage)
}

func main() {
	hero := Character{Name: "Legolas", HP: 80}

	hero.PrintStatus()  // Lee el estado
	hero.TakeDamage(25) // Modifica el estado a través del receptor por puntero
	hero.PrintStatus()  // Verifica el estado actualizado
}

/*
El Reto de la Poción Curativa:
Agreguen un método por puntero llamado Heal(amount int) a Character que sume amount a HP,
sin permitir que HP supere MaxHP (agreguen también ese campo a la struct, con valor 80).
Prueben curando al héroe con 50 puntos después de haber recibido daño, e impriman su estado.
*/
