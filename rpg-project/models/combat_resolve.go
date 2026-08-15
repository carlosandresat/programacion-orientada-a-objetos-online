package models

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
)

// ==================================================
// RESOLUCIÓN DE ACCIONES DE COMBATE (Bloque D, Semana 8)
// ==================================================
// Cada función Resolve* de este archivo es la mitad "lógica" de lo que antes era una sola
// función execute* en game/combat.go, mezclada con fmt.Scan y fmt.Printf: la otra mitad,
// "presentación" (elegir objetivo, mostrar menús), vive ahora en game/combat.go, que arma un
// CombatAction ya completo antes de llamar a AdvanceCombat. Estas funciones NO leen stdin ni
// escriben stdout -- solo mutan CombatState/models y devuelven un ActionResult.

// enemyTargetFromIndex valida un índice de CombatState.Enemies: el objetivo debe existir y
// seguir con vida (pudo morir entre que el cliente lo eligió y que llegó esta acción).
func enemyTargetFromIndex(state *CombatState, idx int) (*Enemy, bool) {
	if idx < 0 || idx >= len(state.Enemies) {
		return nil, false
	}
	target := state.Enemies[idx]
	if !target.IsAlive() {
		return nil, false
	}
	return target, true
}

// allyTargetFromIndex valida un índice de Party.Members(): el objetivo debe existir y seguir
// con vida (curación, buff, ítem no revivificante).
func allyTargetFromIndex(state *CombatState, idx int) (*Character, bool) {
	members := state.Party.Members()
	if idx < 0 || idx >= len(members) {
		return nil, false
	}
	target := members[idx]
	if !target.IsAlive() {
		return nil, false
	}
	return target, true
}

// fallenAllyTargetFromIndex es lo opuesto de allyTargetFromIndex: exige un objetivo caído
// (resurrección, por hechizo o por ítem).
func fallenAllyTargetFromIndex(state *CombatState, idx int) (*Character, bool) {
	members := state.Party.Members()
	if idx < 0 || idx >= len(members) {
		return nil, false
	}
	target := members[idx]
	if target.IsAlive() {
		return nil, false
	}
	return target, true
}

// applyPendingBuffs concede al iniciar el combate los bonos persistentes acumulados durante
// la exploración (Bloque 11) a todos los miembros vivos del party, y vacía la cola de Party
// -- son de un solo uso, no se acumulan de combate en combate. La llama NewCombatState.
func applyPendingBuffs(party *Party) []CombatEvent {
	buffs := party.ConsumePendingBuffs()
	events := make([]CombatEvent, 0, len(buffs))
	for _, buff := range buffs {
		events = append(events, CombatEvent{Message: fmt.Sprintf("✨ ¡Bono persistente activo! El party recibe [%s].", buff.Name())})
		for _, m := range party.AliveMembers() {
			m.AddStatusEffect(buff)
		}
	}
	return events
}

// consumeSigilo revisa si el atacante trae el bono "Sigilo" (StatusFirstStrikeBonus, Bloque
// 11): de ser así, lo retira (es de un solo uso) y duplica el poder de ataque ya calculado.
func consumeSigilo(attacker *Character, power int) (int, []CombatEvent) {
	if !attacker.HasStatus(StatusFirstStrikeBonus) {
		return power, nil
	}
	attacker.RemoveStatusEffectsOfKind(StatusFirstStrikeBonus)
	return power * 2, []CombatEvent{{Message: " 🥷 ¡Sigilo! El golpe sorpresa duplica el daño."}}
}

// checkBossPhaseEvents revisa si el jefe cruzó el umbral de HP de alguna de sus fases
// (Bloque 9) y devuelve un evento por cada una que se dispare.
func checkBossPhaseEvents(target *Enemy) []CombatEvent {
	if !target.IsBoss() || !target.IsAlive() {
		return nil
	}
	messages := target.AdvancePhase()
	events := make([]CombatEvent, len(messages))
	for i, msg := range messages {
		events[i] = CombatEvent{Message: msg}
	}
	return events
}

// fireEnemyDefeatedEvents dispara OnEnemyDefeated sobre el aliado que acaba de rematar a
// target, si en efecto ya no tiene Vida (Bloque 6).
func fireEnemyDefeatedEvents(attacker *Character, target *Enemy, turn int) []CombatEvent {
	if target.IsAlive() {
		return nil
	}
	return triggerEvents(attacker.FireTriggers(OnEnemyDefeated, &TriggerContext{Owner: attacker, Rival: target, Turn: turn}))
}

// fireDamageTakenEvents dispara OnDamageTaken y, si el aliado sigue con vida, también
// OnLowHP sobre quien acaba de recibir daño de un enemigo (Bloque 6). Los disparadores viven
// solo en Character: si el defensor no es un aliado del party no hay nada que disparar.
func fireDamageTakenEvents(defender Combatant, rival Combatant, damage int, kind string, turn int) []CombatEvent {
	ally, ok := defender.(*Character)
	if !ok {
		return nil
	}
	ctx := &TriggerContext{Owner: ally, Rival: rival, Damage: damage, Kind: kind, Turn: turn}
	events := triggerEvents(ally.FireTriggers(OnDamageTaken, ctx))
	if ally.IsAlive() {
		events = append(events, triggerEvents(ally.FireTriggers(OnLowHP, ctx))...)
	}
	return events
}

// checkAllyFallEvent construye el mensaje explícito de caída (Bloque B) la primera vez que
// un aliado llega a 0 HP; defender puede ser el aliado o el enemigo que acaba de golpear --
// solo un *Character caído produce evento.
func checkAllyFallEvent(defender Combatant) (CombatEvent, bool) {
	ally, ok := defender.(*Character)
	if !ok || ally.IsAlive() {
		return CombatEvent{}, false
	}
	return CombatEvent{Message: fmt.Sprintf("\n💀 ¡%s ha caído en combate!", ally.Name())}, true
}

// ==================================================
// Ataque físico e ítems de equipo (Bloque D.1)
// ==================================================

// ResolvePhysicalAttack ejecuta el ataque físico de un aliado usando ApplyDamage
// polimórfico. El objetivo ya viene elegido en action.EnemyTargetIndex -- lo eligió el
// cliente antes de llamar a AdvanceCombat.
func ResolvePhysicalAttack(state *CombatState, attacker *Character, action CombatAction) ActionResult {
	target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
	if !ok {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Objetivo inválido."}}}
	}

	weapon := attacker.Weapon()
	weaponElement := ElementNone
	if weapon != nil {
		weaponElement = weapon.Element()
	}

	// Factor de variabilidad aleatoria (+- 15%)
	variance := 0.85 + (rand.Float64() * 0.30)
	attackPower := int(float64(attacker.EffectivePhysicalAttack()) * variance)
	attackPower, sigiloEvents := consumeSigilo(attacker, attackPower)

	// Un ataque con arma siempre es daño Físico, así que golpea la Defensa Física.
	finalDamage, elemMsg := ApplyDamage(weaponElement, attackPower, target, MoveKindPhysical)

	turn := state.ActionCount + 1
	events := append([]CombatEvent{}, sigiloEvents...)
	events = append(events, CombatEvent{
		Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
		Message: fmt.Sprintf("⚔️ %s ataca a %s causando %d puntos de daño físico.", attacker.Name(), target.Name(), finalDamage),
	})
	if elemMsg != "" {
		events = append(events, CombatEvent{Message: "   " + elemMsg})
	}

	events = append(events, triggerEvents(attacker.FireTriggers(OnPhysicalHit, &TriggerContext{Owner: attacker, Rival: target, Damage: finalDamage, Turn: turn}))...)

	if weapon != nil && weapon.HasEffect() {
		events = append(events, applyWeaponEffect(attacker, target, weapon, finalDamage)...)
	}

	// Talento "Sed de Sangre": robavida permanente, independiente y acumulable con el
	// Lifesteal de arma.
	if bloodthirst := attacker.BloodthirstPercent(); bloodthirst > 0 {
		healAmount := (finalDamage * bloodthirst) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			events = append(events, CombatEvent{Message: fmt.Sprintf(" 🩸 ¡Sed de Sangre! %s robó %d de vida adicional.", attacker.Name(), healAmount)})
		}
	}

	events = append(events, checkBossPhaseEvents(target)...)
	events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)

	return ActionResult{Success: true, Cost: CTCostPhysicalAttack, Events: events}
}

// applyWeaponEffect aplica debuffs temporales, lifesteal o drain MP según el tipo de arma.
func applyWeaponEffect(attacker *Character, enemy *Enemy, weapon *Item, damageDealt int) []CombatEvent {
	switch weapon.EffectType() {
	case EffectDebuffDefense:
		enemy.AddStatusEffect(NewStatusEffect("Fractura", StatusDebuffPhysicalDefense, ElementNone, weapon.EffectValue(), 3))
		return []CombatEvent{{Message: fmt.Sprintf(" 🛡️ ¡Efecto de [%s]! %s sufre [Fractura] (-%d Defensa Física durante 3 turnos).", weapon.Name(), enemy.Name(), weapon.EffectValue())}}

	case EffectDebuffAttack:
		enemy.AddStatusEffect(NewStatusEffect("Debilidad", StatusDebuffPhysicalAttack, ElementNone, weapon.EffectValue(), 3))
		return []CombatEvent{{Message: fmt.Sprintf(" ⚔️ ¡Efecto de [%s]! %s sufre [Debilidad] (-%d Ataque Físico durante 3 turnos).", weapon.Name(), enemy.Name(), weapon.EffectValue())}}

	case EffectLifesteal:
		healAmount := (damageDealt * weapon.EffectValue()) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			return []CombatEvent{{Message: fmt.Sprintf(" 🩸 ¡Efecto Vampírico de [%s]! %s robó %d de vida.", weapon.Name(), attacker.Name(), healAmount)}}
		}

	case EffectDrainMP:
		attacker.RestoreMP(weapon.EffectValue())
		return []CombatEvent{{Message: fmt.Sprintf(" 🌀 ¡Efecto Drenador de [%s]! %s recuperó %d puntos de Maná.", weapon.Name(), attacker.Name(), weapon.EffectValue())}}
	}
	return nil
}

// ResolveSwapWeapon cambia el arma equipada de un aliado, tomándola de la mochila del
// party. La comparación de estadísticas (printEquipmentComparison) es puramente informativa
// y ya se mostró en el cliente antes de llegar aquí.
func ResolveSwapWeapon(state *CombatState, attacker *Character, action CombatAction) ActionResult {
	item, err := state.Party.RemoveFromBag(action.ItemIndex)
	if err != nil {
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ %s", err)}}}
	}

	displaced, errEquip := attacker.EquipWeapon(&item)
	if errEquip != nil {
		state.Party.AddToBag(item)
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ Error: %s", errEquip)}}}
	}
	if displaced != nil {
		state.Party.AddToBag(*displaced)
	}

	return ActionResult{Success: true, Cost: CTCostSwapEquipment, Events: []CombatEvent{
		{Turn: state.ActionCount + 1, Actor: attacker.Name(), Message: fmt.Sprintf("🗡️ ¡%s cambia de equipamiento! Ahora blande: %s", attacker.Name(), item.Name())},
	}}
}

// ResolveSwapArmor es el equivalente de ResolveSwapWeapon para la armadura.
func ResolveSwapArmor(state *CombatState, attacker *Character, action CombatAction) ActionResult {
	item, err := state.Party.RemoveFromBag(action.ItemIndex)
	if err != nil {
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ %s", err)}}}
	}

	displaced, errEquip := attacker.EquipArmor(&item)
	if errEquip != nil {
		state.Party.AddToBag(item)
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ Error: %s", errEquip)}}}
	}
	if displaced != nil {
		state.Party.AddToBag(*displaced)
	}

	return ActionResult{Success: true, Cost: CTCostSwapEquipment, Events: []CombatEvent{
		{Turn: state.ActionCount + 1, Actor: attacker.Name(), Message: fmt.Sprintf("🛡️ ¡%s cambia de armadura! Ahora viste: %s", attacker.Name(), item.Name())},
	}}
}

// ResolveItem usa un consumible de la mochila compartida del party sobre el aliado ya
// elegido por el cliente. Fled=true solo cuando el consumible usado fue una Piedra de
// Retirada (EffectGuaranteedFlee, Bloque 10), cuya huida garantizada termina el combate.
func ResolveItem(state *CombatState, action CombatAction) ActionResult {
	bag := state.Party.Bag()
	if action.ItemIndex < 0 || action.ItemIndex >= len(bag) {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Objeto inválido."}}}
	}
	selectedItem := bag[action.ItemIndex]
	if !selectedItem.IsConsumable() {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Ese objeto no se puede usar así."}}}
	}

	// Un ítem de resurrección se elige entre los caídos, no entre los vivos (Bloque B) --
	// lo opuesto de cualquier otro consumible.
	var target *Character
	var ok bool
	if selectedItem.EffectType() == EffectRevive {
		target, ok = fallenAllyTargetFromIndex(state, action.AllyTargetIndex)
		if !ok {
			return ActionResult{Events: []CombatEvent{{Message: "🚫 No hay ningún aliado caído a quien revivir."}}}
		}
	} else {
		target, ok = allyTargetFromIndex(state, action.AllyTargetIndex)
		if !ok {
			return ActionResult{Events: []CombatEvent{{Message: "🚫 Objetivo inválido."}}}
		}
	}

	if err := selectedItem.CanUseOn(target); err != nil {
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ %s", err)}}}
	}

	guaranteedFlee := selectedItem.EffectType() == EffectGuaranteedFlee

	item, err := state.Party.RemoveFromBag(action.ItemIndex)
	if err != nil {
		return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ %s", err)}}}
	}

	events := []CombatEvent{{Turn: state.ActionCount + 1, Actor: target.Name(), Message: "  " + item.Use(target)}}
	if guaranteedFlee {
		events = append(events, CombatEvent{Message: "💨💨 ¡La Piedra de Retirada abre una vía de escape instantánea para todo el party!"})
		return ActionResult{Success: true, Fled: true, Events: events}
	}

	return ActionResult{Success: true, Cost: CTCostConsumable, Events: events}
}

// ResolveFlee intenta la huida de todo el party -- probabilidad base 40%, mejorable con el
// talento "Pies Ligeros" de quien lo intenta.
func ResolveFlee(state *CombatState, ally *Character) ActionResult {
	fleeChance := math.Min(0.40+float64(ally.FleetFootedPercent())/100.0, 0.95)
	if rand.Float64() < fleeChance {
		return ActionResult{Success: true, Fled: true, Events: []CombatEvent{
			{Message: "🏃💨 ¡Lograste abrir un camino para huir!"},
		}}
	}
	return ActionResult{Success: true, Cost: CTCostFleeFailed, Events: []CombatEvent{
		{Message: "❌ ¡Intentaste huir pero el enemigo les bloqueó el paso!"},
	}}
}

// ResolveInspect es la habilidad exclusiva de Mago Blanco y Paladín (Bloque 5): revela toda
// la información táctica del enemigo elegido y la registra en el Bestiario (Bloque A). La
// restricción de clase se valida aquí, no solo en el menú de la consola (que ya la esconde
// para el resto de clases): el motor es la única barrera real una vez que un cliente
// distinto de la consola pueda construir un CombatAction directamente (Bloque E).
func ResolveInspect(state *CombatState, ally *Character, action CombatAction) ActionResult {
	if !ally.CanInspect() {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Tu clase no puede Inspeccionar enemigos."}}}
	}
	target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
	if !ok {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Objetivo inválido para Inspeccionar."}}}
	}

	events := []CombatEvent{{Message: fmt.Sprintf("🔍 --- INSPECCIÓN: %s ---", target.Name())}}
	if state.Party.Bestiary().Record(target) {
		events = append(events, CombatEvent{Message: "📖 ¡Nueva ficha añadida al Bestiario!"})
	} else {
		events = append(events, CombatEvent{Message: "📖 Ya tenías registrada la ficha de este enemigo en el Bestiario -- no hay nada nuevo que aprender."})
	}
	events = append(events, CombatEvent{Message: fmt.Sprintf("Elemento: %s", target.Element())})

	weaknesses := GetWeaknesses(target.Element())
	if len(weaknesses) > 0 {
		events = append(events, CombatEvent{Message: fmt.Sprintf("Débil contra: %v", weaknesses)})
	} else {
		events = append(events, CombatEvent{Message: "Débil contra: ningún elemento detectado"})
	}

	events = append(events,
		CombatEvent{Message: fmt.Sprintf("Vida: %d/%d", target.HP(), target.MaxHP())},
		CombatEvent{Message: fmt.Sprintf("Ataque Físico: %d | Ataque Mágico: %d", target.PhysicalAttack(), target.MagicAttack())},
		CombatEvent{Message: fmt.Sprintf("Defensa Física: %d | Defensa Mágica: %d", target.PhysicalDefense(), target.MagicDefense())},
		CombatEvent{Message: fmt.Sprintf("Velocidad: %d", target.Speed())},
		CombatEvent{Message: "Moveset completo:"},
	)
	for _, move := range target.Moves() {
		line := fmt.Sprintf(" - %s (%s)", move.Name(), move.Kind())
		if move.Element() != ElementNone {
			line += fmt.Sprintf(" [%s]", move.Element())
		}
		line += fmt.Sprintf(" | Peso: %d", move.Weight())
		events = append(events, CombatEvent{Message: line})
	}

	return ActionResult{Success: true, Cost: CTCostInspect, Events: events}
}

// ==================================================
// Hechizos (Bloque D.1)
// ==================================================

// spellActionCost mapea el tipo de un hechizo al costo de CT que le cuesta lanzarlo (Bloque
// C.4): soporte cuesta menos que ofensivo, y los hechizos de riesgo son los más caros.
func spellActionCost(spellType SpellType) int {
	switch spellType {
	case SpellHeal, SpellBuff, SpellHPToMP, SpellRevive:
		return CTCostSupportSpell
	case SpellRiskyPhysical, SpellRiskyMagic, SpellGamble:
		return CTCostRiskySpell
	default: // SpellDamage, SpellDebuff, SpellDoT, SpellDrain
		return CTCostDamageSpell
	}
}

// spellEnemyTargets resuelve a qué enemigos golpea un hechizo dirigido a enemigos (Bloque
// 5): si tiene el flag de Área golpea a todos los vivos a ~60% de potencia; si no, usa el
// objetivo ya elegido por el cliente a potencia completa.
func spellEnemyTargets(state *CombatState, spell Spell, action CombatAction) ([]*Enemy, float64, bool) {
	if spell.TargetsAll() {
		targets := aliveEnemies(state.Enemies)
		if len(targets) == 0 {
			return nil, 0, false
		}
		return targets, 0.6, true
	}
	target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
	if !ok {
		return nil, 0, false
	}
	return []*Enemy{target}, 1.0, true
}

// spellAllyTargets es el equivalente de spellEnemyTargets para Curación y Buff.
func spellAllyTargets(state *CombatState, spell Spell, action CombatAction) ([]*Character, float64, bool) {
	if spell.TargetsAll() {
		targets := state.Party.AliveMembers()
		if len(targets) == 0 {
			return nil, 0, false
		}
		return targets, 0.6, true
	}
	target, ok := allyTargetFromIndex(state, action.AllyTargetIndex)
	if !ok {
		return nil, 0, false
	}
	return []*Character{target}, 1.0, true
}

// ResolveSpell lanza el hechizo ya elegido en action.SpellIndex, sobre el/los objetivo(s) ya
// elegidos por el cliente. Recibe el CombatState completo porque Curación y Buff se lanzan
// sobre un aliado, no forzosamente sobre quien los lanza.
func ResolveSpell(state *CombatState, attacker *Character, action CombatAction) ActionResult {
	spells := attacker.Spells()
	if action.SpellIndex < 0 || action.SpellIndex >= len(spells) {
		return ActionResult{Events: []CombatEvent{{Message: "🚫 Hechizo inválido."}}}
	}
	spell := spells[action.SpellIndex]
	turn := state.ActionCount + 1

	// Pacto Oscuro (HPToMP) paga con Vida, no con Maná: el resto de hechizos sí validan y
	// cobran su costo de Maná aquí.
	if spell.SpellType() != SpellHPToMP {
		if err := attacker.SpendMP(spell.MPCost()); err != nil {
			return ActionResult{Events: []CombatEvent{{Message: fmt.Sprintf("❌ %s", err)}}}
		}
	}
	fail := func(msg string) ActionResult {
		if spell.SpellType() != SpellHPToMP {
			attacker.RestoreMP(spell.MPCost())
		}
		if msg == "" {
			return ActionResult{}
		}
		return ActionResult{Events: []CombatEvent{{Message: msg}}}
	}

	var events []CombatEvent

	switch spell.SpellType() {
	case SpellDamage:
		targets, multiplier, ok := spellEnemyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		for _, target := range targets {
			attackPower := int(float64(attacker.EffectiveMagicAttack()+spell.Power()) * multiplier)
			var sigiloEvents []CombatEvent
			attackPower, sigiloEvents = consumeSigilo(attacker, attackPower)
			events = append(events, sigiloEvents...)

			// Un hechizo siempre es daño Mágico, así que golpea la Defensa Mágica.
			finalDamage, elemMsg := ApplyDamage(spell.Element(), attackPower, target, MoveKindMagic)
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
				Message: fmt.Sprintf("🔮 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.", attacker.Name(), spell.Name(), finalDamage, target.Name())})
			if elemMsg != "" {
				events = append(events, CombatEvent{Message: "   " + elemMsg})
			}
			events = append(events, checkBossPhaseEvents(target)...)
			events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)
		}

	case SpellDrain:
		targets, multiplier, ok := spellEnemyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		for _, target := range targets {
			attackPower := int(float64(attacker.EffectiveMagicAttack()+spell.Power()) * multiplier)
			var sigiloEvents []CombatEvent
			attackPower, sigiloEvents = consumeSigilo(attacker, attackPower)
			events = append(events, sigiloEvents...)

			finalDamage, elemMsg := ApplyDamage(spell.Element(), attackPower, target, MoveKindMagic)
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
				Message: fmt.Sprintf("🩸 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.", attacker.Name(), spell.Name(), finalDamage, target.Name())})
			if elemMsg != "" {
				events = append(events, CombatEvent{Message: "   " + elemMsg})
			}

			healAmount := (finalDamage * spell.DrainPercent()) / 100
			if healAmount > 0 {
				attacker.Heal(healAmount)
				events = append(events, CombatEvent{Message: fmt.Sprintf("   🩸 ¡%s absorbe %d puntos de Vida del golpe!", attacker.Name(), healAmount)})
			}
			events = append(events, checkBossPhaseEvents(target)...)
			events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)
		}

	case SpellHeal:
		targets, multiplier, ok := spellAllyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		for _, target := range targets {
			healAmount := int(float64(spell.Power()+attacker.EffectiveMagicAttack()) * multiplier)
			target.Heal(healAmount)
			if target == attacker {
				events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Message: fmt.Sprintf("✨ ¡%s lanza %s y restaura %d puntos de su propia Vida!", attacker.Name(), spell.Name(), healAmount)})
			} else {
				events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Message: fmt.Sprintf("✨ ¡%s lanza %s sobre %s y le restaura %d puntos de Vida!", attacker.Name(), spell.Name(), target.Name(), healAmount)})
			}
		}

	case SpellBuff:
		targets, multiplier, ok := spellAllyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		magnitude := int(float64(spell.Power()) * multiplier)
		// Talento "Llama Persistente": extiende la duración de los efectos que este
		// personaje aplica, tanto sobre sí mismo como sobre sus aliados.
		duration := spell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(NewStatusEffect(spell.Name(), spell.StatusKind(), spell.Element(), magnitude, duration))
			if target == attacker {
				events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Message: fmt.Sprintf("💪 ¡%s lanza %s! Gana un efecto (+%d) durante %d turnos.", attacker.Name(), spell.Name(), magnitude, duration)})
			} else {
				events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Message: fmt.Sprintf("💪 ¡%s lanza %s sobre %s! Gana un efecto (+%d) durante %d turnos.", attacker.Name(), spell.Name(), target.Name(), magnitude, duration)})
			}
		}

	case SpellDebuff:
		targets, multiplier, ok := spellEnemyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		magnitude := int(float64(spell.Power()) * multiplier)
		duration := spell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(NewStatusEffect(spell.Name(), spell.StatusKind(), spell.Element(), magnitude, duration))
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(),
				Message: fmt.Sprintf("☠️ ¡%s lanza %s sobre %s! Sufre un efecto (-%d) durante %d turnos.", attacker.Name(), spell.Name(), target.Name(), magnitude, duration)})
		}

	case SpellDoT:
		targets, multiplier, ok := spellEnemyTargets(state, spell, action)
		if !ok {
			return fail("")
		}
		magnitude := int(float64(spell.Power()) * multiplier)
		duration := spell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(NewStatusEffect(spell.Name(), StatusDamageOverTime, spell.Element(), magnitude, duration))
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(),
				Message: fmt.Sprintf("🔥 ¡%s lanza %s sobre %s! Sufrirá %d de daño por turno durante %d turnos.", attacker.Name(), spell.Name(), target.Name(), magnitude, duration)})
		}

	case SpellRiskyPhysical:
		target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
		if !ok {
			return fail("")
		}
		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.EffectivePhysicalAttack()+spell.Power()) * 2 * variance)

		// A diferencia del resto de hechizos, este golpea con Ataque Físico contra la
		// Defensa Física del objetivo.
		finalDamage, elemMsg := ApplyDamage(spell.Element(), attackPower, target, MoveKindPhysical)
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
			Message: fmt.Sprintf("🗡️ ¡%s canaliza %s! Un golpe brutal inflige %d puntos de daño físico a %s.", attacker.Name(), spell.Name(), finalDamage, target.Name())})
		if elemMsg != "" {
			events = append(events, CombatEvent{Message: "   " + elemMsg})
		}

		selfDamage := (attacker.MaxHP() * spell.SelfHPPercent()) / 100
		attacker.TakeDamage(selfDamage)
		events = append(events, CombatEvent{Message: fmt.Sprintf("🩸 ¡El filo cobra su precio! %s se autoinflige %d de daño (%d%% de su Vida máxima).", attacker.Name(), selfDamage, spell.SelfHPPercent())})
		if evt, fell := checkAllyFallEvent(attacker); fell {
			events = append(events, evt)
		}

		events = append(events, checkBossPhaseEvents(target)...)
		events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)

	case SpellRiskyMagic:
		target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
		if !ok {
			return fail("")
		}
		attackPower := attacker.EffectiveMagicAttack() + spell.Power()
		finalDamage, elemMsg := ApplyDamage(spell.Element(), attackPower, target, MoveKindMagic)
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
			Message: fmt.Sprintf("🌀 ¡%s canaliza %s! Una descarga devastadora inflige %d puntos de daño mágico a %s.", attacker.Name(), spell.Name(), finalDamage, target.Name())})
		if elemMsg != "" {
			events = append(events, CombatEvent{Message: "   " + elemMsg})
		}

		// La Def. Mágica propia queda en 0 durante spell.Duration() turnos: la magnitud es
		// grande a propósito para garantizar el piso de 0 sin importar la Defensa Mágica
		// actual (EffectiveMagicDefense ya clampa el total a 0 por abajo).
		attacker.AddStatusEffect(NewStatusEffect(spell.Name()+" (Sobrecarga)", StatusDebuffMagicDefense, ElementNone, 9999, spell.Duration()))
		events = append(events, CombatEvent{Message: fmt.Sprintf("⚠️ ¡El poder desatado deja a %s sin Defensa Mágica durante %d turnos!", attacker.Name(), spell.Duration())})

		events = append(events, checkBossPhaseEvents(target)...)
		events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)

	case SpellHPToMP:
		hpCost := spell.HPCost()
		if attacker.HP() <= hpCost {
			return ActionResult{Events: []CombatEvent{{Message: "❌ No tienes suficiente Vida para pagar el Pacto Oscuro."}}}
		}
		attacker.TakeDamage(hpCost)
		mpGained := hpCost / 2
		attacker.RestoreMP(mpGained)
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(),
			Message: fmt.Sprintf("💀 ¡%s invoca %s! Sacrifica %d de Vida y recupera %d de Maná.", attacker.Name(), spell.Name(), hpCost, mpGained)})

	case SpellGamble:
		target, ok := enemyTargetFromIndex(state, action.EnemyTargetIndex)
		if !ok {
			return fail("")
		}
		if rand.Intn(100) < 50 {
			attackPower := (attacker.EffectivePhysicalAttack() + spell.Power()) * 3
			finalDamage, elemMsg := ApplyDamage(spell.Element(), attackPower, target, MoveKindPhysical)
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: target.Name(), Damage: finalDamage, DealtByAlly: true,
				Message: fmt.Sprintf("🎲 ¡%s apuesta todo con %s... y ACIERTA! Un golpe triple inflige %d puntos de daño físico a %s.", attacker.Name(), spell.Name(), finalDamage, target.Name())})
			if elemMsg != "" {
				events = append(events, CombatEvent{Message: "   " + elemMsg})
			}
			events = append(events, checkBossPhaseEvents(target)...)
			events = append(events, fireEnemyDefeatedEvents(attacker, target, turn)...)
		} else {
			events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(),
				Message: fmt.Sprintf("🎲 ¡%s apuesta todo con %s... y FALLA POR COMPLETO! No ocurre nada.", attacker.Name(), spell.Name())})
		}

	case SpellRevive:
		target, ok := fallenAllyTargetFromIndex(state, action.AllyTargetIndex)
		if !ok {
			// A diferencia del resto de fail("") de esta función (que son cancelaciones
			// silenciosas del jugador al elegir objetivo), "no hay caídos a quien revivir"
			// es un rechazo real -- la consola ya lo explicaba antes de D.
			return fail("🚫 No hay ningún aliado caído a quien revivir.")
		}
		if err := target.Revive(spell.Power()); err != nil {
			return fail(fmt.Sprintf("❌ %s", err))
		}
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(),
			Message: fmt.Sprintf("🕊️ ¡%s invoca %s! %s vuelve a levantarse con %d%% de su Vida máxima.", attacker.Name(), spell.Name(), target.Name(), spell.Power())})
	}

	events = append(events, triggerEvents(attacker.FireTriggers(OnSpellCast, &TriggerContext{Owner: attacker, Turn: turn}))...)

	return ActionResult{Success: true, Cost: spellActionCost(spell.SpellType()), Events: events}
}

// ==================================================
// Turno de IA enemiga (Bloque D.1)
// ==================================================

// enemyMoveCost mapea el tipo de movimiento elegido por la IA enemiga al costo de CT que le
// cuesta usarlo (Bloque C.4): mismo criterio de tarifas que spellActionCost.
func enemyMoveCost(kind string) int {
	switch kind {
	case MoveKindPhysical:
		return CTCostPhysicalAttack
	case MoveKindBuff, MoveKindHeal:
		return CTCostSupportSpell
	default: // MoveKindMagic, MoveKindDebuff, MoveKindSummon
		return CTCostDamageSpell
	}
}

// selectEnemyTarget elige a qué miembro del party ataca un enemigo: aleatorio ponderado,
// prefiriendo (sin ser 100% determinista) rematar a quien tenga menos HP porcentual.
func selectEnemyTarget(party *Party) *Character {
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
		hpPercentValue := (m.HP() * 100) / m.MaxHP()
		weight := 110 - hpPercentValue // cuanto más bajo el HP%, más peso; mínimo 10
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

// lowestHPAliveEnemy busca, entre los aliados vivos de un enemigo, a quien tenga menor
// porcentaje de Vida -- el objetivo natural de un movimiento de Curar (Bloque 8).
func lowestHPAliveEnemy(allies []*Enemy) *Enemy {
	alive := aliveEnemies(allies)
	if len(alive) == 0 {
		return nil
	}
	lowest := alive[0]
	for _, e := range alive[1:] {
		if hpPercent(e) < hpPercent(lowest) {
			lowest = e
		}
	}
	return lowest
}

func hpPercent(e *Enemy) int {
	if e.MaxHP() == 0 {
		return 0
	}
	return (e.HP() * 100) / e.MaxHP()
}

// resolveEnemyTurn ejecuta el turno de IA de un enemigo: elige uno de sus movimientos según
// su peso relativo y lo resuelve contra defender. allies es la oleada enemiga completa
// (Bloque 8): la necesitan Curar e Invocar, que actúan sobre el propio bando.
func resolveEnemyTurn(attacker *Enemy, defender Combatant, allies []*Enemy, turn int) ActionResult {
	move := attacker.ChooseMove()
	cost := enemyMoveCost(move.Kind())
	events := []CombatEvent{{Turn: turn, Actor: attacker.Name(), Message: fmt.Sprintf("👾 %s se prepara para usar [%s]...", attacker.Name(), move.Name())}}

	switch move.Kind() {
	case MoveKindPhysical:
		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.PhysicalAttack()) * variance)
		finalDamage, elemMsg := ApplyDamage(attacker.Element(), attackPower, defender, MoveKindPhysical)
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: defender.Name(), Damage: finalDamage, DealtByAlly: false,
			Message: fmt.Sprintf("💥 %s inflige %d puntos de daño físico a %s.", attacker.Name(), finalDamage, defender.Name())})
		if elemMsg != "" {
			events = append(events, CombatEvent{Message: "   " + elemMsg})
		}
		events = append(events, fireDamageTakenEvents(defender, attacker, finalDamage, MoveKindPhysical, turn)...)
		if evt, fell := checkAllyFallEvent(defender); fell {
			events = append(events, evt)
		}

	case MoveKindMagic:
		attackPower := attacker.MagicAttack() + move.Power()
		finalDamage, elemMsg := ApplyDamage(move.Element(), attackPower, defender, MoveKindMagic)
		events = append(events, CombatEvent{Turn: turn, Actor: attacker.Name(), Target: defender.Name(), Damage: finalDamage, DealtByAlly: false,
			Message: fmt.Sprintf("💥 %s inflige %d puntos de daño mágico a %s.", attacker.Name(), finalDamage, defender.Name())})
		if elemMsg != "" {
			events = append(events, CombatEvent{Message: "   " + elemMsg})
		}
		events = append(events, fireDamageTakenEvents(defender, attacker, finalDamage, MoveKindMagic, turn)...)
		if evt, fell := checkAllyFallEvent(defender); fell {
			events = append(events, evt)
		}

	case MoveKindBuff:
		attacker.AddStatusEffect(NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		events = append(events, CombatEvent{Message: fmt.Sprintf("✨ ¡%s se refuerza con [%s]!", attacker.Name(), move.Name())})

	case MoveKindDebuff:
		defender.AddStatusEffect(NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		events = append(events, CombatEvent{Message: fmt.Sprintf("☠️ ¡%s aflige a %s con [%s]!", attacker.Name(), defender.Name(), move.Name())})

	case MoveKindHeal:
		target := lowestHPAliveEnemy(allies)
		if target != nil {
			target.Heal(move.Power())
			events = append(events, CombatEvent{Message: fmt.Sprintf("💚 ¡%s cura a %s con [%s] por %d puntos de Vida!", attacker.Name(), target.Name(), move.Name(), move.Power())})
		}

	case MoveKindSummon:
		if len(aliveEnemies(allies)) >= maxEncounterSize {
			events = append(events, CombatEvent{Message: fmt.Sprintf("🚫 ¡%s intenta usar [%s], pero ya no hay espacio para más refuerzos!", attacker.Name(), move.Name())})
		} else {
			summoned := SummonEsbirro()
			events = append(events, CombatEvent{Message: fmt.Sprintf("💀 ¡%s invoca a %s para reforzar sus filas!", attacker.Name(), summoned.Name())})
			return ActionResult{Success: true, Cost: cost, Summoned: summoned, Events: events}
		}
	}

	return ActionResult{Success: true, Cost: cost, Events: events}
}

// ==================================================
// Fin de combate en victoria (Bloque D.5)
// ==================================================

// resolveVictory reparte el oro y la XP de todos los enemigos derrotados en la oleada entre
// el party, tira el botín, actualiza misiones y otorga XP -- exactamente lo que hacía
// game.reportVictory, salvo que ya no pide elegir talentos: eso queda pendiente en
// state.PendingLevelUps para que el cliente lo resuelva fuera del motor (Bloque D.5).
func resolveVictory(state *CombatState) []CombatEvent {
	party := state.Party
	enemies := state.Enemies

	events := []CombatEvent{
		{Message: "======================================================="},
		{Message: "🎉 ¡VICTORIA! El party ha derrotado a todos los enemigos."},
	}

	totalGold, totalXP := 0, 0
	for _, e := range enemies {
		events = append(events, CombatEvent{Message: fmt.Sprintf(" - %s: +%d Oro | +%d XP", e.Name(), e.GoldReward(), e.XPReward())})
		totalGold += e.GoldReward()
		totalXP += e.XPReward()
	}

	// Botín (Bloque 8): cada enemigo derrotado tira su propia tabla de objetos,
	// independiente del Oro y la XP ya sumados arriba.
	events = append(events, resolveWaveLootParallel(party, enemies)...)

	members := party.Members()
	// Un personaje caído no recibe XP y no cuenta como divisor del reparto (Bloque B).
	aliveMembers := party.AliveMembers()

	// Talento "Botín Afortunado": cada miembro que lo tenga suma su % al bono de Oro crudo
	// de la oleada, antes de sumarlo al fondo común del party.
	goldBonusPercent := 0
	for _, m := range members {
		goldBonusPercent += m.GoldBonusPercent()
	}
	if goldBonusPercent > 0 {
		bonusGold := (totalGold * goldBonusPercent) / 100
		totalGold += bonusGold
		events = append(events, CombatEvent{Message: fmt.Sprintf("🍀 ¡Botín Afortunado! +%d Oro extra (+%d%% acumulado del party)", bonusGold, goldBonusPercent)})
	}

	bonusMultiplier := party.XPBonusMultiplier()
	xpPerMember := 0
	if len(aliveMembers) > 0 {
		xpPerMember = int(float64(totalXP) / float64(len(aliveMembers)) * bonusMultiplier)
	}

	events = append(events, CombatEvent{Message: fmt.Sprintf("💰 Recompensa total: +%d Oro al fondo del party", totalGold)})
	events = append(events, CombatEvent{Message: fmt.Sprintf("⭐ +%d XP por miembro (bono x%.2f por tamaño de party)", xpPerMember, bonusMultiplier)})

	for _, e := range enemies {
		for _, member := range members {
			for _, msg := range member.UpdateQuestsOnKill(e.Name()) {
				events = append(events, CombatEvent{Message: msg})
			}
		}
	}
	events = append(events, CombatEvent{Message: "======================================================="})

	party.AddGold(totalGold)

	for _, member := range aliveMembers {
		leveledUp, spellMessages := member.GainXP(xpPerMember)
		for _, msg := range spellMessages {
			events = append(events, CombatEvent{Message: msg})
		}
		if leveledUp {
			events = append(events, CombatEvent{Message: fmt.Sprintf("🌟 ¡%s alcanzó el NIVEL %d!", member.Name(), member.Level())})
			events = append(events, CombatEvent{Message: "✨ Su Vida y Maná máximos han aumentado."})
		}
		// Una victoria grande puede otorgar varios niveles de una vez, así que se acumulan
		// todos los talentos pendientes -- la elección ocurre fuera del motor (Bloque D.5).
		if member.PendingTalentPoints() > 0 {
			state.PendingLevelUps = append(state.PendingLevelUps, member)
		}
	}

	return events
}

// resolveWaveLootParallel tira el botín de cada enemigo derrotado de la oleada en su propia
// goroutine (CONCURRENCIA EJEMPLO, Bloque 12 / Semana 7). Tirar la tabla de botín de un
// enemigo (Enemy.RollLoot) solo lee su propio estado, así que resolver toda la oleada en
// paralelo es seguro -- el peligro está al juntar los resultados: party.bag y el slice local
// de eventos son compartidos por todas las goroutines de esta función. sync.WaitGroup espera
// a que todas terminen antes de que resolveVictory continúe; sync.Mutex protege cada
// escritura conjunta. Sin el Mutex, dos goroutines podrían mutar el mismo slice subyacente al
// mismo tiempo -- una condición de carrera real y reproducible con `go build -race`.
func resolveWaveLootParallel(party *Party, enemies []*Enemy) []CombatEvent {
	var wg sync.WaitGroup
	var mu sync.Mutex
	events := make([]CombatEvent, 0)

	for _, e := range enemies {
		wg.Add(1)
		go func(enemy *Enemy) {
			defer wg.Done()
			items := enemy.RollLoot()
			if len(items) == 0 {
				return
			}

			mu.Lock()
			defer mu.Unlock()
			for _, item := range items {
				party.AddToBag(item)
				events = append(events, CombatEvent{Message: fmt.Sprintf(" 🎁 ¡%s dejó caer [%s]! Se añadió a la mochila del party.", enemy.Name(), item.Name())})
			}
		}(e)
	}

	wg.Wait()
	return events
}
