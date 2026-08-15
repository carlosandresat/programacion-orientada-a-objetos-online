package main

import (
	"fmt"
	"os"
	"rpg-project/game"
	"rpg-project/models"
)

func main() {
	printBanner()

	// Roster: todos los personajes creados por el jugador. Party: hasta 4 de ellos,
	// activos en la partida (Bloque 3). startupMenu decide si arrancan vacíos (Nueva
	// Partida, crea personajes) o reconstruidos desde una ranura guardada (Cargar Partida).
	roster, party := startupMenu()

	fmt.Println("\n=======================================================")
	fmt.Println("🎉 ¡Bienvenidos a la aventura, aventureros!")
	printPartyRoster(party)
	fmt.Println("=======================================================")

	// Bucle Principal de Juego (Game Loop - Semana 1 Iteraciones)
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
			// Exploración: combate, hallazgos, trampas, eventos con decisión o mercader
			// ambulante, dentro del bioma que el jugador elija (Bloque 11)
			zone := selectZone()
			if game.Explore(party, zone) {
				fmt.Println("\n🪦 GAME OVER — El party ha caído en la mazmorra. ¡Inténtalo de nuevo!")
				os.Exit(0)
			}

		case 2:
			// Enfrentar a un Jefe (elegido libremente, ya no aparece en la exploración)
			if game.ChallengeBoss(party) {
				fmt.Println("\n🪦 GAME OVER — El party ha caído ante un jefe. ¡Inténtalo de nuevo!")
				os.Exit(0)
			}

		case 3:
			// Abrir Inventario compartido del party
			game.OpenInventory(party)

		case 4:
			// Visitar Tienda
			game.OpenShop(party)

		case 5:
			// Ver Estadísticas de cada miembro del party
			printPartyStats(party)

		case 6:
			// Ver Misiones
			game.ShowQuests(party)

		case 7:
			// Gestionar Roster y Party
			manageRosterAndParty(roster, party)

		case 8:
			// Guardar Partida (SERIALIZACIÓN EJEMPLO — ver game/savefile.go)
			game.ShowSaveMenu(roster, party)

		case 9:
			// Cargar Partida: si tiene éxito, reemplaza el roster y el party activos por
			// los reconstruidos desde el archivo.
			if loadedRoster, loadedParty, ok := game.ShowLoadMenu(); ok {
				roster = loadedRoster
				party = loadedParty
				fmt.Println("\n=======================================================")
				fmt.Println("🎉 ¡Bienvenidos de vuelta, aventureros!")
				printPartyRoster(party)
				fmt.Println("=======================================================")
			}

		case 10:
			// Ver Bestiario (Bloque A, Semana 8): fichas de los enemigos ya Inspeccionados.
			showBestiary(party)

		case 11:
			// Salir
			fmt.Println("\n👋 ¡Gracias por jugar GoQuest! Hasta la próxima aventura.")
			return

		default:
			fmt.Println("❌ Opción no válida. Elige una opción entre 1 y 11.")
		}
	}
}

// startupMenu decide cómo arranca la partida: crear personajes desde cero (Nueva Partida,
// el único flujo que existía antes del sistema de guardado) o reconstruir el roster/party
// desde una ranura ya guardada (Cargar Partida). Si la carga falla o se cancela, cae de
// vuelta al flujo de partida nueva en vez de dejar al jugador sin roster.
func startupMenu() (*models.Roster, *models.Party) {
	fmt.Println("\n=======================================================")
	fmt.Println("1. 🆕 Nueva Partida")
	fmt.Println("2. 📂 Cargar Partida")
	fmt.Println("=======================================================")
	fmt.Print("Elige una opción (1-2): ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil {
		choice = 1
	}

	if choice == 2 {
		if loadedRoster, loadedParty, ok := game.ShowLoadMenu(); ok {
			return loadedRoster, loadedParty
		}
		fmt.Println("No se cargó ninguna partida — empezando una nueva.")
	}

	roster := models.NewRoster()
	party := models.NewParty()
	setupInitialParty(roster, party)
	return roster, party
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
	fmt.Println("3. 🎒 Abrir Inventario y Equipamiento del Party")
	fmt.Println("4. 🏪 Visitar Tienda de Ítems")
	fmt.Println("5. 📊 Ver Estadísticas del Party")
	fmt.Println("6. 📜 Ver Misiones")
	fmt.Println("7. 🧑‍🤝‍🧑 Gestionar Roster y Party")
	fmt.Println("8. 💾 Guardar Partida")
	fmt.Println("9. 📂 Cargar Partida")
	fmt.Println("10. 📖 Ver Bestiario")
	fmt.Println("11. 🚪 Salir del Juego")
	fmt.Println("-------------------------------------------------------")
	fmt.Print("Elige una opción (1-11): ")
}

// printPartyStats muestra la ficha de estado completa de cada miembro del party activo,
// más el oro y la mochila compartidos (Bloque 3).
func printPartyStats(party *models.Party) {
	fmt.Println("\n=======================================================")
	fmt.Println("📊 ESTADÍSTICAS Y ESTADO DEL PARTY")
	fmt.Println("=======================================================")
	fmt.Printf("💰 Oro del party: %d | 🎒 Objetos en mochila: %d\n", party.Gold(), len(party.Bag()))
	if party.Size() == 0 {
		fmt.Println("🚫 El party no tiene personajes. Ve a 'Gestionar Roster y Party'.")
	}
	for _, m := range party.Members() {
		fmt.Println("-------------------------------------------------------")
		fmt.Println(m.StatusString())
	}
	fmt.Println("=======================================================")
	fmt.Println(" Presiona Enter para continuar...")
	clearInputBuffer()
}

func printPartyRoster(party *models.Party) {
	for _, m := range party.Members() {
		fmt.Printf(" - %s el %s (Nivel %d)\n", m.Name(), m.Class(), m.Level())
	}
}

// setupInitialParty crea entre 1 y MaxPartySize personajes para el roster inicial y forma
// el party activo con todos ellos (Bloque 3). Es la única vez que se fuerza la creación de
// personajes; después de esto, el roster crece desde el menú "Gestionar Roster y Party".
func setupInitialParty(roster *models.Roster, party *models.Party) {
	fmt.Printf("\n¿Cuántos personajes quieres crear para tu party? (1-%d): ", models.MaxPartySize)
	var count int
	_, err := fmt.Scan(&count)
	if err != nil || count < 1 {
		count = 1
	}
	if count > models.MaxPartySize {
		count = models.MaxPartySize
	}

	for i := 0; i < count; i++ {
		fmt.Printf("\n--- Personaje %d de %d ---\n", i+1, count)
		c := createCharacter()
		roster.Add(c)
		if err := party.Add(c); err != nil {
			fmt.Println("❌", err)
		}
	}
}

func createCharacter() *models.Character {
	var name string
	fmt.Print("⚔️  Ingresa el nombre de tu Héroe: ")
	fmt.Scan(&name)
	if name == "" {
		name = "Aventurero"
	}

	fmt.Println("\n--- ELIGE TU CLASE ---")
	fmt.Println("1. ⚔️  Warrior    | Nicho: Daño físico sostenido       | Carencia: sin curación ni magia útil")
	fmt.Println("2. 🗡️  Rogue      | Nicho: Actúa primero, debuffs      | Carencia: frágil, sin curación")
	fmt.Println("3. 🛡️  Paladín    | Nicho: Tanque-soporte, magia Light | Carencia: mata muy lento")
	fmt.Println("4. ✨ Mago Blanco | Nicho: Curación, buffs, Light      | Carencia: casi no hace daño")
	fmt.Println("5. 🔮 Mago Negro  | Nicho: Daño mágico puro            | Carencia: de cristal, 2 golpes y cae")
	fmt.Println("6. 💀 Nigromante  | Nicho: DoT, drenaje, magia Dark    | Carencia: el HP más bajo del juego")
	fmt.Println("7. 🏹 Cazador     | Nicho: Físico rápido + utilidad    | Carencia: sin curación, defensa baja")
	fmt.Print("Elige el número de tu clase (1-7): ")

	var classChoice int
	fmt.Scan(&classChoice)

	classNames := map[int]string{
		1: "Warrior",
		2: "Rogue",
		3: "Paladín",
		4: "Mago Blanco",
		5: "Mago Negro",
		6: "Nigromante",
		7: "Cazador",
	}

	className, ok := classNames[classChoice]
	if !ok {
		className = "Warrior"
	}

	return models.NewCharacter(name, className)
}

// selectZone muestra el menú de biomas explorables (Bloque 11, ver models.Zone) y devuelve
// el elegido. Una opción inválida cae por defecto en la primera zona del registro.
func selectZone() models.Zone {
	fmt.Println("\n--- ELIGE LA ZONA A EXPLORAR ---")
	for idx, key := range models.ZoneOrder {
		z := models.ZoneRegistry[key]
		fmt.Printf(" [%d] %-10s (Nivel recomendado: %d) — %s\n", idx+1, z.Name(), z.RecommendedLevel(), z.Description())
	}
	fmt.Print("Selecciona una zona: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice < 1 || choice > len(models.ZoneOrder) {
		choice = 1
	}

	return models.ZoneRegistry[models.ZoneOrder[choice-1]]
}

func clearInputBuffer() {
	var dummy string
	fmt.Scanln(&dummy)
}

// ==================================================
// GESTIÓN DE ROSTER Y PARTY (Bloque 3)
// ==================================================

// manageRosterAndParty es el menú de la opción "Gestionar Roster y Party": crear nuevos
// personajes para el roster, y decidir cuáles de ellos forman el party activo (hasta 4)
// que participa en exploración y combates.
func manageRosterAndParty(roster *models.Roster, party *models.Party) {
	for {
		fmt.Println("\n=============================================")
		fmt.Println("🧑‍🤝‍🧑 ROSTER Y PARTY")
		fmt.Println("=============================================")
		printRosterAndPartyOverview(roster, party)
		fmt.Println("---------------------------------------------")
		fmt.Println(" 1. Crear nuevo personaje para el roster")
		fmt.Println(" 2. Añadir un personaje del roster al party activo")
		fmt.Println(" 3. Quitar un personaje del party activo")
		fmt.Println(" 4. Borrar un personaje del roster permanentemente")
		fmt.Println(" 0. Volver al menú principal")
		fmt.Println("---------------------------------------------")
		fmt.Print("Selecciona una opción: ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil || choice == 0 {
			return
		}

		switch choice {
		case 1:
			c := createCharacter()
			roster.Add(c)
			fmt.Printf("✅ %s se unió al roster.\n", c.Name())

		case 2:
			addRosterCharacterToParty(roster, party)

		case 3:
			removePartyMember(party)

		case 4:
			deleteRosterCharacter(roster, party)

		default:
			fmt.Println("❌ Opción inválida.")
		}
	}
}

func printRosterAndPartyOverview(roster *models.Roster, party *models.Party) {
	fmt.Println("Personajes del roster:")
	if roster.Count() == 0 {
		fmt.Println("  (vacío)")
	}
	for idx, c := range roster.Characters() {
		inParty := ""
		for _, m := range party.Members() {
			if m == c {
				inParty = " [EN EL PARTY]"
				break
			}
		}
		fmt.Printf("  [%d] %s el %s (Nivel %d)%s\n", idx+1, c.Name(), c.Class(), c.Level(), inParty)
	}

	fmt.Printf("Party activo (%d/%d):\n", party.Size(), models.MaxPartySize)
	if party.Size() == 0 {
		fmt.Println("  (vacío)")
	}
	for idx, m := range party.Members() {
		fmt.Printf("  [%d] %s el %s (Nivel %d) — HP: %d/%d\n", idx+1, m.Name(), m.Class(), m.Level(), m.HP(), m.MaxHP())
	}
}

func addRosterCharacterToParty(roster *models.Roster, party *models.Party) {
	if party.IsFull() {
		fmt.Println("🚫 El party ya tiene el máximo de 4 miembros.")
		return
	}

	fmt.Print("Número del personaje del roster a añadir (0 para cancelar): ")
	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return
	}

	c, err := roster.Get(choice - 1)
	if err != nil {
		fmt.Println("❌", err)
		return
	}

	if err := party.Add(c); err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Printf("✅ %s se unió al party.\n", c.Name())
}

func removePartyMember(party *models.Party) {
	if party.Size() == 0 {
		fmt.Println("🚫 El party está vacío.")
		return
	}

	fmt.Print("Número del miembro a quitar del party (0 para cancelar): ")
	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return
	}

	removed, err := party.Remove(choice - 1)
	if err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Printf("✅ %s salió del party activo (sigue en tu roster).\n", removed.Name())
}

func deleteRosterCharacter(roster *models.Roster, party *models.Party) {
	if roster.Count() == 0 {
		fmt.Println("🚫 El roster está vacío.")
		return
	}

	fmt.Print("Número del personaje del roster a borrar permanentemente (0 para cancelar): ")
	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return
	}

	removed, err := roster.Remove(choice - 1)
	if err != nil {
		fmt.Println("❌", err)
		return
	}
	party.RemoveCharacter(removed)
	fmt.Printf("🗑️ %s fue borrado del roster.\n", removed.Name())
}

// ==================================================
// BESTIARIO (Bloque A, Semana 8)
// ==================================================

// showBestiary lista todas las especies del juego (comunes + jefes): las ya
// Inspeccionadas en combate muestran su nombre y se pueden abrir para ver la ficha
// completa; las que faltan aparecen como "???" -- el hueco visible es lo que motiva a
// completar el bestiario.
func showBestiary(party *models.Party) {
	for {
		names := models.AllSpeciesNames()
		fmt.Println("\n=======================================================")
		fmt.Printf("📖 BESTIARIO (%d/%d descubiertos)\n", party.Bestiary().Count(), len(names))
		fmt.Println("=======================================================")
		for idx, name := range names {
			if party.Bestiary().IsKnown(name) {
				fmt.Printf(" [%d] %s\n", idx+1, name)
			} else {
				fmt.Printf(" [%d] ???\n", idx+1)
			}
		}
		fmt.Println("-------------------------------------------------------")
		fmt.Print("Número para ver la ficha completa (0 para volver): ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil || choice == 0 {
			return
		}
		if choice < 1 || choice > len(names) {
			fmt.Println("❌ Opción inválida.")
			continue
		}

		entry, ok := party.Bestiary().Entry(names[choice-1])
		if !ok {
			fmt.Println("❓ Todavía no has inspeccionado a este enemigo -- su ficha sigue siendo un misterio.")
			continue
		}
		printBestiaryEntry(entry)
	}
}

// printBestiaryEntry muestra la ficha completa de una especie ya descubierta: la misma
// información que revela Inspeccionar en combate (game.executeInspect), guardada para
// consultarla sin tener que volver a pelear.
func printBestiaryEntry(entry models.BestiaryEntry) {
	fmt.Println("\n-------------------------------------------------------")
	fmt.Printf("👾 %s [%s] (visto a Nivel %d)\n", entry.Name, entry.Element, entry.SeenAtLevel)
	fmt.Println("Estadísticas capturadas al nivel indicado -- pueden estar desactualizadas si el enemigo ha aparecido a niveles más altos desde entonces.")

	weaknesses := models.GetWeaknesses(entry.Element)
	if len(weaknesses) > 0 {
		fmt.Printf("Débil contra: %v\n", weaknesses)
	} else {
		fmt.Println("Débil contra: ningún elemento detectado")
	}

	fmt.Printf("Ataque Físico: %d | Ataque Mágico: %d\n", entry.PhysicalAttack, entry.MagicAttack)
	fmt.Printf("Defensa Física: %d | Defensa Mágica: %d\n", entry.PhysicalDefense, entry.MagicDefense)
	fmt.Printf("Velocidad: %d\n", entry.Speed)

	fmt.Println("Moveset completo:")
	for _, move := range entry.Moves {
		fmt.Printf(" - %s (%s)", move.Name(), move.Kind())
		if move.Element() != models.ElementNone {
			fmt.Printf(" [%s]", move.Element())
		}
		fmt.Printf(" | Peso: %d\n", move.Weight())
	}
	fmt.Println("-------------------------------------------------------")
}
