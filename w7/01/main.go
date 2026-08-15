package main

import (
	"fmt"
	"sync"
	"time"
)

// Background task function
func castSpellOverTime(spellName string, wg *sync.WaitGroup) {
	defer wg.Done() // Signal completion when function ends

	for i := 1; i <= 3; i++ {
		time.Sleep(500 * time.Millisecond) // Simulating time-consuming work
		fmt.Printf("✨ [Background Spell] %s active... tick %d\n", spellName, i)
	}
	fmt.Printf("🔥 [Background Spell] %s completed!\n", spellName)
}

func main() {
	fmt.Println("--- GOROUTINES DEMO ---")

	var wg sync.WaitGroup

	// Registering 2 goroutines in the WaitGroup
	wg.Add(2)

	// Launching concurrent goroutines with 'go'
	go castSpellOverTime("Regeneration Aura", &wg)
	go castSpellOverTime("Poison Cloud", &wg)

	fmt.Println("⚔️ Main hero continues fighting in the main thread...")

	// Waiting for all background goroutines to finish
	wg.Wait()
	fmt.Println("All background spells finished. Main execution continues.")
}
