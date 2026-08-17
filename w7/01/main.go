package main

import (
	"fmt"
	"sync"
	"time"
)

// Introducción a la Concurrencia y Goroutines

// Tarea en segundo plano: simula un hechizo que tarda tiempo en completarse
func castSpellOverTime(spellName string, wg *sync.WaitGroup) {
	defer wg.Done() // Avisa que terminó cuando la función finaliza

	for i := 1; i <= 3; i++ {
		time.Sleep(500 * time.Millisecond) // Simulando trabajo que toma tiempo
		fmt.Printf("✨ [Hechizo en segundo plano] %s activo... tick %d\n", spellName, i)
	}
	fmt.Printf("🔥 [Hechizo en segundo plano] ¡%s completado!\n", spellName)
}

func main() {
	fmt.Println("--- DEMO DE GOROUTINES ---")

	var wg sync.WaitGroup

	// Registrando 2 goroutines en el WaitGroup
	wg.Add(2)

	// Lanzando goroutines concurrentes con la palabra clave 'go'
	go castSpellOverTime("Aura de Regeneración", &wg)
	go castSpellOverTime("Nube Venenosa", &wg)

	fmt.Println("⚔️ El héroe principal sigue peleando en el hilo principal...")

	// Esperando a que todas las goroutines en segundo plano terminen
	wg.Wait()
	fmt.Println("Todos los hechizos en segundo plano terminaron. La ejecución principal continúa.")
}

/*
El Reto del Entrenamiento Paralelo:
Creen una función trainSkill(skillName string, wg *sync.WaitGroup) que simule
3 rondas de entrenamiento (con time.Sleep de 300ms cada una) e imprima el progreso
de cada ronda. Lancen 3 goroutines para entrenar "Fuerza", "Destreza" y "Magia" al
mismo tiempo, usando un sync.WaitGroup para esperar a que las 3 terminen antes de
imprimir "¡Entrenamiento completo!" al final.
*/
