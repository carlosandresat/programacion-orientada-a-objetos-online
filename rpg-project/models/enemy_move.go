package models

import "math/rand"

// ==================================================
// MOVIMIENTOS DE ENEMIGOS (Ampliación de Gameplay Pre-Semana 7)
// ==================================================

// Tipos de movimiento de enemigo
const (
	MoveKindPhysical = "Physical" // Ataque físico simple
	MoveKindMagic    = "Magic"    // Ataque mágico elemental
	MoveKindBuff     = "Buff"     // El enemigo se aplica un efecto a sí mismo
	MoveKindDebuff   = "Debuff"   // El enemigo aplica un efecto al jugador (incluye DoT y Aturdimiento)
	MoveKindHeal     = "Heal"     // El enemigo cura al aliado con menos Vida de la oleada, incluido él mismo (Bloque 8)
	MoveKindSummon   = "Summon"   // El enemigo invoca un aliado adicional a la oleada (Bloque 8)
)

// EnemyMove representa una acción disponible en el "moveset" de un enemigo.
// Cada turno, el enemigo elige uno de sus movimientos según su peso relativo (weight).
type EnemyMove struct {
	name       string
	kind       string
	element    string
	statusKind string // solo para Buff/Debuff: qué StatusEffect aplica
	power      int    // daño (Physical/Magic) o magnitud del efecto (Buff/Debuff)
	duration   int    // solo para Buff/Debuff: turnos de duración
	weight     int    // peso relativo para la selección aleatoria ponderada
}

// NewAttackMove construye un movimiento de ataque (Physical o Magic)
func NewAttackMove(name, kind, element string, power, weight int) EnemyMove {
	return EnemyMove{name: name, kind: kind, element: element, power: power, weight: weight}
}

// NewEffectMove construye un movimiento de Buff (sobre sí mismo) o Debuff (sobre el jugador)
func NewEffectMove(name, kind, statusKind, element string, magnitude, duration, weight int) EnemyMove {
	return EnemyMove{
		name: name, kind: kind, statusKind: statusKind, element: element,
		power: magnitude, duration: duration, weight: weight,
	}
}

// NewHealMove construye un movimiento de Curar (Bloque 8): restaura `power` puntos de
// Vida al aliado de la oleada con menor porcentaje de Vida (puede ser el propio enemigo).
func NewHealMove(name string, power, weight int) EnemyMove {
	return EnemyMove{name: name, kind: MoveKindHeal, power: power, weight: weight}
}

// NewSummonMove construye un movimiento de Invocar (Bloque 8): trae un aliado adicional
// a la oleada (ver models.SummonEsbirro y game.enemyTurn).
func NewSummonMove(name string, weight int) EnemyMove {
	return EnemyMove{name: name, kind: MoveKindSummon, weight: weight}
}

func (m EnemyMove) Name() string       { return m.name }
func (m EnemyMove) Kind() string       { return m.kind }
func (m EnemyMove) Element() string    { return m.element }
func (m EnemyMove) StatusKind() string { return m.statusKind }
func (m EnemyMove) Power() int         { return m.power }
func (m EnemyMove) Duration() int      { return m.duration }
func (m EnemyMove) Weight() int        { return m.weight }

// chooseWeightedMove selecciona un movimiento al azar respetando los pesos relativos
// del moveset (mismo patrón de math/rand que ya usa GetRandomEnemy).
func chooseWeightedMove(moves []EnemyMove) EnemyMove {
	totalWeight := 0
	for _, move := range moves {
		totalWeight += move.weight
	}

	roll := rand.Intn(totalWeight)
	cumulative := 0
	for _, move := range moves {
		cumulative += move.weight
		if roll < cumulative {
			return move
		}
	}

	return moves[len(moves)-1] // fallback de seguridad, no debería alcanzarse
}
