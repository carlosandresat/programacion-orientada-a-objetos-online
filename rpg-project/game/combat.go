package game

import (
	"fmt"
	"rpg-project/models"
	"strings"
)

// ==================================================
// CLIENTE DE CONSOLA DEL MOTOR DE COMBATE (Bloque D, Semana 8)
// ==================================================
// Hasta el Bloque D, este archivo ERA el motor de combate: todo el estado vivía en variables
// locales de startCombat y las decisiones del jugador se leían con fmt.Scan en pleno medio de
// la resolución de cada acción. Ahora el motor vive en models (models/combat_state.go y
// models/combat_resolve.go) como un CombatState que AdvanceCombat avanza sin tocar
// stdin/stdout, y este archivo pasa a ser un cliente más -- el primero, el de consola -- que:
//
//  1. arma un models.CombatAction completo (objetivo incluido) preguntando por stdin, y
//  2. se lo entrega a models.AdvanceCombat, que resuelve esa acción y todos los turnos
//     automáticos que le siguen hasta la próxima decisión humana, y
//  3. imprime los models.CombatEvent que devuelve, en orden.
//
// El criterio de aceptación del bloque es que el juego de consola se sienta exactamente
// igual que antes del refactor -- por eso los mensajes reproducen el texto original casi
// palabra por palabra, solo que ahora nacen como CombatEvent en vez de fmt.Printf directo.

// StartCombat ejecuta el combate entre el party y uno o varios enemigos (oleada, o un único
// jefe). Retorna true si el party derrota a todos los enemigos.
func StartCombat(party *models.Party, enemies []*models.Enemy) bool {
	printCombatIntro(party, enemies)
	state, introEvents := models.NewCombatState(party, enemies)
	return runConsoleCombat(state, introEvents)
}

// StartAmbushCombat es como StartCombat, pero los enemigos llegan con su contador CT ya
// listo (Bloque C, Semana 8): actúan antes que el party sin esperar ningún tick.
func StartAmbushCombat(party *models.Party, enemies []*models.Enemy) bool {
	printCombatIntro(party, enemies)
	state, introEvents := models.NewAmbushCombatState(party, enemies)
	return runConsoleCombat(state, introEvents)
}

// printCombatIntro anuncia el inicio del combate: cuántos enemigos aparecen y, de cada uno,
// lo que el bestiario del party ya sepa (Bloque A) o un signo de interrogación si no.
func printCombatIntro(party *models.Party, enemies []*models.Enemy) {
	fmt.Println("\n=======================================================")
	if len(enemies) == 1 {
		fmt.Println("⚔️  ¡UN ENEMIGO APARECE!  ⚔️")
	} else {
		fmt.Printf("⚔️  ¡UNA OLEADA DE %d ENEMIGOS APARECE!  ⚔️\n", len(enemies))
	}
	for _, e := range enemies {
		fmt.Printf("¡Se enfrentan a: %s!\n", enemyEncounterLine(e, party.Bestiary()))
	}
	fmt.Println("=======================================================")
}

// enemyEncounterLine arma la línea que anuncia a un enemigo al iniciar el combate (Bloque
// A): si el party ya lo tiene registrado en el Bestiario, se le regala su ficha completa --
// ya se la ganó. Si no, solo se revelan nombre y elemento; el resto queda como incógnita
// hasta Inspeccionar (la barra de Vida se sigue mostrando aparte, en printEnemyGroup).
func enemyEncounterLine(e *models.Enemy, bestiary *models.Bestiary) string {
	if bestiary != nil && bestiary.IsKnown(e.Name()) {
		return e.StatusString()
	}
	return fmt.Sprintf("%s [%s] | ATK Fís: ??? | ATK Mág: ??? | DEF Fís: ??? | DEF Mág: ??? | VEL: ???",
		e.Name(), e.Element())
}

// runConsoleCombat es el bucle que conduce un combate ya creado hasta su desenlace: muestra
// el estado inicial, avanza el motor con AdvanceCombat y, cada vez que hace falta una
// decisión humana, arma un CombatAction preguntando por stdin. Al terminar, imprime el
// resumen y resuelve la elección de talentos pendiente (Bloque D.5: eso ya no bloquea dentro
// del motor).
func runConsoleCombat(state *models.CombatState, introEvents []models.CombatEvent) bool {
	printEvents(introEvents)

	fmt.Println("\n--- ESTADO INICIAL ---")
	printPartyGroup(state.Party)
	printEnemyGroup(state.Enemies)
	fmt.Println("-------------------------------------------------------")

	printEvents(models.AdvanceCombat(state, nil))

	for state.Outcome == models.CombatOngoing {
		ally := state.Turn
		printPartyGroup(state.Party)
		printEnemyGroup(state.Enemies)
		// TurnStartEvents (disparadores OnTurnStart) se muestran aquí, después del estado y
		// antes del menú -- el mismo orden que tenía la consola antes de D. Viven en un
		// campo aparte del CombatState en vez de en el lote de AdvanceCombat precisamente
		// para poder intercalarlos en este punto exacto.
		printEvents(state.TurnStartEvents)
		state.TurnStartEvents = nil
		action := promptAllyAction(state, ally)
		printEvents(models.AdvanceCombat(state, &action))
	}

	fmt.Print(buildCombatSummary(state))

	if state.Outcome != models.CombatVictory {
		return false
	}

	for _, member := range state.PendingLevelUps {
		for member.PendingTalentPoints() > 0 {
			PromptTalentChoice(member)
		}
	}
	return true
}

// printEvents muestra, en orden, los eventos devueltos por una llamada a AdvanceCombat.
func printEvents(events []models.CombatEvent) {
	for _, evt := range events {
		fmt.Println(evt.Message)
	}
}

// printPartyGroup muestra el estado de todos los miembros del party, vivos o caídos (Bloque
// B): PrintCombatStatus ya marca [CAÍDO] a quien esté a 0 HP.
func printPartyGroup(party *models.Party) {
	for _, m := range party.Members() {
		models.PrintCombatStatus(m)
	}
}

// printEnemyGroup muestra el estado de todos los enemigos vivos del encuentro.
func printEnemyGroup(enemies []*models.Enemy) {
	for _, e := range enemies {
		if e.IsAlive() {
			models.PrintCombatStatus(e)
		}
	}
}

// buildCombatSummary arma el resumen de combate mostrado al terminar (Bloque 13): turnos
// totales, daño infligido y recibido por cada miembro del party, y el mejor golpe del
// combate. Se alimenta enteramente del log ya acumulado en CombatState (Bloque D: reemplaza
// al CombatLogger atado a la consola).
func buildCombatSummary(state *models.CombatState) string {
	members := state.Party.Members()
	dealt := make(map[string]int, len(members))
	received := make(map[string]int, len(members))
	bestActor, bestTarget, bestDamage := "", "", 0

	for _, evt := range state.Log {
		if evt.Damage <= 0 {
			continue
		}
		if evt.DealtByAlly {
			dealt[evt.Actor] += evt.Damage
		} else {
			received[evt.Target] += evt.Damage
		}
		if evt.Damage > bestDamage {
			bestDamage = evt.Damage
			bestActor = evt.Actor
			bestTarget = evt.Target
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\n📋 --- RESUMEN DE COMBATE (%d acción(es)) ---\n", state.ActionCount)
	for _, m := range members {
		fmt.Fprintf(&b, " - %-12s | 💥 Daño infligido: %-4d | 🩹 Daño recibido: %d\n", m.Name(), dealt[m.Name()], received[m.Name()])
	}
	if bestDamage > 0 {
		fmt.Fprintf(&b, "🏆 Mejor golpe: %s → %s por %d de daño\n", bestActor, bestTarget, bestDamage)
	}
	return b.String()
}

// ==================================================
// MENÚ DE TURNO (gather -- arma el CombatAction, Bloque D.3)
// ==================================================

// promptAllyAction muestra el menú de acción del personaje al que le toca actuar y arma el
// CombatAction correspondiente a lo que elige. Si el jugador cancela un submenú, se vuelve a
// mostrar el menú principal del mismo personaje -- el turno no avanza (no se llama a
// AdvanceCombat) hasta que se arma una acción ejecutable.
func promptAllyAction(state *models.CombatState, ally *models.Character) models.CombatAction {
	party := state.Party
	enemies := state.Enemies

	for {
		fmt.Printf("\n👤 --- Turno de %s (%s, Nivel %d) ---\n", ally.Name(), ally.Class(), ally.Level())
		models.PrintCombatStatus(ally)
		fmt.Printf("🦵 Maná: %d/%d | 💰 Oro del party: %d\n", ally.MP(), ally.MaxMP(), party.Gold())
		fmt.Printf("1. ⚔️  Atacar con Arma (Costo: %d CT)\n", models.CTCostPhysicalAttack)
		fmt.Println("2. 🔮 Lanzar Hechizo (Costo: según hechizo)")
		fmt.Printf("3. 🧪 Usar Consumible de la Mochila del Party (Costo: %d CT)\n", models.CTCostConsumable)
		fmt.Printf("4. 🗡️  Cambiar Arma Equipada (Costo: %d CT)\n", models.CTCostSwapEquipment)
		fmt.Printf("5. 🛡️  Cambiar Armadura Equipada (Costo: %d CT)\n", models.CTCostSwapEquipment)
		fmt.Printf("6. 🏃 Huir del Combate, todo el party (Costo si falla: %d CT)\n", models.CTCostFleeFailed)
		if ally.CanInspect() {
			fmt.Printf("7. 🔍 Inspeccionar Enemigo, exclusivo de tu clase (Costo: %d CT)\n", models.CTCostInspect)
		}
		fmt.Println("-------------------------------------------------------")
		fmt.Print("¿Qué acción deseas tomar?: ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil {
			choice = 1 // Por defecto atacar si ingresa algo inválido
		}

		switch choice {
		case 1:
			idx := promptEnemyIndex(enemies)
			if idx < 0 {
				continue
			}
			return models.CombatAction{Kind: models.ActionPhysicalAttack, EnemyTargetIndex: idx}

		case 2:
			if action, ok := promptSpellAction(state, ally); ok {
				return action
			}

		case 3:
			if action, ok := promptItemAction(party); ok {
				return action
			}

		case 4:
			if action, ok := promptSwapAction(party, ally, models.ActionSwapWeapon); ok {
				return action
			}

		case 5:
			if action, ok := promptSwapAction(party, ally, models.ActionSwapArmor); ok {
				return action
			}

		case 6:
			return models.CombatAction{Kind: models.ActionFlee}

		case 7:
			if ally.CanInspect() {
				idx := promptEnemyIndex(enemies)
				if idx < 0 {
					continue
				}
				return models.CombatAction{Kind: models.ActionInspect, EnemyTargetIndex: idx}
			}
			// Clase sin acceso a Inspeccionar: opción inválida, no consume el turno.
		}
		// Elección inválida o submenú cancelado: se repite el turno del mismo personaje.
	}
}

// promptEnemyIndex elige el índice de un enemigo vivo dentro de enemies. Si solo queda uno
// vivo lo retorna directo sin preguntar; -1 si no hay ninguno o la elección es inválida.
func promptEnemyIndex(enemies []*models.Enemy) int {
	aliveIdx := make([]int, 0, len(enemies))
	for i, e := range enemies {
		if e.IsAlive() {
			aliveIdx = append(aliveIdx, i)
		}
	}
	if len(aliveIdx) == 0 {
		return -1
	}
	if len(aliveIdx) == 1 {
		return aliveIdx[0]
	}

	fmt.Println("\n--- ELIGE OBJETIVO ---")
	for pos, idx := range aliveIdx {
		e := enemies[idx]
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", pos+1, e.Name(), e.HP(), e.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(aliveIdx) {
		return -1
	}
	return aliveIdx[choice-1]
}

// promptAllyIndex elige el índice de un aliado vivo del party (por ejemplo, sobre quién usar
// un consumible). Si solo queda uno con vida, lo retorna directo sin preguntar.
func promptAllyIndex(members []*models.Character) int {
	aliveIdx := make([]int, 0, len(members))
	for i, m := range members {
		if m.IsAlive() {
			aliveIdx = append(aliveIdx, i)
		}
	}
	if len(aliveIdx) == 0 {
		return -1
	}
	if len(aliveIdx) == 1 {
		return aliveIdx[0]
	}

	fmt.Println("\n--- ELIGE ALIADO OBJETIVO ---")
	for pos, idx := range aliveIdx {
		m := members[idx]
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", pos+1, m.Name(), m.HP(), m.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(aliveIdx) {
		return -1
	}
	return aliveIdx[choice-1]
}

// promptFallenAllyIndex es lo opuesto de promptAllyIndex: pide elegir a un aliado CAÍDO
// (Bloque B), para un ítem o hechizo de resurrección. -1 si no hay ninguno.
func promptFallenAllyIndex(members []*models.Character) int {
	fallenIdx := make([]int, 0, len(members))
	for i, m := range members {
		if !m.IsAlive() {
			fallenIdx = append(fallenIdx, i)
		}
	}
	if len(fallenIdx) == 0 {
		return -1
	}
	if len(fallenIdx) == 1 {
		return fallenIdx[0]
	}

	fmt.Println("\n--- ELIGE ALIADO CAÍDO A REVIVIR ---")
	for pos, idx := range fallenIdx {
		m := members[idx]
		fmt.Printf(" [%d] %s (%s, Nivel %d)\n", pos+1, m.Name(), m.Class(), m.Level())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(fallenIdx) {
		return -1
	}
	return fallenIdx[choice-1]
}

// promptSpellAction muestra los hechizos conocidos, deja elegir uno y arma su objetivo según
// el tipo de hechizo (Bloque 5): un hechizo de Área no pregunta objetivo, uno dirigido a
// enemigos pide un enemigo, uno de Curación/Buff pide un aliado vivo, y Resurrección pide un
// aliado caído. Valida Maná (o Vida, para el Pacto Oscuro) aquí, en el cliente, para no
// gastar el turno del jugador en una acción que el motor rechazaría igual.
func promptSpellAction(state *models.CombatState, ally *models.Character) (models.CombatAction, bool) {
	spells := ally.Spells()
	if len(spells) == 0 {
		fmt.Println("🚫 No conoces ningún hechizo.")
		return models.CombatAction{}, false
	}

	fmt.Println("\n--- HECHIZOS CONOCIDOS ---")
	for idx, spell := range spells {
		fmt.Printf(" [%d] %s\n", idx+1, spell.Description())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Elige el número de hechizo a lanzar: ")

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(spells) {
		return models.CombatAction{}, false
	}
	spell := spells[choice-1]

	if spell.SpellType() == models.SpellHPToMP {
		if ally.HP() <= spell.HPCost() {
			fmt.Println("❌ No tienes suficiente Vida para pagar el Pacto Oscuro.")
			return models.CombatAction{}, false
		}
	} else if ally.MP() < spell.MPCost() {
		fmt.Println("❌ ¡Maná insuficiente para lanzar el hechizo!")
		return models.CombatAction{}, false
	}

	action := models.CombatAction{Kind: models.ActionCastSpell, SpellIndex: choice - 1, EnemyTargetIndex: -1, AllyTargetIndex: -1}

	switch spell.SpellType() {
	case models.SpellDamage, models.SpellDrain, models.SpellDebuff, models.SpellDoT:
		if spell.TargetsAll() {
			return action, true
		}
		idx := promptEnemyIndex(state.Enemies)
		if idx < 0 {
			return models.CombatAction{}, false
		}
		action.EnemyTargetIndex = idx

	case models.SpellHeal, models.SpellBuff:
		if spell.TargetsAll() {
			return action, true
		}
		idx := promptAllyIndex(state.Party.Members())
		if idx < 0 {
			return models.CombatAction{}, false
		}
		action.AllyTargetIndex = idx

	case models.SpellRiskyPhysical, models.SpellRiskyMagic, models.SpellGamble:
		idx := promptEnemyIndex(state.Enemies)
		if idx < 0 {
			return models.CombatAction{}, false
		}
		action.EnemyTargetIndex = idx

	case models.SpellRevive:
		idx := promptFallenAllyIndex(state.Party.Members())
		if idx < 0 {
			fmt.Println("🚫 No hay ningún aliado caído a quien revivir.")
			return models.CombatAction{}, false
		}
		action.AllyTargetIndex = idx

	case models.SpellHPToMP:
		// Sin objetivo.
	}

	return action, true
}

// promptItemAction muestra los consumibles de la mochila compartida del party, deja elegir
// uno y arma su objetivo: los ítems de resurrección se eligen entre los caídos (Bloque B),
// el resto entre los vivos.
func promptItemAction(party *models.Party) (models.CombatAction, bool) {
	bag := party.Bag()
	consumables := make([]int, 0)

	fmt.Println("\n--- CONSUMIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsConsumable() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			consumables = append(consumables, idx)
			count++
		}
	}

	if len(consumables) == 0 {
		fmt.Println("🚫 No hay consumibles disponibles en la mochila del party.")
		return models.CombatAction{}, false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona consumible a usar: ")

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(consumables) {
		return models.CombatAction{}, false
	}
	realIdx := consumables[choice-1]
	selectedItem := bag[realIdx]

	var allyIdx int
	if selectedItem.EffectType() == models.EffectRevive {
		allyIdx = promptFallenAllyIndex(party.Members())
		if allyIdx < 0 {
			fmt.Println("🚫 No hay ningún aliado caído a quien revivir.")
			return models.CombatAction{}, false
		}
	} else {
		allyIdx = promptAllyIndex(party.Members())
		if allyIdx < 0 {
			return models.CombatAction{}, false
		}
	}

	return models.CombatAction{Kind: models.ActionUseItem, ItemIndex: realIdx, AllyTargetIndex: allyIdx}, true
}

// promptSwapAction lista las armas o armaduras disponibles en la mochila del party (según
// kind), deja elegir una, muestra la comparación de estadísticas y arma la acción de
// equiparla.
func promptSwapAction(party *models.Party, member *models.Character, kind models.CombatActionKind) (models.CombatAction, bool) {
	bag := party.Bag()
	candidates := make([]int, 0)

	var (
		header  string
		empty   string
		prompt  string
		matches func(models.Item) bool
	)
	if kind == models.ActionSwapWeapon {
		header, empty, prompt = "--- ARMAS DISPONIBLES EN LA MOCHILA DEL PARTY ---", "🚫 No hay otras armas en la mochila del party.", "Selecciona arma a equipar: "
		matches = models.Item.IsWeapon
	} else {
		header, empty, prompt = "--- ARMADURAS DISPONIBLES EN LA MOCHILA DEL PARTY ---", "🚫 No hay otras armaduras en la mochila del party.", "Selecciona armadura a equipar: "
		matches = models.Item.IsArmor
	}

	fmt.Println("\n" + header)
	count := 1
	for idx, item := range bag {
		if matches(item) {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			candidates = append(candidates, idx)
			count++
		}
	}

	if len(candidates) == 0 {
		fmt.Println(empty)
		return models.CombatAction{}, false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print(prompt)

	var choice int
	fmt.Scan(&choice)
	if choice < 1 || choice > len(candidates) {
		return models.CombatAction{}, false
	}
	realIdx := candidates[choice-1]
	printEquipmentComparison(member, bag[realIdx])

	return models.CombatAction{Kind: kind, ItemIndex: realIdx}, true
}
