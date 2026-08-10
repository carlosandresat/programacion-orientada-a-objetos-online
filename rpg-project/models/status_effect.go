package models

import "fmt"

// ==================================================
// EFECTOS DE ESTADO (Ampliación de Gameplay Pre-Semana 7)
// ==================================================

// Tipos de efecto de estado. Ataque y Defensa se separan en Física/Mágica
// (Ampliación de Estadísticas) para que cada buff/debuff sea explícito sobre
// cuál de las 4 estadísticas de combate afecta.
const (
	StatusBuffPhysicalAttack    = "BuffPhysicalAttack"    // Aumenta el Ataque Físico temporalmente
	StatusBuffMagicAttack       = "BuffMagicAttack"       // Aumenta el Ataque Mágico temporalmente
	StatusBuffPhysicalDefense   = "BuffPhysicalDefense"   // Aumenta la Defensa Física temporalmente
	StatusBuffMagicDefense      = "BuffMagicDefense"      // Aumenta la Defensa Mágica temporalmente
	StatusDebuffPhysicalAttack  = "DebuffPhysicalAttack"  // Reduce el Ataque Físico temporalmente
	StatusDebuffMagicAttack     = "DebuffMagicAttack"     // Reduce el Ataque Mágico temporalmente
	StatusDebuffPhysicalDefense = "DebuffPhysicalDefense" // Reduce la Defensa Física temporalmente
	StatusDebuffMagicDefense    = "DebuffMagicDefense"    // Reduce la Defensa Mágica temporalmente
	StatusBuffSpeed             = "BuffSpeed"             // Aumenta la Velocidad temporalmente
	StatusDebuffSpeed           = "DebuffSpeed"           // Reduce la Velocidad temporalmente
	StatusDamageOverTime        = "DamageOverTime"        // Daño repetido cada turno (quemadura, veneno)
	StatusStun                  = "Stun"                  // Impide actuar durante el turno

	// Bonos persistentes de exploración (Bloque 11, ver game/exploration.go): se acumulan en
	// Party.pendingBuffs y se conceden a todo el party al iniciar el próximo combate.
	StatusManaRegen        = "ManaRegen"        // Regenera Maná al inicio de cada turno propio ("Buen Presagio")
	StatusFirstStrikeBonus = "FirstStrikeBonus" // Duplica el daño del próximo golpe ofensivo ("Sigilo")
)

// StatusEffect representa un efecto temporal aplicado sobre un Combatant (Character o Enemy)
type StatusEffect struct {
	name      string
	kind      string
	element   string // usado como "sabor" elemental en DoT (ej. Quemadura = Fire)
	magnitude int    // puntos de ATK/DEF/daño según el kind
	remaining int    // turnos restantes
}

// NewStatusEffect construye un nuevo efecto de estado con su duración inicial
func NewStatusEffect(name, kind, element string, magnitude, duration int) StatusEffect {
	return StatusEffect{
		name:      name,
		kind:      kind,
		element:   element,
		magnitude: magnitude,
		remaining: duration,
	}
}

func (s StatusEffect) Name() string        { return s.name }
func (s StatusEffect) Kind() string        { return s.kind }
func (s StatusEffect) Element() string     { return s.element }
func (s StatusEffect) Magnitude() int      { return s.magnitude }
func (s StatusEffect) RemainingTurns() int { return s.remaining }

// tickDown reduce en un turno la duración restante (helper no exportado)
func (s *StatusEffect) tickDown() {
	s.remaining--
}

func (s StatusEffect) expired() bool {
	return s.remaining <= 0
}

// tickStatusEffects es la lógica compartida que aplican Character y Enemy:
// reduce la duración de cada efecto, aplica daño de DoT vía takeDamage,
// elimina los efectos expirados y retorna mensajes descriptivos.
func tickStatusEffects(effects []StatusEffect, ownerName string, takeDamage func(int)) ([]StatusEffect, []string) {
	messages := make([]string, 0)
	alive := make([]StatusEffect, 0, len(effects))

	for _, effect := range effects {
		if effect.kind == StatusDamageOverTime {
			takeDamage(effect.magnitude)
			messages = append(messages, fmt.Sprintf("🔥 %s sufre %d de daño por [%s]!", ownerName, effect.magnitude, effect.name))
		}

		effect.tickDown()
		if effect.expired() {
			messages = append(messages, fmt.Sprintf("⏳ El efecto [%s] sobre %s ha terminado.", effect.name, ownerName))
		} else {
			alive = append(alive, effect)
		}
	}

	return alive, messages
}

// sumModifier suma la magnitud de todos los efectos activos de un kind dado
// (positivo para buffs, negativo para debuffs, según cómo se construyó el efecto).
func sumModifier(effects []StatusEffect, buffKind, debuffKind string) int {
	total := 0
	for _, effect := range effects {
		switch effect.kind {
		case buffKind:
			total += effect.magnitude
		case debuffKind:
			total -= effect.magnitude
		}
	}
	return total
}

// hasStatusKind indica si existe al menos un efecto activo del kind indicado
func hasStatusKind(effects []StatusEffect, kind string) bool {
	for _, effect := range effects {
		if effect.kind == kind {
			return true
		}
	}
	return false
}
