package game

import (
	"fmt"
	"math"
	"math/rand"
	"rpg-project/models"
)

// StartCombat ejecuta el loop de combate por turnos entre el héroe y uno o varios
// enemigos (oleada). Los jefes siempre llegan como un slice de un solo elemento.
func StartCombat(player *models.Character, enemies []*models.Enemy) bool {
	fmt.Println("\n=======================================================")
	if len(enemies) == 1 {
		fmt.Println("⚔️  ¡UN ENEMIGO APARECE!  ⚔️")
	} else {
		fmt.Printf("⚔️  ¡UNA OLEADA DE %d ENEMIGOS APARECE!  ⚔️\n", len(enemies))
	}
	for _, e := range enemies {
		fmt.Printf("¡Te enfrentas a: %s!\n", e.StatusString())
	}
	fmt.Println("=======================================================")

	// Presentación del combate con barras de vida visuales (polimorfismo - Semana 6)
	fmt.Println("\n--- ESTADO INICIAL ---")
	models.PrintCombatStatus(player)
	printEnemyGroup(enemies)
	fmt.Println("-------------------------------------------------------")
	turn := 1

	for player.IsAlive() && anyAlive(enemies) {
		fmt.Printf("\n--- TURNO %d ---\n", turn)

		// Fase de efectos de estado del jugador: se captura el aturdimiento ANTES
		// de reducir la duración, para que un Stun aplicado el turno anterior sí
		// bloquee esta acción (y quede expirado para el turno siguiente).
		playerStunned := player.HasStatus(models.StatusStun)
		for _, msg := range player.TickStatusEffects() {
			fmt.Println(" ", msg)
		}
		if !player.IsAlive() {
			fmt.Println("\n💀 ¡HAS SIDO DERROTADO EN COMBATE!")
			return false
		}

		// Mostrar barras de vida usando la función polimórfica (Semana 6 — Combatant)
		models.PrintCombatStatus(player)
		printEnemyGroup(enemies)
		fmt.Printf("🦵 Maná: %d/%d\n", player.MP(), player.MaxMP())
		fmt.Println("-------------------------------------------------------")

		turnExecuted := false

		if playerStunned {
			fmt.Println("😵 ¡Estás aturdido y no puedes actuar este turno!")
			turnExecuted = true
		} else {
			fmt.Println("1. ⚔️  Atacar con Arma")
			fmt.Println("2. 🔮 Lanzar Hechizo")
			fmt.Println("3. 🧪 Usar Consumible de Mochila")
			fmt.Println("4. 🗡️  Cambiar Arma Equipada")
			fmt.Println("5. 🛡️  Cambiar Armadura Equipada")
			fmt.Println("6. 🏃 Huir del Combate")
			fmt.Println("-------------------------------------------------------")
			fmt.Print("¿Qué acción deseas tomar?: ")

			var choice int
			_, err := fmt.Scan(&choice)
			if err != nil {
				choice = 1 // Por defecto atacar si ingresa algo inválido
			}

			switch choice {
			case 1:
				// ACCIÓN 1: ATACAR CON ARMA
				turnExecuted = executePhysicalAttack(player, enemies)

			case 2:
				// ACCIÓN 2: LANZAR HECHIZO
				turnExecuted = executeSpellAttack(player, enemies)

			case 3:
				// ACCIÓN 3: USAR CONSUMIBLE
				turnExecuted = executeUseItem(player)

			case 4:
				// ACCIÓN 4: CAMBIAR ARMA
				turnExecuted = executeSwapWeapon(player)

			case 5:
				// ACCIÓN 5: CAMBIAR ARMADURA
				turnExecuted = executeSwapArmor(player)

			case 6:
				// ACCIÓN 6: HUIR — probabilidad base 40%, mejorable con el talento "Pies Ligeros"
				fleeChance := math.Min(0.40+float64(player.FleetFootedPercent())/100.0, 0.95)
				if rand.Float64() < fleeChance {
					fmt.Println("🏃💨 ¡Lograste huir del combate exitosamente!")
					return false
				}
				fmt.Println("❌ ¡Intentaste huir pero el enemigo te bloqueó el paso!")
				turnExecuted = true
			}
		}

		if !turnExecuted {
			continue // No cuenta el turno si canceló un menú
		}

		// Verificar si todos los enemigos fueron derrotados
		if !anyAlive(enemies) {
			reportVictory(player, enemies)
			return true
		}

		// TURNOS DE LOS ENEMIGOS: cada enemigo vivo actúa en secuencia (sin goroutines
		// — la resolución concurrente de oleadas queda reservada para la Semana 7).
		for _, e := range enemies {
			if !e.IsAlive() || !player.IsAlive() {
				continue
			}

			enemyStunned := e.HasStatus(models.StatusStun)
			for _, msg := range e.TickStatusEffects() {
				fmt.Println(" ", msg)
			}
			if !e.IsAlive() {
				continue // un efecto de daño por turno lo derrotó antes de actuar
			}
			if enemyStunned {
				fmt.Printf("😵 ¡%s está aturdido y no puede actuar!\n", e.Name())
				continue
			}

			enemyTurn(e, player)
		}

		// Verificar si el jugador fue derrotado
		if !player.IsAlive() {
			fmt.Println("\n💀 ¡HAS SIDO DERROTADO EN COMBATE!")
			return false
		}

		turn++
	}

	return player.IsAlive()
}

// printEnemyGroup muestra el estado de todos los enemigos vivos del encuentro
func printEnemyGroup(enemies []*models.Enemy) {
	for _, e := range enemies {
		if e.IsAlive() {
			models.PrintCombatStatus(e)
		}
	}
}

func aliveEnemies(enemies []*models.Enemy) []*models.Enemy {
	alive := make([]*models.Enemy, 0, len(enemies))
	for _, e := range enemies {
		if e.IsAlive() {
			alive = append(alive, e)
		}
	}
	return alive
}

func anyAlive(enemies []*models.Enemy) bool {
	return len(aliveEnemies(enemies)) > 0
}

// selectTarget elige el objetivo de un ataque: si solo queda un enemigo vivo lo
// retorna directo (mismo flujo que un combate 1v1 de siempre); si hay varios, pregunta.
func selectTarget(enemies []*models.Enemy) *models.Enemy {
	alive := aliveEnemies(enemies)
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	fmt.Println("\n--- ELIGE OBJETIVO ---")
	for idx, e := range alive {
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", idx+1, e.Name(), e.HP(), e.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(alive) {
		return nil
	}
	return alive[choice-1]
}

// checkBossEnrage activa la fase de furia de un jefe la primera vez que su HP cae
// al 50% o menos.
func checkBossEnrage(enemy *models.Enemy) {
	if enemy.IsBoss() && enemy.IsAlive() && !enemy.IsEnraged() && enemy.HP() <= enemy.MaxHP()/2 {
		enemy.Enrage()
		fmt.Printf("\n🔥🔥 ¡%s entra en FURIA! Su ataque aumenta drásticamente. 🔥🔥\n", enemy.Name())
	}
}

// reportVictory suma el oro y la XP de todos los enemigos derrotados en la oleada
func reportVictory(player *models.Character, enemies []*models.Enemy) {
	fmt.Println("\n=======================================================")
	fmt.Println("🎉 ¡VICTORIA! Has derrotado a todos los enemigos.")

	totalGold, totalXP := 0, 0
	questMessages := make([]string, 0)
	for _, e := range enemies {
		fmt.Printf(" - %s: +%d Oro | +%d XP\n", e.Name(), e.GoldReward(), e.XPReward())
		totalGold += e.GoldReward()
		totalXP += e.XPReward()
		questMessages = append(questMessages, player.UpdateQuestsOnKill(e.Name())...)
	}
	fmt.Printf("💰 Recompensa total: +%d Oro | ⭐ XP total: +%d\n", totalGold, totalXP)
	for _, msg := range questMessages {
		fmt.Println(msg)
	}
	fmt.Println("=======================================================")

	player.AddGold(totalGold)
	leveledUp := player.GainXP(totalXP)
	if leveledUp {
		fmt.Printf("🌟 ¡NIVEL ALCANZADO! Ahora eres Nivel %d.\n", player.Level())
		fmt.Println("✨ Tu Vida y Maná máximos han aumentado.")
	}

	// Una victoria grande puede otorgar varios niveles (GainXP ya no se detiene en
	// el primero), así que se piden todos los talentos pendientes que correspondan.
	for player.PendingTalentPoints() > 0 {
		PromptTalentChoice(player)
	}
}

// executePhysicalAttack ejecuta el ataque físico del héroe usando ApplyDamage polimórfico
func executePhysicalAttack(player *models.Character, enemies []*models.Enemy) bool {
	target := selectTarget(enemies)
	if target == nil {
		return false
	}

	weapon := player.Weapon()
	weaponElement := models.ElementNone
	if weapon != nil {
		weaponElement = weapon.Element()
	}

	// Factor de variabilidad aleatoria (+- 15%)
	variance := 0.85 + (rand.Float64() * 0.30)
	attackPower := int(float64(player.EffectivePhysicalAttack()) * variance)

	// ApplyDamage es una función polimórfica: recibe Combatant, no *Enemy (Semana 6).
	// Un ataque con arma siempre es daño Físico, así que golpea la Defensa Física.
	finalDamage, elemMsg := models.ApplyDamage(weaponElement, attackPower, target, models.MoveKindPhysical)

	fmt.Printf("\n⚔️ Atacas a %s causando %d puntos de daño físico.\n", target.Name(), finalDamage)
	if elemMsg != "" {
		fmt.Println("  ", elemMsg)
	}

	// Efectos Especiales del Arma
	if weapon != nil && weapon.HasEffect() {
		applyWeaponEffect(player, target, weapon, finalDamage)
	}

	// Talento "Sed de Sangre": robavida permanente, independiente y acumulable
	// con el Lifesteal de arma.
	if bloodthirst := player.BloodthirstPercent(); bloodthirst > 0 {
		healAmount := (finalDamage * bloodthirst) / 100
		if healAmount > 0 {
			player.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Sed de Sangre! Robaste %d de vida adicional.\n", healAmount)
		}
	}

	checkBossEnrage(target)

	return true
}

// applyWeaponEffect aplica debuffs temporales, lifesteal o drain MP según el tipo de arma
func applyWeaponEffect(player *models.Character, enemy *models.Enemy, weapon *models.Item, damageDealt int) {
	switch weapon.EffectType() {
	case models.EffectDebuffDefense:
		enemy.AddStatusEffect(models.NewStatusEffect("Fractura", models.StatusDebuffPhysicalDefense, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" 🛡️ ¡Efecto de [%s]! %s sufre [Fractura] (-%d Defensa Física durante 3 turnos).\n",
			weapon.Name(), enemy.Name(), weapon.EffectValue())

	case models.EffectDebuffAttack:
		enemy.AddStatusEffect(models.NewStatusEffect("Debilidad", models.StatusDebuffPhysicalAttack, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" ⚔️ ¡Efecto de [%s]! %s sufre [Debilidad] (-%d Ataque Físico durante 3 turnos).\n",
			weapon.Name(), enemy.Name(), weapon.EffectValue())

	case models.EffectLifesteal:
		healAmount := (damageDealt * weapon.EffectValue()) / 100
		if healAmount > 0 {
			player.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Efecto Vampírico de [%s]! Robaste %d de vida.\n", weapon.Name(), healAmount)
		}

	case models.EffectDrainMP:
		player.RestoreMP(weapon.EffectValue())
		fmt.Printf(" 🌀 ¡Efecto Drenador de [%s]! Recuperaste %d puntos de Maná.\n", weapon.Name(), weapon.EffectValue())
	}
}

// executeSpellAttack permite seleccionar y lanzar un hechizo
func executeSpellAttack(player *models.Character, enemies []*models.Enemy) bool {
	spells := player.Spells()
	if len(spells) == 0 {
		fmt.Println("🚫 No conoces ningún hechizo.")
		return false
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
		return false
	}

	selectedSpell := spells[choice-1]

	// Validar costo de Maná (Manejo de Errores - Semana 5)
	err := player.SpendMP(selectedSpell.MPCost())
	if err != nil {
		fmt.Printf("❌ %s\n", err)
		return false
	}

	switch selectedSpell.SpellType() {
	case "Damage":
		target := selectTarget(enemies)
		if target == nil {
			player.RestoreMP(selectedSpell.MPCost()) // se cancela el hechizo, se devuelve el maná
			return false
		}

		attackPower := player.EffectiveMagicAttack() + selectedSpell.Power()

		// ApplyDamage polimórfico: el hechizo ataca al Combatant enemigo (Semana 6).
		// Un hechizo siempre es daño Mágico, así que golpea la Defensa Mágica.
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

		fmt.Printf("🔮 ¡Lanzas %s! Infliges %d puntos de daño mágico a %s.\n", selectedSpell.Name(), finalDamage, target.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		checkBossEnrage(target)

	case "Heal":
		healAmount := selectedSpell.Power() + player.EffectiveMagicAttack()
		player.Heal(healAmount)
		fmt.Printf("✨ ¡Lanzas %s y restauras %d puntos de Vida!\n", selectedSpell.Name(), healAmount)

	case "Buff":
		player.AddStatusEffect(models.NewStatusEffect("Furia de Batalla", models.StatusBuffPhysicalAttack, models.ElementNone, selectedSpell.Power(), 3))
		fmt.Printf("💪 ¡Lanzas %s! Ganas [Furia de Batalla] (+%d Ataque Físico durante 3 turnos).\n", selectedSpell.Name(), selectedSpell.Power())
	}

	return true
}

// executeUseItem usa una poción desde el menú de combate
func executeUseItem(player *models.Character) bool {
	bag := player.Bag()
	consumables := make([]int, 0) // Guardar índices originales

	fmt.Println("\n--- CONSUMIBLES EN MOCHILA ---")
	count := 1
	for idx, item := range bag {
		if item.IsConsumable() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			consumables = append(consumables, idx)
			count++
		}
	}

	if len(consumables) == 0 {
		fmt.Println("🚫 No tienes consumibles disponibles en la mochila.")
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona consumible a usar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(consumables) {
		return false
	}

	realIdx := consumables[choice-1]
	item, err := player.RemoveFromBag(realIdx)
	if err == nil {
		fmt.Println(" ", item.Use(player))
		return true
	}

	return false
}

// executeSwapWeapon cambia el arma en pleno combate
func executeSwapWeapon(player *models.Character) bool {
	bag := player.Bag()
	weapons := make([]int, 0)

	fmt.Println("\n--- ARMAS DISPONIBLES EN MOCHILA ---")
	count := 1
	for idx, item := range bag {
		if item.IsWeapon() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			weapons = append(weapons, idx)
			count++
		}
	}

	if len(weapons) == 0 {
		fmt.Println("🚫 No tienes otras armas en tu mochila.")
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona arma a equipar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(weapons) {
		return false
	}

	realIdx := weapons[choice-1]
	item, err := player.RemoveFromBag(realIdx)
	if err == nil {
		errEquip := player.EquipWeapon(&item)
		if errEquip != nil {
			fmt.Println("❌ Error:", errEquip)
			player.AddToBag(item)
			return false
		}
		fmt.Printf("🗡️ ¡Cambiaste tu equipamiento! Ahora blanches: %s\n", item.Name())
		return true
	}

	return false
}

// executeSwapArmor cambia la armadura en pleno combate
func executeSwapArmor(player *models.Character) bool {
	bag := player.Bag()
	armors := make([]int, 0)

	fmt.Println("\n--- ARMADURAS DISPONIBLES EN MOCHILA ---")
	count := 1
	for idx, item := range bag {
		if item.IsArmor() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			armors = append(armors, idx)
			count++
		}
	}

	if len(armors) == 0 {
		fmt.Println("🚫 No tienes otras armaduras en tu mochila.")
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona armadura a equipar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(armors) {
		return false
	}

	realIdx := armors[choice-1]
	item, err := player.RemoveFromBag(realIdx)
	if err == nil {
		errEquip := player.EquipArmor(&item)
		if errEquip != nil {
			fmt.Println("❌ Error:", errEquip)
			player.AddToBag(item)
			return false
		}
		fmt.Printf("🛡️ ¡Cambiaste tu armadura! Ahora vistes: %s\n", item.Name())
		return true
	}

	return false
}

// enemyTurn ejecuta el turno de IA de un enemigo: elige uno de sus movimientos (ataque
// físico, ataque mágico elemental, auto-buff o debuff al jugador) según su peso relativo.
// A diferencia del resto del motor de combate, aquí se usa *models.Enemy concreto en vez
// de models.Combatant: elegir un movimiento es una capacidad específica de la IA enemiga
// que no tiene sentido pedirle al jugador (él elige sus acciones desde el menú). El resto
// de funciones polimórficas (ApplyDamage, PrintCombatStatus) siguen operando sobre Combatant.
func enemyTurn(attacker *models.Enemy, defender models.Combatant) {
	move := attacker.ChooseMove()
	fmt.Printf("\n👾 %s usa [%s]...\n", attacker.Name(), move.Name())

	switch move.Kind() {
	case models.MoveKindPhysical:
		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.PhysicalAttack()) * variance)
		finalDamage, elemMsg := models.ApplyDamage(attacker.Element(), attackPower, defender, models.MoveKindPhysical)
		fmt.Printf("💥 %s te inflige %d puntos de daño físico.\n", attacker.Name(), finalDamage)
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case models.MoveKindMagic:
		attackPower := attacker.MagicAttack() + move.Power()
		finalDamage, elemMsg := models.ApplyDamage(move.Element(), attackPower, defender, models.MoveKindMagic)
		fmt.Printf("💥 %s te inflige %d puntos de daño mágico.\n", attacker.Name(), finalDamage)
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case models.MoveKindBuff:
		attacker.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("✨ ¡%s se refuerza con [%s]!\n", attacker.Name(), move.Name())

	case models.MoveKindDebuff:
		defender.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("☠️ ¡%s te aflige con [%s]!\n", attacker.Name(), move.Name())
	}
}
