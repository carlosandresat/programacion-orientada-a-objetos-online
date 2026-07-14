package main

import "fmt"

func main1() {
	// Caso 1: El 'for' tradicional (Inicialización; Condición; Post-operación)
	fmt.Print("For tradicional: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Caso 2: El 'for' como un 'while' (Solo condicional)
	fmt.Print("For estilo 'while': ")
	contador := 0
	for contador < 3 {
		fmt.Printf("%d ", contador)
		contador++
	}
	fmt.Println()

	// Caso 3: El 'for' como bucle infinito (Equivalente a `while(true)`)
	fmt.Print("For infinito controlado: ")
	x := 0
	for {
		if x == 3 {
			break // Rompe el bucle por completo
		}
		fmt.Printf("%d ", x)
		x++
	}
	fmt.Println()

	// Caso 4: El 'for range' (Para iterar colecciones como arreglos, slices, mapas o strings)
	frutas := []string{"manzana", "banana", "pera"}
	fmt.Println("For range en una lista:")
	for indice, valor := range frutas {
		fmt.Printf("  Índice: %d, Valor: %s\n", indice, valor)
	}

	// Caso Bonus: Uso del guion bajo (_) para ignorar el índice si no lo necesitas
	fmt.Print("For range ignorando índice: ")
	for _, valor := range frutas {
		fmt.Printf("[%s] ", valor)
	}
	fmt.Println()
}
