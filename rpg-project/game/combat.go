package game

import (
	"fmt"
	"math"
	"math/rand"
	"rpg-project/models"
	"sort"
)

// initiativeActor identifica a un combatiente dentro de la cola de iniciativa de una
// ronda: exactamente uno de los dos punteros es no-nil. Se necesita distinguir aliado de
// enemigo porque solo los aliados muestran un menú de acción — la IA enemiga actúa sola.
type initiativeActor struct {
	ally  *models.Character
	enemy *models.Enemy
}

func (a initiativeActor) combatant() models.Combatant {
	if a.ally != nil {
		return a.ally
	}
	return a.enemy
}

// StartCombat ejecuta el combate por turnos entre el party y uno o varios enemigos
// (oleada, o un único jefe). Ya no existe "turno del jugador → turno de los enemigos":
// al inicio de cada ronda se arma una cola de iniciativa con todos los combatientes vivos
// (aliados + enemigos) ordenada por Velocidad descendente, y se ejecuta en ese único orden
// — mezclando turnos de aliados y enemigos (Bloque 3). Retorna true si el party derrota a
// todos los enemigos.
func StartCombat(party *models.Party, enemies []*models.Enemy) bool {
	fmt.Println("\n=======================================================")
	if len(enemies) == 1 {
		fmt.Println("⚔️  ¡UN ENEMIGO APARECE!  ⚔️")
	} else {
		fmt.Printf("⚔️  ¡UNA OLEADA DE %d ENEMIGOS APARECE!  ⚔️\n", len(enemies))
	}
	for _, e := range enemies {
		fmt.Printf("¡Se enfrentan a: %s!\n", e.StatusString())
	}
	fmt.Println("=======================================================")

	fmt.Println("\n--- ESTADO INICIAL ---")
	printPartyGroup(party)
	printEnemyGroup(enemies)
	fmt.Println("-------------------------------------------------------")

	turn := 1

	for !party.IsWiped() && anyAlive(enemies) {
		fmt.Printf("\n--- RONDA %d ---\n", turn)

		order := buildInitiativeOrder(party, enemies)
		printInitiativeOrder(order)

		for _, actor := range order {
			c := actor.combatant()
			if !c.IsAlive() {
				continue // pudo haber caído antes en esta misma ronda
			}

			// El aturdimiento se captura ANTES de reducir la duración, para que un Stun
			// aplicado en un turno anterior sí bloquee esta acción (y quede expirado
			// para el turno siguiente).
			stunned := c.HasStatus(models.StatusStun)
			for _, msg := range c.TickStatusEffects() {
				fmt.Println(" ", msg)
			}
			if !c.IsAlive() {
				fmt.Printf(" 💀 ¡%s cae por un efecto de estado antes de poder actuar!\n", c.Name())
				continue
			}
			if stunned {
				fmt.Printf("😵 ¡%s está aturdido y no puede actuar este turno!\n", c.Name())
				continue
			}

			if actor.ally != nil {
				fled := runAllyTurn(actor.ally, party, enemies)
				if fled {
					fmt.Println("\n🏃💨 ¡El party logra huir del combate!")
					return false
				}
			} else {
				target := selectEnemyTarget(party)
				if target != nil {
					enemyTurn(actor.enemy, target)
				}
			}

			// Verificar victoria/derrota inmediatamente tras cada acción, antes de que
			// el resto de la cola de iniciativa siga actuando.
			if !anyAlive(enemies) {
				reportVictory(party, enemies)
				return true
			}
			if party.IsWiped() {
				fmt.Println("\n💀 ¡TODO EL PARTY HA CAÍDO EN COMBATE!")
				return false
			}
		}

		turn++
	}

	return false
}

// buildInitiativeOrder arma la cola de turnos de la ronda: todos los combatientes vivos
// (aliados y enemigos mezclados) ordenados por Velocidad descendente. El desempate es
// aleatorio — se baraja la lista antes de ordenar, así los empates de Velocidad no
// dependen siempre de la posición original.
func buildInitiativeOrder(party *models.Party, enemies []*models.Enemy) []initiativeActor {
	actors := make([]initiativeActor, 0, len(party.Members())+len(enemies))
	for _, m := range party.AliveMembers() {
		actors = append(actors, initiativeActor{ally: m})
	}
	for _, e := range enemies {
		if e.IsAlive() {
			actors = append(actors, initiativeActor{enemy: e})
		}
	}

	rand.Shuffle(len(actors), func(i, j int) { actors[i], actors[j] = actors[j], actors[i] })
	sort.SliceStable(actors, func(i, j int) bool {
		return actors[i].combatant().Speed() > actors[j].combatant().Speed()
	})

	return actors
}

// printInitiativeOrder muestra el orden de turnos calculado para la ronda, para que quede
// claro que la Velocidad es quien decide quién actúa primero (Bloque 3).
func printInitiativeOrder(order []initiativeActor) {
	fmt.Print("🎲 Orden de turnos: ")
	for idx, actor := range order {
		if idx > 0 {
			fmt.Print(" → ")
		}
		fmt.Printf("%s (Vel %d)", actor.combatant().Name(), actor.combatant().Speed())
	}
	fmt.Println()
}

// printPartyGroup muestra el estado de todos los miembros vivos del party
func printPartyGroup(party *models.Party) {
	for _, m := range party.Members() {
		if m.IsAlive() {
			models.PrintCombatStatus(m)
		}
	}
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

// selectTarget elige el objetivo enemigo de un ataque: si solo queda un enemigo vivo lo
// retorna directo; si hay varios, pregunta.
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

// selectAllyTarget pide elegir a un aliado vivo como objetivo (por ejemplo, sobre quién
// usar un consumible). Si solo queda uno con vida, lo retorna directo sin preguntar.
func selectAllyTarget(party *models.Party) *models.Character {
	alive := party.AliveMembers()
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	fmt.Println("\n--- ELIGE ALIADO OBJETIVO ---")
	for idx, m := range alive {
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", idx+1, m.Name(), m.HP(), m.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(alive) {
		return nil
	}
	return alive[choice-1]
}

// selectEnemyTarget elige a qué miembro del party ataca un enemigo: aleatorio ponderado,
// prefiriendo (sin ser 100% determinista) rematar a quien tenga menos HP porcentual.
func selectEnemyTarget(party *models.Party) *models.Character {
	alive := party.AliveMembers()
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	weights := make([]int, len(alive))
	total := 0
	for i, m := range alive {
		hpPercent := (m.HP() * 100) / m.MaxHP()
		weight := 110 - hpPercent // cuanto más bajo el HP%, más peso; mínimo 10
		if weight < 10 {
			weight = 10
		}
		weights[i] = weight
		total += weight
	}

	roll := rand.Intn(total)
	cumulative := 0
	for i, w := range weights {
		cumulative += w
		if roll < cumulative {
			return alive[i]
		}
	}
	return alive[len(alive)-1] // fallback de seguridad, no debería alcanzarse
}

// checkBossEnrage activa la fase de furia de un jefe la primera vez que su HP cae
// al 50% o menos.
func checkBossEnrage(enemy *models.Enemy) {
	if enemy.IsBoss() && enemy.IsAlive() && !enemy.IsEnraged() && enemy.HP() <= enemy.MaxHP()/2 {
		enemy.Enrage()
		fmt.Printf("\n🔥🔥 ¡%s entra en FURIA! Su ataque aumenta drásticamente. 🔥🔥\n", enemy.Name())
	}
}

// reportVictory reparte el oro y la XP de todos los enemigos derrotados en la oleada
// entre el party. El oro va completo al fondo común; la XP se reparte en partes iguales
// entre los miembros y luego se multiplica por el bono de party pequeño (Decisiones de
// diseño, Bloque 3): un party de 4 divide el mismo botín entre más personajes y no recibe
// bono, mientras que ir solo concentra todo el riesgo en un único personaje y lo compensa
// con hasta +50% de esa XP ya repartida.
func reportVictory(party *models.Party, enemies []*models.Enemy) {
	fmt.Println("\n=======================================================")
	fmt.Println("🎉 ¡VICTORIA! El party ha derrotado a todos los enemigos.")

	totalGold, totalXP := 0, 0
	for _, e := range enemies {
		fmt.Printf(" - %s: +%d Oro | +%d XP\n", e.Name(), e.GoldReward(), e.XPReward())
		totalGold += e.GoldReward()
		totalXP += e.XPReward()
	}

	members := party.Members()
	bonusMultiplier := party.XPBonusMultiplier()
	xpPerMember := 0
	if len(members) > 0 {
		xpPerMember = int(float64(totalXP) / float64(len(members)) * bonusMultiplier)
	}

	fmt.Printf("💰 Recompensa total: +%d Oro al fondo del party\n", totalGold)
	fmt.Printf("⭐ +%d XP por miembro (bono x%.2f por tamaño de party)\n", xpPerMember, bonusMultiplier)

	questMessages := make([]string, 0)
	for _, e := range enemies {
		for _, member := range members {
			questMessages = append(questMessages, member.UpdateQuestsOnKill(e.Name())...)
		}
	}
	for _, msg := range questMessages {
		fmt.Println(msg)
	}
	fmt.Println("=======================================================")

	party.AddGold(totalGold)

	for _, member := range members {
		leveledUp := member.GainXP(xpPerMember)
		if leveledUp {
			fmt.Printf("🌟 ¡%s alcanzó el NIVEL %d!\n", member.Name(), member.Level())
			fmt.Println("✨ Su Vida y Maná máximos han aumentado.")
		}
		// Una victoria grande puede otorgar varios niveles de una vez (GainXP no se
		// detiene en el primero), así que se piden todos los talentos pendientes.
		for member.PendingTalentPoints() > 0 {
			PromptTalentChoice(member)
		}
	}
}

// runAllyTurn muestra el menú de acción del personaje al que le toca actuar y ejecuta la
// elección. Si el jugador cancela un submenú, se vuelve a mostrar el menú principal del
// mismo personaje — el turno no avanza hasta que se ejecute una acción real. Retorna true
// si el party logró huir (lo que termina el combate para todos de inmediato).
func runAllyTurn(ally *models.Character, party *models.Party, enemies []*models.Enemy) bool {
	for {
		fmt.Printf("\n👤 --- Turno de %s (%s, Nivel %d) ---\n", ally.Name(), ally.Class(), ally.Level())
		models.PrintCombatStatus(ally)
		fmt.Printf("🦵 Maná: %d/%d | 💰 Oro del party: %d\n", ally.MP(), ally.MaxMP(), party.Gold())
		fmt.Println("1. ⚔️  Atacar con Arma")
		fmt.Println("2. 🔮 Lanzar Hechizo")
		fmt.Println("3. 🧪 Usar Consumible de la Mochila del Party")
		fmt.Println("4. 🗡️  Cambiar Arma Equipada")
		fmt.Println("5. 🛡️  Cambiar Armadura Equipada")
		fmt.Println("6. 🏃 Huir del Combate (todo el party)")
		fmt.Println("-------------------------------------------------------")
		fmt.Print("¿Qué acción deseas tomar?: ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil {
			choice = 1 // Por defecto atacar si ingresa algo inválido
		}

		var executed bool
		switch choice {
		case 1:
			executed = executePhysicalAttack(ally, enemies)
		case 2:
			executed = executeSpellAttack(ally, enemies)
		case 3:
			executed = executeUseItem(party)
		case 4:
			executed = executeSwapWeapon(ally, party)
		case 5:
			executed = executeSwapArmor(ally, party)
		case 6:
			// Huir — probabilidad base 40%, mejorable con el talento "Pies Ligeros" de
			// quien intenta la fuga.
			fleeChance := math.Min(0.40+float64(ally.FleetFootedPercent())/100.0, 0.95)
			if rand.Float64() < fleeChance {
				fmt.Println("🏃💨 ¡Lograste abrir un camino para huir!")
				return true
			}
			fmt.Println("❌ ¡Intentaste huir pero el enemigo les bloqueó el paso!")
			executed = true
		}

		if executed {
			return false
		}
		// Elección inválida o submenú cancelado: se repite el turno del mismo personaje.
	}
}

// executePhysicalAttack ejecuta el ataque físico de un aliado usando ApplyDamage polimórfico
func executePhysicalAttack(attacker *models.Character, enemies []*models.Enemy) bool {
	target := selectTarget(enemies)
	if target == nil {
		return false
	}

	weapon := attacker.Weapon()
	weaponElement := models.ElementNone
	if weapon != nil {
		weaponElement = weapon.Element()
	}

	// Factor de variabilidad aleatoria (+- 15%)
	variance := 0.85 + (rand.Float64() * 0.30)
	attackPower := int(float64(attacker.EffectivePhysicalAttack()) * variance)

	// ApplyDamage es una función polimórfica: recibe Combatant, no *Enemy (Semana 6).
	// Un ataque con arma siempre es daño Físico, así que golpea la Defensa Física.
	finalDamage, elemMsg := models.ApplyDamage(weaponElement, attackPower, target, models.MoveKindPhysical)

	fmt.Printf("\n⚔️ %s ataca a %s causando %d puntos de daño físico.\n", attacker.Name(), target.Name(), finalDamage)
	if elemMsg != "" {
		fmt.Println("  ", elemMsg)
	}

	// Efectos Especiales del Arma
	if weapon != nil && weapon.HasEffect() {
		applyWeaponEffect(attacker, target, weapon, finalDamage)
	}

	// Talento "Sed de Sangre": robavida permanente, independiente y acumulable
	// con el Lifesteal de arma.
	if bloodthirst := attacker.BloodthirstPercent(); bloodthirst > 0 {
		healAmount := (finalDamage * bloodthirst) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Sed de Sangre! %s robó %d de vida adicional.\n", attacker.Name(), healAmount)
		}
	}

	checkBossEnrage(target)

	return true
}

// applyWeaponEffect aplica debuffs temporales, lifesteal o drain MP según el tipo de arma
func applyWeaponEffect(attacker *models.Character, enemy *models.Enemy, weapon *models.Item, damageDealt int) {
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
			attacker.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Efecto Vampírico de [%s]! %s robó %d de vida.\n", weapon.Name(), attacker.Name(), healAmount)
		}

	case models.EffectDrainMP:
		attacker.RestoreMP(weapon.EffectValue())
		fmt.Printf(" 🌀 ¡Efecto Drenador de [%s]! %s recuperó %d puntos de Maná.\n", weapon.Name(), attacker.Name(), weapon.EffectValue())
	}
}

// executeSpellAttack permite seleccionar y lanzar un hechizo
func executeSpellAttack(attacker *models.Character, enemies []*models.Enemy) bool {
	spells := attacker.Spells()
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
	err := attacker.SpendMP(selectedSpell.MPCost())
	if err != nil {
		fmt.Printf("❌ %s\n", err)
		return false
	}

	switch selectedSpell.SpellType() {
	case models.SpellDamage:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost()) // se cancela el hechizo, se devuelve el maná
			return false
		}

		attackPower := attacker.EffectiveMagicAttack() + selectedSpell.Power()

		// ApplyDamage polimórfico: el hechizo ataca al Combatant enemigo (Semana 6).
		// Un hechizo siempre es daño Mágico, así que golpea la Defensa Mágica.
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

		fmt.Printf("🔮 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		checkBossEnrage(target)

	case models.SpellDrain:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false
		}

		attackPower := attacker.EffectiveMagicAttack() + selectedSpell.Power()
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

		fmt.Printf("🩸 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

		healAmount := (finalDamage * selectedSpell.DrainPercent()) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			fmt.Printf("   🩸 ¡%s absorbe %d puntos de Vida del golpe!\n", attacker.Name(), healAmount)
		}
		checkBossEnrage(target)

	case models.SpellHeal:
		healAmount := selectedSpell.Power() + attacker.EffectiveMagicAttack()
		attacker.Heal(healAmount)
		fmt.Printf("✨ ¡%s lanza %s y restaura %d puntos de Vida!\n", attacker.Name(), selectedSpell.Name(), healAmount)

	case models.SpellBuff:
		attacker.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), selectedSpell.StatusKind(), selectedSpell.Element(), selectedSpell.Power(), selectedSpell.Duration()))
		fmt.Printf("💪 ¡%s lanza %s! Gana un efecto (+%d) durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), selectedSpell.Power(), selectedSpell.Duration())

	case models.SpellDebuff:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false
		}
		target.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), selectedSpell.StatusKind(), selectedSpell.Element(), selectedSpell.Power(), selectedSpell.Duration()))
		fmt.Printf("☠️ ¡%s lanza %s sobre %s! Sufre un efecto (-%d) durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), target.Name(), selectedSpell.Power(), selectedSpell.Duration())

	case models.SpellDoT:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false
		}
		target.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), models.StatusDamageOverTime, selectedSpell.Element(), selectedSpell.Power(), selectedSpell.Duration()))
		fmt.Printf("🔥 ¡%s lanza %s sobre %s! Sufrirá %d de daño por turno durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), target.Name(), selectedSpell.Power(), selectedSpell.Duration())
	}

	return true
}

// executeUseItem usa un consumible de la mochila compartida del party, eligiendo sobre
// qué aliado se aplica su efecto.
func executeUseItem(party *models.Party) bool {
	bag := party.Bag()
	consumables := make([]int, 0) // Guardar índices originales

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
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona consumible a usar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(consumables) {
		return false
	}

	target := selectAllyTarget(party)
	if target == nil {
		return false
	}

	realIdx := consumables[choice-1]
	item, err := party.RemoveFromBag(realIdx)
	if err == nil {
		fmt.Println(" ", item.Use(target))
		return true
	}

	return false
}

// executeSwapWeapon cambia el arma equipada de un aliado, tomándola de la mochila del party
func executeSwapWeapon(attacker *models.Character, party *models.Party) bool {
	bag := party.Bag()
	weapons := make([]int, 0)

	fmt.Println("\n--- ARMAS DISPONIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsWeapon() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			weapons = append(weapons, idx)
			count++
		}
	}

	if len(weapons) == 0 {
		fmt.Println("🚫 No hay otras armas en la mochila del party.")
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
	item, err := party.RemoveFromBag(realIdx)
	if err != nil {
		return false
	}

	displaced, errEquip := attacker.EquipWeapon(&item)
	if errEquip != nil {
		fmt.Println("❌ Error:", errEquip)
		party.AddToBag(item)
		return false
	}
	if displaced != nil {
		party.AddToBag(*displaced)
	}
	fmt.Printf("🗡️ ¡%s cambia de equipamiento! Ahora blande: %s\n", attacker.Name(), item.Name())
	return true
}

// executeSwapArmor cambia la armadura equipada de un aliado, tomándola de la mochila del party
func executeSwapArmor(attacker *models.Character, party *models.Party) bool {
	bag := party.Bag()
	armors := make([]int, 0)

	fmt.Println("\n--- ARMADURAS DISPONIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsArmor() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			armors = append(armors, idx)
			count++
		}
	}

	if len(armors) == 0 {
		fmt.Println("🚫 No hay otras armaduras en la mochila del party.")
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
	item, err := party.RemoveFromBag(realIdx)
	if err != nil {
		return false
	}

	displaced, errEquip := attacker.EquipArmor(&item)
	if errEquip != nil {
		fmt.Println("❌ Error:", errEquip)
		party.AddToBag(item)
		return false
	}
	if displaced != nil {
		party.AddToBag(*displaced)
	}
	fmt.Printf("🛡️ ¡%s cambia de armadura! Ahora viste: %s\n", attacker.Name(), item.Name())
	return true
}

// enemyTurn ejecuta el turno de IA de un enemigo: elige uno de sus movimientos (ataque
// físico, ataque mágico elemental, auto-buff o debuff al objetivo) según su peso relativo.
// A diferencia del resto del motor de combate, aquí se usa *models.Enemy concreto en vez
// de models.Combatant: elegir un movimiento es una capacidad específica de la IA enemiga
// que no tiene sentido pedirle a un aliado (ellos eligen su acción desde el menú). El resto
// de funciones polimórficas (ApplyDamage, PrintCombatStatus) siguen operando sobre Combatant.
func enemyTurn(attacker *models.Enemy, defender models.Combatant) {
	move := attacker.ChooseMove()
	fmt.Printf("\n👾 %s usa [%s] contra %s...\n", attacker.Name(), move.Name(), defender.Name())

	switch move.Kind() {
	case models.MoveKindPhysical:
		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.PhysicalAttack()) * variance)
		finalDamage, elemMsg := models.ApplyDamage(attacker.Element(), attackPower, defender, models.MoveKindPhysical)
		fmt.Printf("💥 %s inflige %d puntos de daño físico a %s.\n", attacker.Name(), finalDamage, defender.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case models.MoveKindMagic:
		attackPower := attacker.MagicAttack() + move.Power()
		finalDamage, elemMsg := models.ApplyDamage(move.Element(), attackPower, defender, models.MoveKindMagic)
		fmt.Printf("💥 %s inflige %d puntos de daño mágico a %s.\n", attacker.Name(), finalDamage, defender.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}

	case models.MoveKindBuff:
		attacker.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("✨ ¡%s se refuerza con [%s]!\n", attacker.Name(), move.Name())

	case models.MoveKindDebuff:
		defender.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("☠️ ¡%s aflige a %s con [%s]!\n", attacker.Name(), defender.Name(), move.Name())
	}
}
