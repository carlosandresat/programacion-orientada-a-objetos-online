package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// --- CONFIGURACIÓN INICIAL DEL PERSONAJE ---
	var heroName string
	heroClass := "Warrior"
	heroHP := 100
	heroMaxHP := 100.0
	heroBaseDamage := 15
	isHeroAlive := true

	fmt.Print("Ingresa el nombre de tu héroe: ")
	fmt.Scan(&heroName)

	fmt.Printf("\n¡Bienvenido al reino, %s el %s!\n", heroName, heroClass)
	fmt.Printf("Estadísticas iniciales -> HP: %d/%0.f\n", heroHP, heroMaxHP)
	fmt.Println("--------------------------------------------------")

	// --- CONFIGURACIÓN DEL ENEMIGO ---
	enemyName := "Goblin King"
	enemyHP := 80
	isEnemyAlive := true

	fmt.Printf("¡Un salvaje %s ha aparecido!\n", enemyName)
	fmt.Println("--------------------------------------------------")

	// --- BUCLE PRINCIPAL DE COMBATE ---
	turnCounter := 1

	for isHeroAlive && isEnemyAlive {
		fmt.Printf("\n=== TURNO %d ===\n", turnCounter)
		fmt.Println("1. Atacar")
		fmt.Println("2. Defender")
		fmt.Println("3. Huir")
		fmt.Print("Selecciona tu acción: ")

		var playerChoice int
		fmt.Scan(&playerChoice)

		// --- FASE DEL JUGADOR ---
		playerDefending := false

		switch playerChoice {
		case 1:
			// Lógica de Golpe Crítico (20% de probabilidad)
			isCritical := rand.Float64() < 0.20
			finalDamage := heroBaseDamage

			if isCritical {
				finalDamage = int(float64(heroBaseDamage) * 1.5)
				fmt.Println("💥 ¡GOLPE CRÍTICO!")
			}

			// Modificación del HP del enemigo usando punteros
			var targetPointer *int = &enemyHP
			*targetPointer = *targetPointer - finalDamage

			fmt.Printf("¡Atacaste a %s y le causaste %d de daño!\n", enemyName, finalDamage)

		case 2:
			playerDefending = true
			fmt.Println("🛡️ Te pones en guardia. El daño recibido en este turno se reducirá a la mitad.")

		case 3:
			fmt.Println("🏃 Huyendo del combate... ¡Adiós cobarde!")
			break

		default:
			fmt.Println("❌ Acción no válida. Pierdes el turno por dudar.")
		}

		// Verificación de escape
		if playerChoice == 3 {
			break
		}

		// Verificación de muerte del enemigo
		if enemyHP <= 0 {
			enemyHP = 0
			isEnemyAlive = false
			fmt.Printf("🎉 ¡Has derrotado a %s!\n", enemyName)
			continue
		} else {
			fmt.Printf("HP restante de %s: %d\n", enemyName, enemyHP)
		}

		// --- FASE DEL ENEMIGO ---
		// El enemigo ataca con un daño aleatorio entre 5 y 15
		enemyDamage := rand.IntN(11) + 5

		if playerDefending {
			enemyDamage = enemyDamage / 2
			fmt.Println("🛡️ ¡Tu defensa absorbió parte del impacto!")
		}

		if remainingHP := heroHP; remainingHP <= 25 {
			fmt.Println("⚠️ ¡Tu salud está en un estado crítico!")
		}

		// Modificación del HP del héroe usando punteros
		var heroPointer *int = &heroHP
		*heroPointer = *heroPointer - enemyDamage
		fmt.Printf("⚔️ ¡%s te contraataca y te causa %d de daño!\n", enemyName, enemyDamage)

		// Verificación de muerte del héroe
		if heroHP <= 0 {
			heroHP = 0
			isHeroAlive = false
			fmt.Println("💀 Has caído en combate... GAME OVER.")
		} else {
			hpPercentage := (float64(heroHP) / heroMaxHP) * 100
			fmt.Printf("HP restante de %s: %d (%0.1f%%)\n", heroName, heroHP, hpPercentage)
		}

		turnCounter++
		fmt.Println("--------------------------------------------------")
	}

	// --- FIN DEL JUGABLE SEMANA 1 ---
	fmt.Println("\n=== Simulación finalizada ===")
}
