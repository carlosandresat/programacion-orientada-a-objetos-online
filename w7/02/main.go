package main

import "fmt"

// Canales (Channels)

// exploreDungeon simula una exploración que toma tiempo y envía el resultado por un canal
func exploreDungeon(zoneName string, resultChannel chan string) {
	// Simulación de trabajo pesado (ej. generar un encuentro aleatorio)
	foundItem := "Espada Rúnica"
	resultChannel <- fmt.Sprintf("En %s encontraste: %s", zoneName, foundItem) // Envía el resultado por el canal
}

func main() {
	fmt.Println("--- DEMO DE CANALES ---")

	// Creación de un canal sin buffer de tipo string
	resultChannel := make(chan string)

	// Lanzamos la goroutine que explorará de forma concurrente
	go exploreDungeon("Cripta Olvidada", resultChannel)

	fmt.Println("🧭 Esperando el resultado de la exploración...")

	// Recibir de un canal BLOQUEA la ejecución hasta que llegue un valor
	message := <-resultChannel
	fmt.Println(message)

	// --- Canal con buffer ---
	fmt.Println("\n--- CANAL CON BUFFER ---")
	lootChannel := make(chan string, 3) // Puede almacenar hasta 3 valores sin bloquear al emisor

	lootChannel <- "Poción de Vida"
	lootChannel <- "Elixir de Maná"
	lootChannel <- "Moneda de Oro"

	fmt.Println("Objetos en el canal con buffer:", len(lootChannel))

	// Recorremos y vaciamos el canal
	for i := 0; i < 3; i++ {
		fmt.Println("Botín recibido:", <-lootChannel)
	}
}

/*
El Reto del Mensajero Real:
Creen un canal de enteros llamado damageChannel. Lancen 3 goroutines que representen
3 golpes de un enemigo, cada una enviando una cantidad de daño distinta
(por ejemplo 10, 15 y 20) al canal. En el main, reciban los 3 valores del canal,
súmenlos en una variable totalDamage e impriman el daño total recibido.
*/
