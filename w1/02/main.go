package main

import (
	"fmt"
)

// Tipos de Datos, Conversión Estricta y Apuntadores

func main() {
	var currentHP int = 100
	var maxHP float64 = 100.0

	// La conversión de tipo explícita es OBLIGATORIA para calcular el porcentaje
	hpPercentage := (float64(currentHP) / maxHP) * 100
	fmt.Printf("Porcentaje de Vida Inicial: %.1f%%\n", hpPercentage)

	// Apuntadores: modificando la variable directamente a través de su dirección de memoria
	var hpPointer *int = &currentHP
	*hpPointer = *hpPointer - 35 // Simulando daño recibido por una trampa

	fmt.Printf("Tras el encuentro con la trampa, la vida actual se actualizó vía apuntador: %d\n", currentHP)

	potionHealAmount := 25
	*hpPointer = *hpPointer + potionHealAmount

	fmt.Printf("Tras beber la poción, la vida actual se actualizó vía apuntador: %d\n", currentHP)
}

/*
El Reto del Veneno Persistente:
Creen una variable poisonDamagePerTurn := 5. Usando el puntero existente (hpPointer),
resten ese daño de currentHP tres veces seguidas dentro de un bucle for (simulando 3 turnos
envenenado), imprimiendo el valor de currentHP después de cada turno.
*/
