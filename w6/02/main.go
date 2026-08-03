package main

import (
	"fmt"
)

type Damageable interface {
	TakeDamage(amount int)
}

// Estructura Concreta 1: Un Personaje
type Hero struct {
	Name string
	HP   int
}

// Hero satisface implícitamente Damageable a través de un receptor de puntero
func (h *Hero) TakeDamage(amount int) {
	h.HP -= amount
	fmt.Printf("¡El héroe %s recibió %d de daño! HP restante: %d\n", h.Name, amount, h.HP)
}

// Estructura Concreta 2: Un Barril de Madera Destruible (¡No es un personaje!)
type WoodenBarrel struct {
	Durability int
}

// WoodenBarrel TAMBIÉN satisface implícitamente Damageable
func (b *WoodenBarrel) TakeDamage(amount int) {
	b.Durability -= amount
	fmt.Printf("¡El barril absorbió %d de daño de impacto! Durabilidad: %d\n", amount, b.Durability)
}

func main() {
	// Punteros a tipos concretos asignados al tipo interfaz
	var target1 Damageable = &Hero{Name: "Lancelot", HP: 100}
	var target2 Damageable = &WoodenBarrel{Durability: 40}

	target1.TakeDamage(15)
	target2.TakeDamage(15)
}

/*
El Reto del Cofre Trampa (Mimic):
Crea una struct llamada TreasureChest con el campo durability int.
Haz que implemente el método TakeDamage(amount int) reduciendo su durabilidad.
En el main, declara una variable de tipo Damageable y asígnale una instancia de TreasureChest
para comprobar que satisface el contrato sin declarar relaciones explícitas.
*/
