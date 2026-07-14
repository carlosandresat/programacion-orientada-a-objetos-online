package main

import "fmt"

func main1() {
	// --- SECCIÓN 1: Tipos de Datos y Conversión Estricta ---
	var entero int = 42
	var decimal float64 = 3.14

	// Caso 1: Error de compilación si haces `entero + decimal`.
	// Go exige conversión explícita: Tipo(variable)
	conversion := float64(entero) + decimal
	fmt.Printf("Resultado conversión: %f\n", conversion)

	// Caso 2: Conversión entre enteros de diferente tamaño (también obligatoria)
	var chico int8 = 10
	var grande int64 = 2000
	sumaEnteros := int64(chico) + grande
	fmt.Println("Suma enteros:", sumaEnteros)

	// --- SECCIÓN 2: Apuntadores (Pointers) ---
	var numero int = 100

	// Caso 3: Operador `&` (Dirección de). Crea un apuntador que guarda la dirección de memoria de 'numero'
	var ptr *int = &numero

	fmt.Println("Valor de numero:", numero)
	fmt.Println("Dirección de memoria (&numero):", ptr)

	// Caso 4: Operador `*` (Desreferenciación). Accede o modifica el valor en esa dirección
	fmt.Println("Valor a través del apuntador (*ptr):", *ptr)

	*ptr = 500 // Modificamos el valor indirectamente
	fmt.Println("Nuevo valor de numero tras modificar *ptr:", numero)
}
