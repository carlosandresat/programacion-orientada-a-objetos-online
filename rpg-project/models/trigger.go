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
// ser nil si el evento no tiene un rival directo, ej. OnTurnStart), el daño involucrado y el
// turno actual de la ronda.
type TriggerContext struct {
	Owner  *Character
	Rival  Combatant
	Damage int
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
