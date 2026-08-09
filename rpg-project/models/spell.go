package models

import "fmt"

// SpellType identifica qué hace un hechizo al lanzarse (Bloque 4 — antes era un
// string suelto sin garantías; con un tipo propio el compilador rechaza valores
// inventados y el switch de game/combat.go queda exhaustivo y verificable).
type SpellType string

const (
	SpellDamage SpellType = "Damage" // Daño directo a un enemigo
	SpellHeal   SpellType = "Heal"   // Restaura Vida al lanzador
	SpellBuff   SpellType = "Buff"   // Aplica un efecto positivo al lanzador
	SpellDebuff SpellType = "Debuff" // Aplica un efecto negativo a un enemigo
	SpellDoT    SpellType = "DoT"    // Daño repetido por turno sobre un enemigo
	SpellDrain  SpellType = "Drain"  // Daño a un enemigo que cura al lanzador
)

// Spell representa un hechizo mágico que puede aprender y lanzar un personaje (Semana 4 Structs)
type Spell struct {
	name      string // Campos no exportados (Encapsulamiento Semana 5)
	element   string
	mpCost    int
	power     int
	spellType SpellType

	// statusKind y duration solo aplican a Buff/Debuff/DoT: qué StatusEffect concreto
	// se aplica (ver models/status_effect.go) y cuántos turnos dura. Mismo patrón que
	// EnemyMove (models/enemy_move.go).
	statusKind string
	duration   int

	// drainPercent solo aplica a Drain: qué porcentaje del daño infligido se convierte
	// en curación para el lanzador.
	drainPercent int
}

// NewSpell construye un hechizo de Daño o Curación: no necesita StatusEffect ni drenaje.
func NewSpell(name, element string, spellType SpellType, mpCost, power int) Spell {
	return Spell{
		name:      name,
		element:   element,
		spellType: spellType,
		mpCost:    mpCost,
		power:     power,
	}
}

// NewEffectSpell construye un hechizo de Buff (sobre el lanzador), Debuff o DoT (sobre un
// enemigo): statusKind indica qué StatusEffect aplica y duration cuántos turnos dura.
func NewEffectSpell(name, element string, spellType SpellType, statusKind string, mpCost, power, duration int) Spell {
	return Spell{
		name:       name,
		element:    element,
		spellType:  spellType,
		statusKind: statusKind,
		mpCost:     mpCost,
		power:      power,
		duration:   duration,
	}
}

// NewDrainSpell construye un hechizo de Drenaje: inflige daño mágico normal y además cura
// al lanzador un porcentaje de ese daño (identidad del Nigromante).
func NewDrainSpell(name, element string, mpCost, power, drainPercent int) Spell {
	return Spell{
		name:         name,
		element:      element,
		spellType:    SpellDrain,
		mpCost:       mpCost,
		power:        power,
		drainPercent: drainPercent,
	}
}

// Getters (Encapsulación - Semana 5)
func (s Spell) Name() string         { return s.name }
func (s Spell) Element() string      { return s.element }
func (s Spell) MPCost() int          { return s.mpCost }
func (s Spell) Power() int           { return s.power }
func (s Spell) SpellType() SpellType { return s.spellType }
func (s Spell) StatusKind() string   { return s.statusKind }
func (s Spell) Duration() int        { return s.duration }
func (s Spell) DrainPercent() int    { return s.drainPercent }

// Description retorna una cadena descriptiva para mostrar en menús (Receptor por valor - Semana 4)
func (s Spell) Description() string {
	switch s.spellType {
	case SpellDamage:
		return fmt.Sprintf("%-20s | Tipo: Daño (%-5s)      | Costo MP: %2d | Poder: %d", s.name, s.element, s.mpCost, s.power)
	case SpellHeal:
		return fmt.Sprintf("%-20s | Tipo: Curación         | Costo MP: %2d | Poder: %d", s.name, s.mpCost, s.power)
	case SpellBuff:
		return fmt.Sprintf("%-20s | Tipo: Potenciador      | Costo MP: %2d | +%d (%d turnos)", s.name, s.mpCost, s.power, s.duration)
	case SpellDebuff:
		return fmt.Sprintf("%-20s | Tipo: Debilitador (%-5s) | Costo MP: %2d | -%d (%d turnos)", s.name, s.element, s.mpCost, s.power, s.duration)
	case SpellDoT:
		return fmt.Sprintf("%-20s | Tipo: Daño Continuo (%-5s) | Costo MP: %2d | %d/turno (%d turnos)", s.name, s.element, s.mpCost, s.power, s.duration)
	case SpellDrain:
		return fmt.Sprintf("%-20s | Tipo: Drenaje (%-5s)   | Costo MP: %2d | Poder: %d | Roba %d%% como Vida", s.name, s.element, s.mpCost, s.power, s.drainPercent)
	default:
		return fmt.Sprintf("%-20s | Costo MP: %d", s.name, s.mpCost)
	}
}
