package main

import "fmt"

// Constante a nivel de paquete (disponible en todo el archivo)
const Pi = 3.14159

func main1() {
	// Caso 1: Declaración estándar con tipo explícito (inicializa en "valor vacío", cero para int)
	var edad int
	fmt.Println("Variable Zero:", edad)

	edad = 26

	// Caso 2: Declaración con inferencia de tipo (Go deduce que es un string)
	var nombre = "Alejandro"

	// Caso 3: Operador de declaración corta (:=) - Solo funciona DENTRO de funciones
	// Es la forma más común en Go para crear variables locales
	ciudad := "Quito"

	// Caso 4: Declaración múltiple de variables en una sola línea
	var x, y int = 1, 2
	a, b := true, "Hola"

	// Impresión básica y con formato (%v es el valor por defecto, %T muestra el tipo)
	fmt.Println("Variables:", nombre, edad, ciudad)
	fmt.Printf("Múltiples: %d, %d, %t, %s\n", x, y, a, b)
	fmt.Printf("Constante Pi: %.2f (Tipo: %T)\n", Pi, Pi)
}
