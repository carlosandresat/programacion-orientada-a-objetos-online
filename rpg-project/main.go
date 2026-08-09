package main

import (
	"fmt"
	"os"
	"rpg-project/game"
	"rpg-project/models"
)

func main() {
	printBanner()

	// 1. Creación de Personaje Interactiva (Semana 1 Input & Switch)
	player := createCharacter()

	fmt.Println("\n=======================================================")
	fmt.Printf("🎉 ¡Bienvenido a la aventura, %s el %s!\n", player.Name(), player.Class())
	fmt.Println("=======================================================")

	// 2. Bucle Principal de Juego (Game Loop - Semana 1 Iteraciones)
	for {
		printMainMenu()

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil {
			fmt.Println("❌ Opción inválida. Por favor ingresa un número.")
			clearInputBuffer()
			continue
		}

		switch choice {
		case 1:
			// Exploración: combate, hallazgos, trampas o mercader ambulante
			if game.Explore(player) {
				fmt.Println("\n🪦 GAME OVER — Has caído en la mazmorra. ¡Inténtalo de nuevo!")
				os.Exit(0)
			}

		case 2:
			// Enfrentar a un Jefe (elegido libremente, ya no aparece en la exploración)
			if game.ChallengeBoss(player) {
				fmt.Println("\n🪦 GAME OVER — Has caído ante un jefe. ¡Inténtalo de nuevo!")
				os.Exit(0)
			}

		case 3:
			// Abrir Inventario
			game.OpenInventory(player)

		case 4:
			// Visitar Tienda
			game.OpenShop(player)

		case 5:
			// Ver Estadísticas del Personaje
			fmt.Println("\n=======================================================")
			fmt.Println("📊 ESTADÍSTICAS Y ESTADO DEL PERSONAJE")
			fmt.Println("=======================================================")
			fmt.Println(player.StatusString())
			fmt.Println("=======================================================")
			fmt.Println(" Presiona Enter para continuar...")
			clearInputBuffer()

		case 6:
			// Ver Misiones
			game.ShowQuests(player)

		case 7:
			// Salir
			fmt.Println("\n👋 ¡Gracias por jugar GoQuest! Hasta la próxima aventura.")
			return

		default:
			fmt.Println("❌ Opción no válida. Elige una opción entre 1 y 7.")
		}
	}
}

func printBanner() {
	fmt.Print(`
   ___       ___                  _    
  / _ \___  / _ \ _  _ ___  ___ _| |_  
 / // / _ \/ // /| || / -_)(_-</  _|  
/____/\___/\___\_\\_,_\___//___/\__|  
                                       
  === Juego RPG en Go — POO Universidad ===
`)
}

func printMainMenu() {
	fmt.Println("\n=======================================================")
	fmt.Println("🏰 MENÚ PRINCIPAL — GOQUEST")
	fmt.Println("=======================================================")
	fmt.Println("1. ⚔️  Explorar Mazmorra (Buscar Enemigo)")
	fmt.Println("2. 👑 Enfrentar a un Jefe")
	fmt.Println("3. 🎒 Abrir Inventario y Equipamiento")
	fmt.Println("4. 🏪 Visitar Tienda de Ítems")
	fmt.Println("5. 📊 Ver Estadísticas del Héroe")
	fmt.Println("6. 📜 Ver Misiones")
	fmt.Println("7. 🚪 Salir del Juego")
	fmt.Println("-------------------------------------------------------")
	fmt.Print("Elige una opción (1-7): ")
}

func createCharacter() *models.Character {
	var name string
	fmt.Print("⚔️  Ingresa el nombre de tu Héroe: ")
	fmt.Scan(&name)
	if name == "" {
		name = "Aventurero"
	}

	fmt.Println("\n--- ELIGE TU CLASE ---")
	fmt.Println("1. 🛡️  Warrior (Guerrero): Alta salud y ataque físico. Inicio: Espada y Grito de Guerra.")
	fmt.Println("2. 🔮 Mage (Mago): Alto maná y poder mágico. Inicio: Varita Arcana, Bola de Fuego y Ráfaga Hielo.")
	fmt.Println("3. 🗡️  Rogue (Pícaro): Balanceado, ataques rápidos y drenaje. Inicio: Dagas Gemelas y Golpe Sombrío.")
	fmt.Print("Elige el número de tu clase (1-3): ")

	var classChoice int
	fmt.Scan(&classChoice)

	className := "Warrior"
	switch classChoice {
	case 2:
		className = "Mage"
	case 3:
		className = "Rogue"
	default:
		className = "Warrior"
	}

	return models.NewCharacter(name, className)
}

func clearInputBuffer() {
	var dummy string
	fmt.Scanln(&dummy)
}
