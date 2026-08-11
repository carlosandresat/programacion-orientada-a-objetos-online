package models

import (
	"fmt"
	"math/rand"
)

// ==================================================
// DISPARADORES DE COMBATE (Bloque 6)
// ==================================================
// Base técnica para que los talentos-truco del Bloque 7 sean datos -- entradas en un
// slice -- en vez de "if"s incrustados a mano en el motor de combate (game/combat.go).

// TriggerEvent identifica el momento del turno en el que puede activarse un disparador.
// Tipo propio (no un string suelto) siguiendo el mismo criterio que SpellType (Bloque 4):
// el compilador rechaza valores inventados.
type TriggerEvent string

const (
	OnTurnStart     TriggerEvent = "OnTurnStart"     // Al empezar el turno del dueño del disparador
	OnPhysicalHit   TriggerEvent = "OnPhysicalHit"   // Al golpear con un ataque físico de arma
	OnDamageTaken   TriggerEvent = "OnDamageTaken"   // Al recibir daño de un ataque enemigo
	OnSpellCast     TriggerEvent = "OnSpellCast"     // Al lanzar cualquier hechizo
	OnEnemyDefeated TriggerEvent = "OnEnemyDefeated" // Al derrotar a un enemigo con la propia acción
	OnLowHP         TriggerEvent = "OnLowHP"         // Al quedar con la Vida baja tras recibir daño
)

// TriggerContext reúne lo que un disparador puede necesitar para decidir su efecto y
// redactar su propio mensaje: el dueño del disparador, el Combatant rival involucrado (puede
// ser nil si el evento no tiene un rival directo, ej. OnTurnStart), el daño involucrado, el
// tipo de golpe que lo causó (MoveKindPhysical/MoveKindMagic, usado por talentos-truco como
// Contraataque que solo reaccionan a un tipo de daño concreto -- Bloque 7) y el turno actual.
type TriggerContext struct {
	Owner  *Character
	Rival  Combatant
	Damage int
	Kind   string
	Turn   int
}

// CombatTrigger es un disparador de combate: se activa con probabilidad Chance cuando
// ocurre su Event, hasta MaxUses veces por combate. Effect aplica el efecto y devuelve el
// mensaje a imprimir ("" si su propia lógica decide que no ocurre nada, ej. sin rival
// válido al que reflejar daño).
type CombatTrigger struct {
	Name    string
	Event   TriggerEvent
	Chance  int // Probabilidad de activarse, 0-100
	MaxUses int // Usos permitidos por combate
	Effect  func(ctx *TriggerContext) string

	// usesLeft cuenta los usos restantes en el combate actual. Se inicializa junto con
	// MaxUses en NewCombatTrigger y se reinicia con ResetTriggerUses al empezar cada
	// combate (ver Character.ResetTriggerUses, game/combat.go).
	usesLeft int
}

// NewCombatTrigger construye un disparador de combate listo para usarse, con su contador
// de usos ya inicializado en MaxUses.
func NewCombatTrigger(name string, event TriggerEvent, chance, maxUses int, effect func(ctx *TriggerContext) string) CombatTrigger {
	return CombatTrigger{
		Name:     name,
		Event:    event,
		Chance:   chance,
		MaxUses:  maxUses,
		Effect:   effect,
		usesLeft: maxUses,
	}
}

// resetUses reinicia el contador de usos del disparador (helper no exportado, ver
// Character.ResetTriggerUses).
func (t *CombatTrigger) resetUses() {
	t.usesLeft = t.MaxUses
}

// tryFire tira la probabilidad y el límite de usos del disparador; si ambos lo permiten y
// Effect produce un mensaje no vacío, consume un uso y lo retorna.
func (t *CombatTrigger) tryFire(ctx *TriggerContext) string {
	if t.usesLeft <= 0 {
		return ""
	}
	if rand.Intn(100) >= t.Chance {
		return ""
	}
	msg := t.Effect(ctx)
	if msg == "" {
		return ""
	}
	t.usesLeft--
	return msg
}

// ==================================================
// DISPARADORES DE EJEMPLO (Bloque 6)
// ==================================================
// Tres disparadores de demostración, uno por cada uno de tres eventos distintos, para
// verificar que el motor funciona de punta a punta en una partida real. Se conceden a todo
// personaje nuevo en NewCharacter (models/character.go) solo mientras no existe un pool real
// -- el Bloque 7 lo reemplaza otorgando disparadores concretos por talento.

// exampleTurnStartTrigger recupera algo de Maná al empezar el turno del dueño.
func exampleTurnStartTrigger() CombatTrigger {
	return NewCombatTrigger("Ráfaga de Concentración", OnTurnStart, 20, 3, func(ctx *TriggerContext) string {
		ctx.Owner.RestoreMP(5)
		return fmt.Sprintf("💫 ¡Ráfaga de Concentración! %s recupera 5 de Maná al empezar su turno.", ctx.Owner.Name())
	})
}

// exampleDamageTakenTrigger devuelve una fracción del daño recibido al rival que lo infligió.
func exampleDamageTakenTrigger() CombatTrigger {
	return NewCombatTrigger("Instinto Defensivo", OnDamageTaken, 25, 2, func(ctx *TriggerContext) string {
		if ctx.Rival == nil || !ctx.Rival.IsAlive() || ctx.Damage <= 0 {
			return ""
		}
		reflected := ctx.Damage / 5 // 20% del daño recibido
		if reflected <= 0 {
			return ""
		}
		ctx.Rival.TakeDamage(reflected)
		return fmt.Sprintf("🔁 ¡Instinto Defensivo! %s devuelve %d de daño a %s.", ctx.Owner.Name(), reflected, ctx.Rival.Name())
	})
}

// exampleEnemyDefeatedTrigger recupera Maná al derrotar a un enemigo.
func exampleEnemyDefeatedTrigger() CombatTrigger {
	return NewCombatTrigger("Grito de Victoria", OnEnemyDefeated, 30, 3, func(ctx *TriggerContext) string {
		ctx.Owner.RestoreMP(10)
		return fmt.Sprintf("📣 ¡Grito de Victoria! %s recupera 10 de Maná tras la victoria.", ctx.Owner.Name())
	})
}

// ==================================================
// TALENTOS-TRUCO (Bloque 7)
// ==================================================
// Los talentos-truco reales que el jugador puede elegir al subir de nivel (a diferencia de
// los tres disparadores de ejemplo de arriba, que solo demostraban el motor). Cada builder
// recibe ya resueltos el nombre y la magnitud principal desde models.talentPool
// (ver Character.ApplyTalent en character.go), y calcula por su cuenta cualquier segundo
// número que necesite (duración, usos por combate) según el tier con tierScale.

// opportunisticStrikeTrigger es "Golpe Oportunista" (exclusivo Rogue): al golpear con el
// arma a un enemigo que ya sufre un efecto de Daño por Turno, le aplica gratis (sin gastar
// el turno ni maná) el debuff [Fractura] de Defensa Física.
func opportunisticStrikeTrigger(name string, tier TalentTier, magnitude int) CombatTrigger {
	duration := tierScale(tier, 2, 3, 4)
	return NewCombatTrigger(name, OnPhysicalHit, 100, 99, func(ctx *TriggerContext) string {
		if ctx.Rival == nil || !ctx.Rival.IsAlive() || !ctx.Rival.HasStatus(StatusDamageOverTime) {
			return ""
		}
		ctx.Rival.AddStatusEffect(NewStatusEffect("Fractura", StatusDebuffPhysicalDefense, ElementNone, magnitude, duration))
		return fmt.Sprintf("🎯 ¡%s! %s aprovecha el estado alterado de %s y aplica [Fractura] gratis (-%d Defensa Física, %d turnos).",
			name, ctx.Owner.Name(), ctx.Rival.Name(), magnitude, duration)
	})
}

// counterattackTrigger es "Contraataque" (exclusivo Warrior): con probabilidad `chance`,
// devuelve el daño recibido de un ataque FÍSICO al rival que lo infligió (los mágicos no
// activan este disparador -- se distingue con TriggerContext.Kind).
func counterattackTrigger(name string, tier TalentTier, chance int) CombatTrigger {
	maxUses := tierScale(tier, 3, 4, 6)
	return NewCombatTrigger(name, OnDamageTaken, chance, maxUses, func(ctx *TriggerContext) string {
		if ctx.Kind != MoveKindPhysical || ctx.Rival == nil || !ctx.Rival.IsAlive() || ctx.Damage <= 0 {
			return ""
		}
		ctx.Rival.TakeDamage(ctx.Damage)
		return fmt.Sprintf("🔄 ¡%s! %s devuelve %d de daño a %s.", name, ctx.Owner.Name(), ctx.Damage, ctx.Rival.Name())
	})
}

// secondWindTrigger es "Segundo Impulso" (universal): la primera vez que el dueño cae por
// debajo del 25% de su Vida máxima en el combate, recupera `healPercent`% de esa Vida
// máxima. MaxUses=1 fijo en los 3 tiers -- "una vez por combate" no escala con el tier, solo
// la cantidad curada.
func secondWindTrigger(name string, healPercent int) CombatTrigger {
	return NewCombatTrigger(name, OnLowHP, 100, 1, func(ctx *TriggerContext) string {
		owner := ctx.Owner
		if owner.HP() > owner.MaxHP()/4 {
			return ""
		}
		healAmount := (owner.MaxHP() * healPercent) / 100
		owner.Heal(healAmount)
		return fmt.Sprintf("💪 ¡%s! %s recupera %d de Vida al caer por debajo del 25%% de su Vida máxima.", name, owner.Name(), healAmount)
	})
}

// harvestTrigger es "Cosecha" (exclusivo Nigromante): recupera `mpAmount` de Maná cada vez
// que el dueño remata a un enemigo.
func harvestTrigger(name string, tier TalentTier, mpAmount int) CombatTrigger {
	maxUses := tierScale(tier, 10, 15, 20)
	return NewCombatTrigger(name, OnEnemyDefeated, 100, maxUses, func(ctx *TriggerContext) string {
		ctx.Owner.RestoreMP(mpAmount)
		return fmt.Sprintf("💀 ¡%s! %s recupera %d de Maná tras derrotar a %s.", name, ctx.Owner.Name(), mpAmount, ctx.Rival.Name())
	})
}

// triggerFromTalent centraliza qué builder de disparador corresponde a cada talento-truco,
// a partir de la opción ya resuelta (nombre, tier y magnitud). Se usa en dos momentos:
// cuando Character.ApplyTalent concede el disparador por primera vez, y cuando
// Character.RebuildTriggersFromTalents lo reconstruye tras cargar una partida guardada.
//
// SERIALIZACIÓN EJEMPLO: este es el motivo por el que existe esta función. CombatTrigger
// tiene un campo Effect func(ctx *TriggerContext) string (arriba) -- un valor función, con
// un closure que además captura variables (name, tier, magnitude...). encoding/json no
// sabe serializar funciones (da error "json: unsupported type"), así que un CombatTrigger
// jamás se guarda directamente. En su lugar, models/savegame.go guarda el historial de
// TalentOption ya elegidos (son 5 campos planos: Kind, Tier, Name, Description, Magnitude,
// todos serializables) y, al cargar, se vuelve a llamar a esta función para reconstruir
// cada CombatTrigger desde cero -- mismo comportamiento, sin haber guardado ni un solo func.
//
// Retorna ok=false para los talentos que no generan un disparador (los numéricos, y los
// pasivos como Llama Persistente/Botín Afortunado que suman directo a un campo de Character).
func triggerFromTalent(option TalentOption) (CombatTrigger, bool) {
	switch option.Kind {
	case TalentOpportunistStrike:
		return opportunisticStrikeTrigger(option.Name, option.Tier, option.Magnitude), true
	case TalentCounterattack:
		return counterattackTrigger(option.Name, option.Tier, option.Magnitude), true
	case TalentSecondWind:
		return secondWindTrigger(option.Name, option.Magnitude), true
	case TalentHarvest:
		return harvestTrigger(option.Name, option.Tier, option.Magnitude), true
	default:
		return CombatTrigger{}, false
	}
}
