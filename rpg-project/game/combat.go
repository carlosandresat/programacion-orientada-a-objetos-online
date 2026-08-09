package game

import (
	"fmt"
	"math/rand"
	"rpg-project/models"
)

// StartCombat ejecuta el loop de combate por turnos entre el héroe y un enemigo
func StartCombat(player *models.Character, enemy *models.Enemy) bool {
	fmt.Println("\n=======================================================")
	fmt.Printf("⚔️  ¡UN ENEMIGO APARECE!  ⚔️\n")
	fmt.Printf("¡Te enfrentas a: %s!\n", enemy.StatusString())
	fmt.Println("=======================================================")

	// Presentación del combate con barras de vida visuales (polimorfismo - Semana 6)
	// PrintCombatStatus acepta cualquier Combatant: Character o Enemy
	fmt.Println("\n--- ESTADO INICIAL ---")
	models.PrintCombatStatus(player)
	models.PrintCombatStatus(enemy)
	fmt.Println("-------------------------------------------------------")
	turn := 1

	for player.IsAlive() && enemy.IsAlive() {
		fmt.Printf("\n--- TURNO %d ---\n", turn)
		
		// Mostrar barras de vida usando la función polimórfica (Semana 6 — Combatant)
		models.PrintCombatStatus(player)
		models.PrintCombatStatus(enemy)
		fmt.Printf("🦵 Maná: %d/%d\n", player.MP(), player.MaxMP())
		fmt.Println("-------------------------------------------------------")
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

		turnExecuted := false

		switch choice {
		case 1:
			// ACCIÓN 1: ATACAR CON ARMA
			turnExecuted = executePhysicalAttack(player, enemy)

		case 2:
			// ACCIÓN 2: LANZAR HECHIZO
			turnExecuted = executeSpellAttack(player, enemy)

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
			// ACCIÓN 6: HUIR
			if rand.Float64() < 0.40 {
				fmt.Println("🏃💨 ¡Lograste huir del combate exitosamente!")
				return false
			}
			fmt.Println("❌ ¡Intentaste huir pero el enemigo te bloqueó el paso!")
			turnExecuted = true
		}

		if !turnExecuted {
			continue // No cuenta el turno si canceló un menú
		}

		// Verificar si el enemigo fue derrotado
		if !enemy.IsAlive() {
			fmt.Println("\n=======================================================")
			fmt.Printf("🎉 ¡VICTORIA! Has derrotado a %s.\n", enemy.Name())
			fmt.Printf("💰 Recompensa: +%d Oro | ⭐ XP: +%d\n", enemy.GoldReward(), enemy.XPReward())
			fmt.Println("=======================================================")

			player.AddGold(enemy.GoldReward())
			leveledUp := player.GainXP(enemy.XPReward())
			if leveledUp {
				fmt.Printf("🌟 ¡NIVEL ALCANZADO! Ahora eres Nivel %d.\n", player.Level())
				fmt.Println("✨ Tus atributos máximos de Vida y Maná han aumentado.")
			}
			return true
		}

		// TURNO DEL ENEMIGO (Semana 6: pasa Combatants, no tipos concretos)
		enemyTurn(enemy, player)

		// Verificar si el jugador fue derrotado
		if !player.IsAlive() {
			fmt.Println("\n💀 ¡HAS SIDO DERROTADO EN COMBATE!")
			return false
		}

		turn++
	}

	return player.IsAlive()
}

// executePhysicalAttack ejecuta el ataque físico del héroe usando ApplyDamage polimórfico
func executePhysicalAttack(player *models.Character, enemy *models.Enemy) bool {
	weapon := player.Weapon()
	weaponElement := models.ElementNone
	if weapon != nil {
		weaponElement = weapon.Element()
	}

	// Factor de variabilidad aleatoria (+- 15%)
	variance := 0.85 + (rand.Float64() * 0.30)
	attackPower := int(float64(player.EffectiveAttack()) * variance)

	// ApplyDamage es una función polimórfica: recibe Combatant, no *Enemy (Semana 6)
	finalDamage, elemMsg := models.ApplyDamage(weaponElement, attackPower, enemy)

	fmt.Printf("\n⚔️ Atacas a %s causando %d puntos de daño físico.\n", enemy.Name(), finalDamage)
	if elemMsg != "" {
		fmt.Println("  ", elemMsg)
	}

	// Efectos Especiales del Arma
	if weapon != nil && weapon.HasEffect() {
		applyWeaponEffect(player, enemy, weapon, finalDamage)
	}

	return true
}

// applyWeaponEffect aplica debuffs, lifesteal o drain MP según el tipo de arma
func applyWeaponEffect(player *models.Character, enemy *models.Enemy, weapon *models.Item, damageDealt int) {
	switch weapon.EffectType() {
	case models.EffectDebuffDefense:
		enemy.AddStatusEffect(models.NewStatusEffect("Fractura", models.StatusDebuffDefense, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" 🛡️ ¡Efecto de [%s]! %s sufre [Fractura] (-%d Defensa durante 3 turnos).\n",
			weapon.Name(), enemy.Name(), weapon.EffectValue())

	case models.EffectDebuffAttack:
		enemy.AddStatusEffect(models.NewStatusEffect("Debilidad", models.StatusDebuffAttack, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" ⚔️ ¡Efecto de [%s]! %s sufre [Debilidad] (-%d Ataque durante 3 turnos).\n",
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
func executeSpellAttack(player *models.Character, enemy *models.Enemy) bool {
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
		magicBonus := player.MagicPowerBonus()
		attackPower := selectedSpell.Power() + magicBonus
		
		// ApplyDamage polimórfico: el hechizo ataca al Combatant enemigo (Semana 6)
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, enemy)
		
		fmt.Printf("🔮 ¡Lanzas %s! Infliges %d puntos de daño mágico a %s.\n", selectedSpell.Name(), finalDamage, enemy.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case "Heal":
		healAmount := selectedSpell.Power() + player.MagicPowerBonus()
		player.Heal(healAmount)
		fmt.Printf("✨ ¡Lanzas %s y restauras %d puntos de Vida!\n", selectedSpell.Name(), healAmount)

	case "Buff":
		player.AddStatusEffect(models.NewStatusEffect("Furia de Batalla", models.StatusBuffAttack, models.ElementNone, selectedSpell.Power(), 3))
		fmt.Printf("💪 ¡Lanzas %s! Ganas [Furia de Batalla] (+%d Ataque durante 3 turnos).\n", selectedSpell.Name(), selectedSpell.Power())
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
		attackPower := int(float64(attacker.Attack()) * variance)
		finalDamage, elemMsg := models.ApplyDamage(attacker.Element(), attackPower, defender)
		fmt.Printf("💥 %s te inflige %d puntos de daño físico.\n", attacker.Name(), finalDamage)
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case models.MoveKindMagic:
		attackPower := attacker.Attack() + move.Power()
		finalDamage, elemMsg := models.ApplyDamage(move.Element(), attackPower, defender)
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
