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

	// Riesgo/recompensa (Bloque 5): habilidades cuyo verdadero costo no es el Maná sino
	// algo táctico -- Vida propia, una estadística propia anulada, o una apuesta directa.
	SpellRiskyPhysical SpellType = "RiskyPhysical" // Daño físico duplicado, autolesión (Filo Sangriento)
	SpellRiskyMagic    SpellType = "RiskyMagic"    // Daño mágico enorme, anula la Def. Mágica propia (Canalización Arcana)
	SpellHPToMP        SpellType = "HPToMP"        // Convierte Vida propia en Maná 2:1 (Pacto Oscuro)
	SpellGamble        SpellType = "Gamble"        // 50% daño triple / 50% fallo total (Todo o Nada)

	// SpellRevive (Bloque B, Semana 8): revive a un aliado caído con un % de su Vida
	// máxima, a costo de Maná muy alto. Exclusivo de Mago Blanco y Paladín.
	SpellRevive SpellType = "Revive"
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
	// EnemyMove (models/enemy_move.go). RiskyMagic reutiliza duration para los turnos que
	// dura la Defensa Mágica propia anulada tras lanzarlo.
	statusKind string
	duration   int

	// drainPercent solo aplica a Drain: qué porcentaje del daño infligido se convierte
	// en curación para el lanzador.
	drainPercent int

	// targetsAll marca un hechizo de Área (Bloque 5): en vez de pedir un único objetivo,
	// golpea a todos los enemigos vivos a ~60% de potencia. Da sentido táctico a las
	// oleadas de varios enemigos.
	targetsAll bool

	// selfHPPercent solo aplica a RiskyPhysical: qué porcentaje de la Vida máxima del
	// lanzador se autoinfligen como costo del golpe (Filo Sangriento).
	selfHPPercent int

	// hpCost solo aplica a HPToMP: cuánta Vida consume el hechizo. La conversión a Maná
	// es siempre 2:1 (razón fija del Pacto Oscuro), así que no hace falta otro campo.
	hpCost int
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

// NewRiskyPhysicalSpell construye un hechizo de Riesgo/Recompensa físico: golpea con el
// Ataque Físico del lanzador (no el Mágico, a diferencia del resto de hechizos) al doble
// de potencia, y le autoinflige selfHPPercent% de su Vida máxima como costo del golpe
// (identidad del Warrior: Filo Sangriento).
func NewRiskyPhysicalSpell(name, element string, mpCost, power, selfHPPercent int) Spell {
	return Spell{
		name:          name,
		element:       element,
		spellType:     SpellRiskyPhysical,
		mpCost:        mpCost,
		power:         power,
		selfHPPercent: selfHPPercent,
	}
}

// NewRiskyMagicSpell construye un hechizo de Riesgo/Recompensa mágico: daño mágico
// elevado que, tras lanzarlo, anula la Defensa Mágica propia durante `duration` turnos
// (identidad del Mago Negro: Canalización Arcana).
func NewRiskyMagicSpell(name, element string, mpCost, power, duration int) Spell {
	return Spell{
		name:      name,
		element:   element,
		spellType: SpellRiskyMagic,
		mpCost:    mpCost,
		power:     power,
		duration:  duration,
	}
}

// NewHPToMPSpell construye un hechizo que convierte Vida en Maná a razón 2:1: consume
// hpCost puntos de Vida y restaura hpCost/2 de Maná. No tiene costo de Maná propio -- el
// costo es la Vida misma (identidad del Nigromante: Pacto Oscuro).
func NewHPToMPSpell(name string, hpCost int) Spell {
	return Spell{
		name:      name,
		element:   ElementNone,
		spellType: SpellHPToMP,
		hpCost:    hpCost,
	}
}

// NewGambleSpell construye un hechizo de apuesta: 50% de probabilidad de infligir daño
// físico triple, 50% de fallar por completo (identidad del Rogue: Todo o Nada).
func NewGambleSpell(name, element string, mpCost, power int) Spell {
	return Spell{
		name:      name,
		element:   element,
		spellType: SpellGamble,
		mpCost:    mpCost,
		power:     power,
	}
}

// NewReviveSpell construye un hechizo de resurrección (Bloque B, Semana 8): revive a un
// aliado caído con hpPercent% de su Vida máxima. Reutiliza el campo `power` existente para
// guardar ese porcentaje -- no necesita statusKind, duration ni ningún otro campo especial.
func NewReviveSpell(name, element string, mpCost, hpPercent int) Spell {
	return Spell{
		name:      name,
		element:   element,
		spellType: SpellRevive,
		mpCost:    mpCost,
		power:     hpPercent,
	}
}

// WithAreaEffect marca un hechizo como de Área (Bloque 5): golpeará a todos los enemigos
// vivos a ~60% de potencia en vez de a un único objetivo elegido. Se aplica como
// modificador tras construir el hechizo con cualquiera de los New* de arriba (receptor por
// valor: retorna una copia, no muta el original), para no multiplicar constructores.
func (s Spell) WithAreaEffect() Spell {
	s.targetsAll = true
	return s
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
func (s Spell) TargetsAll() bool     { return s.targetsAll }
func (s Spell) SelfHPPercent() int   { return s.selfHPPercent }
func (s Spell) HPCost() int          { return s.hpCost }

// Description retorna una cadena descriptiva para mostrar en menús (Receptor por valor - Semana 4)
func (s Spell) Description() string {
	if s.targetsAll {
		return s.baseDescription() + " | 🌪️ ÁREA (~60% a todos)"
	}
	return s.baseDescription()
}

// baseDescription arma la descripción propia de cada SpellType, antes de que Description
// le añada el sufijo de Área si corresponde.
func (s Spell) baseDescription() string {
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
	case SpellRiskyPhysical:
		return fmt.Sprintf("%-20s | Tipo: Riesgo Físico (%-5s) | Costo MP: %2d | Poder: %d x2 | Autolesión: %d%% Vida máx.", s.name, s.element, s.mpCost, s.power, s.selfHPPercent)
	case SpellRiskyMagic:
		return fmt.Sprintf("%-20s | Tipo: Riesgo Mágico (%-5s) | Costo MP: %2d | Poder: %d | Def. Mágica a 0 (%d turnos)", s.name, s.element, s.mpCost, s.power, s.duration)
	case SpellHPToMP:
		return fmt.Sprintf("%-20s | Tipo: Pacto de Vida    | Costo: %d Vida → %d Maná", s.name, s.hpCost, s.hpCost/2)
	case SpellGamble:
		return fmt.Sprintf("%-20s | Tipo: Apuesta (%-5s)   | Costo MP: %2d | 50%% Poder: %d x3 / 50%% Fallo total", s.name, s.element, s.mpCost, s.power)
	case SpellRevive:
		return fmt.Sprintf("%-20s | Tipo: Resurrección     | Costo MP: %2d | Revive con %d%% de Vida", s.name, s.mpCost, s.power)
	default:
		return fmt.Sprintf("%-20s | Costo MP: %d", s.name, s.mpCost)
	}
}
