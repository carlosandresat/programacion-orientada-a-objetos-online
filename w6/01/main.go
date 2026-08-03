package main

import (
	"fmt"
)

// Definiendo una Interfaz que representa cualquier cosa que pueda recibir daño
type Damageable interface {
	TakeDamage(amount int) error
	IsAlive() bool
}

// Definiendo una Interfaz que representa cualquier cosa que pueda infligir daño
type Attacker interface {
	Attack(target Damageable) (int, error)
}

func main() {
	fmt.Println("--- DECLARACIÓN DE INTERFAZ ---")
	fmt.Println("Las interfaces 'Damageable' y 'Attacker' se registraron con éxito.")
}

/*
El Reto de la Interfaz Hechicera:
Declaren una interfaz llamada Caster que defina dos firmas de métodos:
CastSpell(spellName string) (int, error) y Mana() int.
Comenten en grupo qué entidades del juego (magos, dragones, jefes)
podrían en el futuro satisfacer dicha interfaz.
*/
