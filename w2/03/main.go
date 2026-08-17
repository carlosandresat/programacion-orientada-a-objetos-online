package main

import (
	"fmt"
)

// Una función que retorna otra función (Función de Orden Superior / Closure)
func createStatBuff(buffAmount int) func(int) int {
	// La función anónima retornada "encierra" (closure) la variable buffAmount
	return func(currentStat int) int {
		return currentStat + buffAmount
	}
}

func main() {
	fmt.Println("--- SISTEMA DE ENCANTAMIENTOS ---")

	// Creando una instancia de closure específica para un hechizo permanente "+15 Ataque"
	attackEnchantment := createStatBuff(15)

	warriorAttack := 20
	fmt.Printf("Ataque Original: %d\n", warriorAttack)

	// Aplicando el closure
	warriorAttack = attackEnchantment(warriorAttack)
	fmt.Printf("Ataque Encantado: %d\n", warriorAttack)
}

/*
El Reto del Veneno Acumulativo:
Crea un closure llamado createPoisonTicks(damagePerTick int) func() int.
Debe rastrear internamente un acumulador de daño.
Cada vez que la función retornada sea llamada, debe sumar el damagePerTick
al daño total acumulado y devolverlo.
Pruébenlo llamando al generador 3 veces seguidas en un fmt.Println.
*/
