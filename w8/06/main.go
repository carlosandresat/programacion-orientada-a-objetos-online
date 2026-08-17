package main

import (
	"errors"
	"fmt"
)

// Código bajo prueba (el test vive en main_test.go)

// elementTable define qué tan efectivo es un elemento contra otro.
var elementTable = map[string]map[string]float64{
	"Fire":  {"Ice": 2.0, "Water": 0.5, "Fire": 1.0},
	"Water": {"Fire": 2.0, "Earth": 0.5, "Water": 1.0},
	"Ice":   {"Earth": 2.0, "Fire": 0.5, "Ice": 1.0},
	"Earth": {"Water": 2.0, "Ice": 0.5, "Earth": 1.0},
}

// GetElementalModifier devuelve el multiplicador de daño de un elemento contra otro.
// Si la combinación no está en la tabla, el daño es normal (1.0).
//
// Esta función es fácil de probar porque es PURA: mismas entradas, misma salida, sin tocar
// archivos, ni la red, ni la consola. Cuando algo es difícil de testear, casi siempre es
// porque hace demasiadas cosas a la vez.
func GetElementalModifier(attacker, defender string) float64 {
	row, found := elementTable[attacker]
	if !found {
		return 1.0
	}
	modifier, found := row[defender]
	if !found {
		return 1.0
	}
	return modifier
}

// ErrDefeated se devuelve al intentar dañar a alguien que ya cayó.
var ErrDefeated = errors.New("el objetivo ya fue derrotado")

// CalculateDamage aplica ataque, defensa y elemento. El daño mínimo es 1: un golpe siempre
// hace algo, o un enemigo muy defensivo sería invencible.
func CalculateDamage(attack, defense int, attackerElement, defenderElement string, targetHP int) (int, error) {
	if targetHP <= 0 {
		return 0, ErrDefeated
	}

	base := attack - defense
	if base < 1 {
		base = 1
	}

	damage := int(float64(base) * GetElementalModifier(attackerElement, defenderElement))
	if damage < 1 {
		damage = 1
	}
	return damage, nil
}

func main() {
	fmt.Println("--- CÁLCULO DE DAÑO ---")

	damage, err := CalculateDamage(50, 20, "Fire", "Ice", 100)
	if err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Printf("🔥 Fuego contra Hielo: %d de daño (30 base x2 por debilidad)\n", damage)

	if _, err := CalculateDamage(50, 20, "Fire", "Ice", 0); err != nil {
		fmt.Println("💀 Atacar a un caído:", err)
	}

	fmt.Println("\n👉 Ejecuten los tests con:  go test ./06")
	fmt.Println("   Con detalle:             go test -v ./06")
}

/*
El Reto del Golpe Crítico:
Agreguen a CalculateDamage un quinto parámetro isCritical bool que duplique el daño final
cuando sea true. Después, en main_test.go, escriban un caso de prueba nuevo que verifique
que un golpe crítico de Fuego contra Hielo hace exactamente el cuádruple del daño base
(x2 por elemento, x2 por crítico). Comprueben que el test falla ANTES de implementar el
cambio y pasa después: esa es la idea de escribir la prueba primero.
*/
