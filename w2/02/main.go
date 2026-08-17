package main

import (
	"fmt"
)

// Paso por valor: opera sobre una copia en memoria
func takeDamageValue(hp int, damage int) {
	hp -= damage
	fmt.Printf("[Dentro de la función - Valor] Vida reducida a: %d\n", hp)
}

// Paso por referencia: opera sobre la dirección de memoria original
func takeDamageReference(hp *int, damage int) {
	*hp -= damage // Modificando el valor en la dirección del apuntador
	fmt.Printf("[Dentro de la función - Referencia] Vida reducida a: %d\n", *hp)
}

func main() {
	heroHP := 100

	fmt.Println("--- ENCUENTRO CON UNA TRAMPA ---")
	// Probando el paso por valor
	takeDamageValue(heroHP, 30)
	fmt.Printf("Vida en main tras la función por valor: %d (¡Sin cambios!)\n", heroHP)

	fmt.Println("--------------------------------------------------")

	// Probando el paso por referencia
	takeDamageReference(&heroHP, 30)
	fmt.Printf("Vida en main tras la función por referencia: %d (¡Cambio permanente!)\n", heroHP)
}

/*
El Reto de la Pócima de Maná:
Deben crear una función llamada drinkManaPotion(mana *int, potionType string).
Si el tipo de pócima es "Mega", debe sumar 50 puntos directamente al maná original
usando punteros; si es "Normal", suma 20.
Deben declarar currentMana := 10 en el main, pasar la referencia de la variable
a la función y verificar que el valor original cambie.
*/
