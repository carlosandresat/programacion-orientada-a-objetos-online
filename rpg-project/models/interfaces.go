package models

import "fmt"

// ==================================================
// INTERFACES (Semana 6 — Interfaces y Polimorfismo)
// ==================================================

// Combatant define el contrato que debe cumplir cualquier entidad que participe en combate.
// Tanto Character como Enemy implementan esta interfaz implícitamente (duck typing en Go).
// Esto permite tratar al héroe y a los enemigos de forma uniforme en el motor de combate.
//
// En Go, una interfaz se implementa simplemente teniendo los métodos correctos —
// no se necesita declarar explícitamente "implements Combatant".
type Combatant interface {
	// --- Información básica ---
	Name() string
	Element() string
	HP() int
	MaxHP() int
	IsAlive() bool

	// --- Estadísticas de Combate (Ataque/Defensa Física y Mágica) ---
	PhysicalAttack() int
	MagicAttack() int
	PhysicalDefense() int
	MagicDefense() int

	// Speed decide el orden de turno a partir del Bloque 3. Por ahora (Bloque 1) la
	// estadística existe y se muestra en StatusString(), pero el motor de combate
	// sigue usando el orden fijo "jugador, luego enemigos".
	Speed() int

	// --- Acciones en combate ---
	TakeDamage(amount int)
	StatusString() string

	// --- Efectos de Estado (Ampliación Pre-Semana 7) ---
	AddStatusEffect(se StatusEffect)
	StatusEffects() []StatusEffect
	TickStatusEffects() []string
	HasStatus(kind string) bool
}

// Resistant es una interfaz opcional (Bloque 10): un Combatant puede implementarla para
// reducir el daño que recibe de un elemento específico (ej. un accesorio con efecto
// ResistElement, ver Character.ElementResistance). No forma parte del contrato Combatant
// porque no todos los combatientes la necesitan (los Enemy no equipan accesorios) — ApplyDamage
// la detecta con una aserción de tipo, un patrón idiomático de Go para capacidades opcionales.
type Resistant interface {
	ElementResistance(element string) int // % de reducción de daño (0-100) contra ese elemento
}

// Usable define el contrato para cualquier objeto que pueda ser utilizado sobre un Character.
// Esto aplica el polimorfismo: una Poción, un Elixir, un Pergamino o cualquier futuro
// tipo de consumible puede ser usado a través de la misma interfaz.
type Usable interface {
	Name() string
	// Use aplica el efecto del objeto sobre el objetivo y retorna un mensaje descriptivo.
	Use(target *Character) string
}

// ==================================================
// VERIFICACIÓN DE IMPLEMENTACIÓN EN TIEMPO DE COMPILACIÓN
// ==================================================
// Estas líneas asignan nil del tipo concreto a la interfaz.
// Si Character o Enemy no implementan todos los métodos de Combatant, el código
// no compilará — una técnica idiomática en Go para garantizar contratos.
var _ Combatant = (*Character)(nil)
var _ Combatant = (*Enemy)(nil)
var _ Usable = (*Item)(nil)

// ==================================================
// FUNCIONES POLIMÓRFICAS QUE RECIBEN LA INTERFAZ
// ==================================================

// ApplyDamage calcula y aplica daño entre cualquier par de Combatants.
// Gracias al polimorfismo, funciona si el atacante es el héroe o un enemigo.
// damageType (MoveKindPhysical o MoveKindMagic) decide contra cuál defensa del
// objetivo se calcula el daño: un ataque físico siempre golpea la Defensa Física,
// uno mágico siempre golpea la Defensa Mágica.
// El sistema elemental se aplica automáticamente según el elemento del atacante.
func ApplyDamage(attackerElement string, attackPower int, defender Combatant, damageType string) (int, string) {
	var defenseValue int
	if damageType == MoveKindMagic {
		defenseValue = defender.MagicDefense()
	} else {
		defenseValue = defender.PhysicalDefense()
	}

	baseDamage := attackPower - defenseValue
	if baseDamage < 1 {
		baseDamage = 1
	}

	// Cálculo del modificador elemental usando la tabla de Semana 3
	modifier := GetElementalModifier(attackerElement, defender.Element())
	finalDamage := int(float64(baseDamage) * modifier)

	// Resistencia elemental de accesorio (Bloque 10): capacidad opcional, no todos los
	// Combatant la implementan (ver interfaz Resistant arriba).
	if resistant, ok := defender.(Resistant); ok {
		if resistance := resistant.ElementResistance(attackerElement); resistance > 0 {
			finalDamage -= (finalDamage * resistance) / 100
			if finalDamage < 1 {
				finalDamage = 1
			}
		}
	}

	defender.TakeDamage(finalDamage)

	msg := GetElementalMessage(modifier)
	return finalDamage, msg
}

// PrintCombatStatus imprime el estado de combate de cualquier Combatant.
// Demuestra que una sola función puede recibir al héroe o al enemigo sin distinción.
// Un Combatant a 0 HP se marca con [CAÍDO] (Bloque B, Semana 8): antes desaparecía de la
// barra de estado sin ningún aviso.
func PrintCombatStatus(c Combatant) {
	bar := buildHPBar(c.HP(), c.MaxHP())
	fallen := ""
	if !c.IsAlive() {
		fallen = " [CAÍDO]"
	}
	fmt.Printf("  %-25s HP: [%s] %d/%d%s%s\n", c.Name(), bar, c.HP(), c.MaxHP(), fallen, statusEffectsSummary(c.StatusEffects()))
}

// statusEffectsSummary arma un texto corto con los efectos activos, ej. " [Furia de Batalla:3] [Quemadura:2]"
func statusEffectsSummary(effects []StatusEffect) string {
	if len(effects) == 0 {
		return ""
	}
	summary := ""
	for _, effect := range effects {
		summary += fmt.Sprintf(" [%s:%d]", effect.Name(), effect.RemainingTurns())
	}
	return summary
}

// buildHPBar construye una barra visual de vida (helper no exportado)
func buildHPBar(current, max int) string {
	if max == 0 {
		return "----------"
	}
	filled := (current * 10) / max
	bar := ""
	for i := 0; i < 10; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}
	return bar
}
