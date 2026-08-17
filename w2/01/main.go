package main

import (
	"fmt"
)

// Retornos con nombre y múltiples: calcula el daño de ataque base y si fue un golpe crítico
func calculateAttack(baseDamage int, critChance float64) (finalDamage int, isCrit bool) {
	// Simulación fija con fines de ejemplo (se logra una probabilidad de crítico del 20%)
	isCrit = critChance >= 0.80

	if isCrit {
		max := baseDamage * 2
		return max, isCrit // También se permite un return explícito
	}

	finalDamage = baseDamage
	return
}

func main() {
	fmt.Println("--- REGISTRO DE COMBATE ---")

	// Recibiendo múltiples valores
	damage, crit := calculateAttack(15, 0.85)
	fmt.Printf("El jugador inflige %d de daño. Golpe crítico: %t\n", damage, crit)

	// Usando el identificador en blanco para descartar el valor booleano
	onlyDamage, _ := calculateAttack(10, 0.10)
	fmt.Printf("El golpe normal inflige %d de daño.\n", onlyDamage)
}

/*
El Reto del Golpe Doble:
Creen una función calculateComboAttack(baseDamage int, hits int) (totalDamage int, isComboComplete bool)
que multiplique baseDamage por hits para obtener el daño total, y que isComboComplete sea true
solo si hits es mayor o igual a 3. Prueben la función con un combo de 2 golpes y otro de 4 golpes,
imprimiendo ambos resultados.
*/
