package models

import (
	"fmt"
	"math/rand"
)

// Enemy representa a un oponente en combate (Semana 4 Structs)
type Enemy struct {
	name       string // Campos privados/no exportados (Semana 5 Encapsulación)
	element    string
	hp         int
	maxHP      int
	goldReward int
	xpReward   int

	// Estadísticas de combate separadas en Física y Mágica (Ampliación de Estadísticas)
	physicalAttack  int
	magicAttack     int
	physicalDefense int
	magicDefense    int
	speed           int // Decide el orden de turno a partir del Bloque 3 (Semana 6)

	statusEffects []StatusEffect // Efectos de estado activos (Ampliación Pre-Semana 7)
	moves         []EnemyMove    // Poderes especiales y ataques disponibles (Ampliación Pre-Semana 7)

	isBoss  bool // true para encuentros de jefe (ver boss.go)
	enraged bool // true una vez activada la fase de furia (jefes, HP <= 50%)
}

// newEnemyBase aplica el escalamiento por nivel compartido por enemigos comunes y jefes
// (Semana 1 Condicionales / Cálculos)
func newEnemyBase(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp int) *Enemy {
	multiplier := 1.0 + (float64(level-1) * 0.3)
	scaledHP := int(float64(baseHP) * multiplier)

	return &Enemy{
		name:            name,
		element:         element,
		hp:              scaledHP,
		maxHP:           scaledHP,
		physicalAttack:  int(float64(basePhysicalAttack) * multiplier),
		magicAttack:     int(float64(baseMagicAttack) * multiplier),
		physicalDefense: int(float64(basePhysicalDefense) * multiplier),
		magicDefense:    int(float64(baseMagicDefense) * multiplier),
		speed:           int(float64(baseSpeed) * multiplier),
		goldReward:      int(float64(gold) * multiplier),
		xpReward:        int(float64(xp) * multiplier),
	}
}

// Constructor de Enemigo común, con su moveset de poderes especiales
func NewEnemy(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp int, moves ...EnemyMove) *Enemy {
	e := newEnemyBase(name, element, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp)
	e.moves = moves
	return e
}

// Getters (Semana 5 Encapsulación)
func (e *Enemy) Name() string    { return e.name }
func (e *Enemy) Element() string { return e.element }
func (e *Enemy) HP() int         { return e.hp }
func (e *Enemy) MaxHP() int      { return e.maxHP }
func (e *Enemy) GoldReward() int { return e.goldReward }
func (e *Enemy) XPReward() int   { return e.xpReward }
func (e *Enemy) IsAlive() bool   { return e.hp > 0 }
func (e *Enemy) IsBoss() bool    { return e.isBoss }
func (e *Enemy) IsEnraged() bool { return e.enraged }

// PhysicalAttack devuelve el Ataque Físico base más el modificador de los efectos de estado activos
func (e *Enemy) PhysicalAttack() int {
	atk := e.physicalAttack + sumModifier(e.statusEffects, StatusBuffPhysicalAttack, StatusDebuffPhysicalAttack)
	if atk < 1 {
		atk = 1
	}
	return atk
}

// MagicAttack devuelve el Ataque Mágico base más el modificador de los efectos de estado activos
func (e *Enemy) MagicAttack() int {
	atk := e.magicAttack + sumModifier(e.statusEffects, StatusBuffMagicAttack, StatusDebuffMagicAttack)
	if atk < 1 {
		atk = 1
	}
	return atk
}

// PhysicalDefense devuelve la Defensa Física base más el modificador de los efectos de estado activos
func (e *Enemy) PhysicalDefense() int {
	def := e.physicalDefense + sumModifier(e.statusEffects, StatusBuffPhysicalDefense, StatusDebuffPhysicalDefense)
	if def < 0 {
		def = 0
	}
	return def
}

// MagicDefense devuelve la Defensa Mágica base más el modificador de los efectos de estado activos
func (e *Enemy) MagicDefense() int {
	def := e.magicDefense + sumModifier(e.statusEffects, StatusBuffMagicDefense, StatusDebuffMagicDefense)
	if def < 0 {
		def = 0
	}
	return def
}

// Speed devuelve la Velocidad base más el modificador de los efectos de estado activos.
// Todavía no decide el orden de turno (eso llega en el Bloque 3).
func (e *Enemy) Speed() int {
	spd := e.speed + sumModifier(e.statusEffects, StatusBuffSpeed, StatusDebuffSpeed)
	if spd < 1 {
		spd = 1
	}
	return spd
}

// Métodos de Modificación / Mutación (Receptor por puntero - Semana 4)
func (e *Enemy) TakeDamage(amount int) {
	e.hp -= amount
	if e.hp < 0 {
		e.hp = 0
	}
}

// Efectos de Estado (Ampliación Pre-Semana 7) — implementan Combatant.
// Reemplazan a los antiguos ReduceDefense/ReduceAttack, que modificaban al
// enemigo de forma permanente sin ninguna expiración.

func (e *Enemy) AddStatusEffect(se StatusEffect) {
	e.statusEffects = append(e.statusEffects, se)
}

func (e *Enemy) StatusEffects() []StatusEffect {
	return e.statusEffects
}

func (e *Enemy) TickStatusEffects() []string {
	updated, messages := tickStatusEffects(e.statusEffects, e.name, e.TakeDamage)
	e.statusEffects = updated
	return messages
}

func (e *Enemy) HasStatus(kind string) bool {
	return hasStatusKind(e.statusEffects, kind)
}

// Poderes Especiales y Ataques (Ampliación Pre-Semana 7)

// Moves devuelve el moveset completo del enemigo
func (e *Enemy) Moves() []EnemyMove {
	return e.moves
}

// ChooseMove selecciona al azar (ponderado por peso) el movimiento que el enemigo
// usará en su turno, de entre su ataque físico básico y sus poderes especiales.
func (e *Enemy) ChooseMove() EnemyMove {
	return chooseWeightedMove(e.moves)
}

// StatusString muestra información básica del enemigo
func (e *Enemy) StatusString() string {
	return fmt.Sprintf("👾 %s [%s] | HP: %d/%d | ATK Fís: %d | ATK Mág: %d | DEF Fís: %d | DEF Mág: %d | VEL: %d",
		e.name, e.element, e.hp, e.maxHP, e.physicalAttack, e.magicAttack, e.physicalDefense, e.magicDefense, e.speed)
}

// Map de Constructores de Enemigos (Demostración de Funciones como Valores - Semana 2 y Maps - Semana 3)
// Cada enemigo define su propio moveset: un ataque físico básico (mayor peso) combinado
// con 1-2 poderes especiales (daño mágico elemental, auto-buff o debuff al jugador), y su
// propia repartición de Ataque/Defensa Física y Mágica acorde a su temática.
var EnemyBestiary = map[string]func(int) *Enemy{
	"Goblin": func(lvl int) *Enemy {
		return NewEnemy("Goblin del Bosque", ElementEarth, lvl, 45, 13, 4, 4, 2, 9, 20, 35,
			NewAttackMove("Mordisco", MoveKindPhysical, ElementNone, 0, 70),
			NewAttackMove("Lanza Piedras", MoveKindMagic, ElementEarth, 6, 30),
		)
	},
	"Esqueleto": func(lvl int) *Enemy {
		return NewEnemy("Esqueleto Guerrero", ElementDark, lvl, 55, 16, 3, 6, 4, 7, 25, 45,
			NewAttackMove("Tajo Óseo", MoveKindPhysical, ElementNone, 0, 65),
			NewEffectMove("Toque Espectral", MoveKindDebuff, StatusDebuffPhysicalAttack, ElementNone, 4, 3, 35),
		)
	},
	"Orco": func(lvl int) *Enemy {
		return NewEnemy("Orco Brutal", ElementNone, lvl, 85, 22, 2, 9, 3, 6, 40, 65,
			NewAttackMove("Golpe Brutal", MoveKindPhysical, ElementNone, 0, 75),
			NewEffectMove("Grito de Guerra Orco", MoveKindBuff, StatusBuffPhysicalAttack, ElementNone, 6, 3, 25),
		)
	},
	"ImpFuego": func(lvl int) *Enemy {
		return NewEnemy("Demonio de Fuego", ElementFire, lvl, 50, 14, 12, 2, 4, 11, 30, 50,
			NewAttackMove("Garra Ardiente", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Bola de Fuego", MoveKindMagic, ElementFire, 8, 30),
			NewEffectMove("Quemadura", MoveKindDebuff, StatusDamageOverTime, ElementFire, 5, 3, 15),
		)
	},
	"EspectroHielo": func(lvl int) *Enemy {
		return NewEnemy("Espectro de Hielo", ElementWater, lvl, 60, 10, 14, 4, 8, 9, 35, 55,
			NewAttackMove("Golpe Fantasmal", MoveKindPhysical, ElementNone, 0, 60),
			NewAttackMove("Ráfaga Helada", MoveKindMagic, ElementWater, 7, 30),
			NewEffectMove("Escarcha Debilitante", MoveKindDebuff, StatusDebuffPhysicalDefense, ElementWater, 3, 3, 10),
		)
	},
	"GolemPiedra": func(lvl int) *Enemy {
		return NewEnemy("Gólem de Piedra", ElementEarth, lvl, 110, 15, 2, 18, 6, 5, 50, 80,
			NewAttackMove("Puño de Piedra", MoveKindPhysical, ElementNone, 0, 60),
			NewEffectMove("Piel Pétrea", MoveKindBuff, StatusBuffPhysicalDefense, ElementEarth, 6, 3, 40),
		)
	},
	"HalconViento": func(lvl int) *Enemy {
		return NewEnemy("Halcón de Tormenta", ElementWind, lvl, 40, 18, 12, 3, 5, 18, 30, 50,
			NewAttackMove("Picotazo", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Ráfaga Cortante", MoveKindMagic, ElementWind, 8, 45),
		)
	},
	"MagoOscuro": func(lvl int) *Enemy {
		return NewEnemy("Mago Arcano Oscuro", ElementDark, lvl, 70, 8, 22, 3, 9, 8, 60, 90,
			NewAttackMove("Golpe de Báculo", MoveKindPhysical, ElementNone, 0, 40),
			NewAttackMove("Rayo Oscuro", MoveKindMagic, ElementDark, 10, 35),
			NewEffectMove("Maldición Debilitante", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 4, 3, 25),
		)
	},
}

// GetRandomEnemy selecciona un enemigo común aleatorio según el nivel dado.
// Los jefes (ver boss.go) no forman parte de este pool: se eligen desde el menú
// principal "Enfrentar a un Jefe".
func GetRandomEnemy(playerLevel int) *Enemy {
	keys := []string{"Goblin", "Esqueleto", "Orco", "ImpFuego", "EspectroHielo", "GolemPiedra", "HalconViento", "MagoOscuro"}
	selectedKey := keys[rand.Intn(len(keys))]
	return EnemyBestiary[selectedKey](playerLevel)
}
