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
	attack     int
	defense    int
	goldReward int
	xpReward   int

	statusEffects []StatusEffect // Efectos de estado activos (Ampliación Pre-Semana 7)
	moves         []EnemyMove    // Poderes especiales y ataques disponibles (Ampliación Pre-Semana 7)

	isBoss  bool // true para encuentros de jefe (ver boss.go)
	enraged bool // true una vez activada la fase de furia (jefes, HP <= 50%)
}

// newEnemyBase aplica el escalamiento por nivel compartido por enemigos comunes y jefes
// (Semana 1 Condicionales / Cálculos)
func newEnemyBase(name, element string, level, baseHP, baseAttack, baseDefense, gold, xp int) *Enemy {
	multiplier := 1.0 + (float64(level-1) * 0.3)
	scaledHP := int(float64(baseHP) * multiplier)

	return &Enemy{
		name:       name,
		element:    element,
		hp:         scaledHP,
		maxHP:      scaledHP,
		attack:     int(float64(baseAttack) * multiplier),
		defense:    int(float64(baseDefense) * multiplier),
		goldReward: int(float64(gold) * multiplier),
		xpReward:   int(float64(xp) * multiplier),
	}
}

// Constructor de Enemigo común, con su moveset de poderes especiales
func NewEnemy(name, element string, level, baseHP, baseAttack, baseDefense, gold, xp int, moves ...EnemyMove) *Enemy {
	e := newEnemyBase(name, element, level, baseHP, baseAttack, baseDefense, gold, xp)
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

// Attack devuelve el ataque base más el modificador de los efectos de estado activos
func (e *Enemy) Attack() int {
	atk := e.attack + sumModifier(e.statusEffects, StatusBuffAttack, StatusDebuffAttack)
	if atk < 1 {
		atk = 1
	}
	return atk
}

// Defense devuelve la defensa base más el modificador de los efectos de estado activos
func (e *Enemy) Defense() int {
	def := e.defense + sumModifier(e.statusEffects, StatusBuffDefense, StatusDebuffDefense)
	if def < 0 {
		def = 0
	}
	return def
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
	return fmt.Sprintf("👾 %s [%s] | HP: %d/%d | ATK: %d | DEF: %d",
		e.name, e.element, e.hp, e.maxHP, e.attack, e.defense)
}

// Map de Constructores de Enemigos (Demostración de Funciones como Valores - Semana 2 y Maps - Semana 3)
// Cada enemigo define su propio moveset: un ataque físico básico (mayor peso) combinado
// con 1-2 poderes especiales (daño mágico elemental, auto-buff o debuff al jugador).
var EnemyBestiary = map[string]func(int) *Enemy{
	"Goblin": func(lvl int) *Enemy {
		return NewEnemy("Goblin del Bosque", ElementEarth, lvl, 45, 12, 3, 20, 35,
			NewAttackMove("Mordisco", MoveKindPhysical, ElementNone, 0, 70),
			NewAttackMove("Lanza Piedras", MoveKindMagic, ElementEarth, 6, 30),
		)
	},
	"Esqueleto": func(lvl int) *Enemy {
		return NewEnemy("Esqueleto Guerrero", ElementDark, lvl, 55, 15, 5, 25, 45,
			NewAttackMove("Tajo Óseo", MoveKindPhysical, ElementNone, 0, 65),
			NewEffectMove("Toque Espectral", MoveKindDebuff, StatusDebuffAttack, ElementNone, 4, 3, 35),
		)
	},
	"Orco": func(lvl int) *Enemy {
		return NewEnemy("Orco Brutal", ElementNone, lvl, 85, 20, 8, 40, 65,
			NewAttackMove("Golpe Brutal", MoveKindPhysical, ElementNone, 0, 75),
			NewEffectMove("Grito de Guerra Orco", MoveKindBuff, StatusBuffAttack, ElementNone, 6, 3, 25),
		)
	},
	"ImpFuego": func(lvl int) *Enemy {
		return NewEnemy("Demonio de Fuego", ElementFire, lvl, 50, 18, 2, 30, 50,
			NewAttackMove("Garra Ardiente", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Bola de Fuego", MoveKindMagic, ElementFire, 8, 30),
			NewEffectMove("Quemadura", MoveKindDebuff, StatusDamageOverTime, ElementFire, 5, 3, 15),
		)
	},
	"EspectroHielo": func(lvl int) *Enemy {
		return NewEnemy("Espectro de Hielo", ElementWater, lvl, 60, 16, 6, 35, 55,
			NewAttackMove("Golpe Fantasmal", MoveKindPhysical, ElementNone, 0, 60),
			NewAttackMove("Ráfaga Helada", MoveKindMagic, ElementWater, 7, 30),
			NewEffectMove("Escarcha Debilitante", MoveKindDebuff, StatusDebuffDefense, ElementWater, 3, 3, 10),
		)
	},
	"GolemPiedra": func(lvl int) *Enemy {
		return NewEnemy("Gólem de Piedra", ElementEarth, lvl, 110, 14, 15, 50, 80,
			NewAttackMove("Puño de Piedra", MoveKindPhysical, ElementNone, 0, 60),
			NewEffectMove("Piel Pétrea", MoveKindBuff, StatusBuffDefense, ElementEarth, 6, 3, 40),
		)
	},
	"HalconViento": func(lvl int) *Enemy {
		return NewEnemy("Halcón de Tormenta", ElementWind, lvl, 40, 22, 4, 30, 50,
			NewAttackMove("Picotazo", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Ráfaga Cortante", MoveKindMagic, ElementWind, 8, 45),
		)
	},
	"MagoOscuro": func(lvl int) *Enemy {
		return NewEnemy("Mago Arcano Oscuro", ElementDark, lvl, 70, 25, 4, 60, 90,
			NewAttackMove("Golpe de Báculo", MoveKindPhysical, ElementNone, 0, 40),
			NewAttackMove("Rayo Oscuro", MoveKindMagic, ElementDark, 10, 35),
			NewEffectMove("Maldición Debilitante", MoveKindDebuff, StatusDebuffAttack, ElementDark, 4, 3, 25),
		)
	},
}

// GetRandomEnemy selecciona un enemigo común aleatorio según el nivel dado.
// Los jefes (ver boss.go) no forman parte de este pool: aparecen mediante ShouldTriggerBoss.
func GetRandomEnemy(playerLevel int) *Enemy {
	keys := []string{"Goblin", "Esqueleto", "Orco", "ImpFuego", "EspectroHielo", "GolemPiedra", "HalconViento", "MagoOscuro"}
	selectedKey := keys[rand.Intn(len(keys))]
	return EnemyBestiary[selectedKey](playerLevel)
}
