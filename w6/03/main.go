package main

import (
	"fmt"
)

type Damageable interface {
	TakeDamage(amount int)
}

type Hero struct{ Name string }

func (h *Hero) TakeDamage(amount int) { fmt.Printf("¡El héroe %s fue golpeado!\n", h.Name) }

type Trap struct{ TrapType string }

func (t *Trap) TakeDamage(amount int) { fmt.Printf("¡La trampa de %s fue activada y destruida!\n", t.TrapType) }

// Función Polimórfica: Acepta CUALQUIER entidad Damageable
func ApplyAreaDamage(targets []Damageable, damage int) {
	fmt.Println("\n💥 ¡LANZAMIENTO DE HECHIZO DE ÁREA DE EFECTO! 💥")
	for _, target := range targets {
		target.TakeDamage(damage) // Llamada polimórfica

		// Type Switch para inspeccionar el comportamiento concreto dinámicamente
		switch v := target.(type) {
		case *Hero:
			fmt.Printf("-> Efecto Adicional: El héroe %s reproduce la animación de sonido de golpe.\n", v.Name)
		case *Trap:
			fmt.Printf("-> Efecto Adicional: ¡Trampa de %s desactivada!\n", v.TrapType)
		}
	}
}

func main() {
	// Slice heterogéneo de objetos Damageable
	entities := []Damageable{
		&Hero{Name: "Arthur"},
		&Trap{TrapType: "Spike"},
		&Hero{Name: "Ginebra"},
	}

	ApplyAreaDamage(entities, 50)
}

/*
El Reto de la Inspección de Tipo (Type Assertion):
Crea una función que reciba la interfaz any (interfaz vacía).
Utiliza una Type Assertion (val, ok := obj.(int))
para verificar si el argumento recibido es un número entero.
Si lo es, imprime su doble;
si no lo es, imprime "El objeto no es un número".
*/
