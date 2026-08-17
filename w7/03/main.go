package main

import (
	"fmt"
	"time"
)

// Select y Temporizadores

// waitForPlayerChoice simula la espera de una decisión del jugador, enviándola por un canal
func waitForPlayerChoice(choiceChannel chan string) {
	time.Sleep(2 * time.Second) // Simula que el jugador tarda en decidir
	choiceChannel <- "Atacar"
}

func main() {
	fmt.Println("--- DEMO DE SELECT Y TIEMPO LÍMITE ---")

	choiceChannel := make(chan string)
	go waitForPlayerChoice(choiceChannel)

	// select espera a que el PRIMER canal esté listo entre varias opciones
	select {
	case choice := <-choiceChannel:
		fmt.Println("✅ El jugador eligió:", choice)
	case <-time.After(1 * time.Second): // Límite de tiempo de 1 segundo
		fmt.Println("⏰ ¡Se acabó el tiempo! El enemigo ataca primero por indecisión.")
	}

	// --- Registro de eventos de combate por canal (productor/consumidor) ---
	fmt.Println("\n--- REGISTRO DE EVENTOS DE COMBATE ---")
	events := make(chan string)
	done := make(chan bool)

	// Goroutine "productora": genera eventos de combate
	go func() {
		events <- "El héroe ataca al Goblin (-15 HP)"
		events <- "El Goblin contraataca (-8 HP)"
		close(events) // Cierra el canal cuando ya no hay más eventos que enviar
	}()

	// Goroutine "consumidora": procesa los eventos a medida que llegan
	go func() {
		for event := range events { // range en un canal recibe hasta que se cierre
			fmt.Println("📜", event)
		}
		done <- true
	}()

	<-done // Esperamos a que el consumidor termine de procesar todo
	fmt.Println("Combate registrado por completo.")
}

/*
El Reto del Vigía Nocturno:
Usen select con dos canales: uno llamado alarmChannel (que recibirá "¡Intrusos!"
después de 1.5 segundos simulados con time.Sleep en una goroutine) y un temporizador
de time.After de 3 segundos que imprima "Todo tranquilo esta noche.".
Impriman el mensaje del canal que gane la carrera.
*/
