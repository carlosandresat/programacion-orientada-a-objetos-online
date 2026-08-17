package main

import (
	"fmt"
	// Importando un paquete local (asumiendo que el módulo se llama "rpg_game")
	"rpg_game/combat"
)

func main() {
	fmt.Println("--- INICIO DEL JUEGO ---")

	// Accediendo a elementos exportados desde el paquete
	combat.PerformAction()

	enemy := combat.Enemy{Name: "Orc Orcson", HP: 120}
	fmt.Printf("Apareció: %s con %d de Vida\n", enemy.Name, enemy.HP)
}
