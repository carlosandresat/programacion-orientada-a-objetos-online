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
	level      int // Nivel al que se generó esta instancia (Bloque A, Semana 8: ver Bestiary)

	// Estadísticas de combate separadas en Física y Mágica (Ampliación de Estadísticas)
	physicalAttack  int
	magicAttack     int
	physicalDefense int
	magicDefense    int
	speed           int // Decide el orden de turno a partir del Bloque 3 (Semana 6)

	statusEffects []StatusEffect // Efectos de estado activos (Ampliación Pre-Semana 7)
	moves         []EnemyMove    // Poderes especiales y ataques disponibles (Ampliación Pre-Semana 7)

	isBoss bool // true para encuentros de jefe (ver boss.go)

	// phases y phasesTriggered implementan a los jefes multifase (Bloque 9): la lista de
	// cambios de comportamiento por umbral de HP, y qué índices de esa lista ya se
	// dispararon en este combate. Ver models/boss_phase.go.
	phases          []BossPhase
	phasesTriggered []bool

	isElite bool // true si esta instancia salió como variante Élite (Bloque 8)

	// statusResistance multiplica la duración de los efectos de estado recibidos, por
	// StatusEffect.kind (Bloque 8). Un enemigo sin entrada para ese kind no resiste nada
	// (factor implícito 1.0). Los jefes rondan 0.5-0.7 — nunca 0.0, para que ninguno
	// quede inmune de facto al control y soporte.
	statusResistance map[string]float64

	// lootTable son los objetos que este enemigo puede soltar al ser derrotado, cada uno
	// con su propia probabilidad, independiente del Oro y la XP fijos (Bloque 8).
	lootTable []LootEntry
}

// newEnemyBase aplica el escalamiento por nivel compartido por enemigos comunes y jefes
// (Semana 1 Condicionales / Cálculos). La Velocidad queda fuera de este escalado (Bloque
// C.2, Semana 8): es un rasgo fijo de cada criatura, igual que en Character -- antes subía
// con el nivel sin límite (un Goblin a nivel 8 llegaba a Velocidad 27) y con CTB eso
// convertía a cualquier enemigo de nivel alto en una máquina de turnos.
func newEnemyBase(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp int) *Enemy {
	multiplier := 1.0 + (float64(level-1) * 0.3)
	scaledHP := int(float64(baseHP) * multiplier)

	return &Enemy{
		name:            name,
		element:         element,
		hp:              scaledHP,
		maxHP:           scaledHP,
		level:           level,
		physicalAttack:  int(float64(basePhysicalAttack) * multiplier),
		magicAttack:     int(float64(baseMagicAttack) * multiplier),
		physicalDefense: int(float64(basePhysicalDefense) * multiplier),
		magicDefense:    int(float64(baseMagicDefense) * multiplier),
		speed:           baseSpeed,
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
func (e *Enemy) Level() int      { return e.level }
func (e *Enemy) IsAlive() bool   { return e.hp > 0 }
func (e *Enemy) IsBoss() bool    { return e.isBoss }
func (e *Enemy) IsElite() bool   { return e.isElite }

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

// Heal restaura Vida sin superar el máximo. La usan los movimientos de Curar del
// bestiario (Bloque 8) — tanto para curarse a sí mismos como a un aliado de la oleada.
func (e *Enemy) Heal(amount int) {
	e.hp += amount
	if e.hp > e.maxHP {
		e.hp = e.maxHP
	}
}

// Efectos de Estado (Ampliación Pre-Semana 7) — implementan Combatant.
// Reemplazan a los antiguos ReduceDefense/ReduceAttack, que modificaban al
// enemigo de forma permanente sin ninguna expiración.

// AddStatusEffect aplica un efecto de estado sobre el enemigo, acortando su duración
// según la resistencia parcial de este enemigo a ese tipo de efecto (Bloque 8). La
// duración nunca baja de 1 turno: ningún enemigo queda inmune de facto a un efecto.
func (e *Enemy) AddStatusEffect(se StatusEffect) {
	if factor, ok := e.statusResistance[se.kind]; ok && factor > 0 && factor < 1 {
		scaled := int(float64(se.remaining) * factor)
		if scaled < 1 {
			scaled = 1
		}
		se.remaining = scaled
	}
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

// ==================================================
// ÉLITES, RESISTENCIA Y BOTÍN (Bloque 8)
// ==================================================

// MakeElite transforma un enemigo común recién construido en su variante Élite: un
// prefijo en el nombre, +50% en todas sus estadísticas de combate y recompensas, y un
// movimiento extra de refuerzo táctico que su versión base no tiene. La decide
// GetRandomEnemy con ~15% de probabilidad, nunca los jefes.
func (e *Enemy) MakeElite() {
	e.name += " Veterano"
	e.isElite = true

	e.maxHP = int(float64(e.maxHP) * 1.5)
	e.hp = e.maxHP
	e.physicalAttack = int(float64(e.physicalAttack) * 1.5)
	e.magicAttack = int(float64(e.magicAttack) * 1.5)
	e.physicalDefense = int(float64(e.physicalDefense) * 1.5)
	e.magicDefense = int(float64(e.magicDefense) * 1.5)
	e.goldReward = int(float64(e.goldReward) * 1.5)
	e.xpReward = int(float64(e.xpReward) * 1.5)

	e.moves = append(e.moves, NewEffectMove("Instinto de Veterano", MoveKindBuff, StatusBuffPhysicalAttack, ElementNone, 4, 2, 20))
}

// WithStatusResistance encadena la resistencia parcial a efectos de estado (Bloque 8)
// sobre un enemigo recién construido. Ver UniformStatusResistance para el caso común de
// aplicar el mismo factor a todos los tipos de efecto (jefes).
func (e *Enemy) WithStatusResistance(resistance map[string]float64) *Enemy {
	e.statusResistance = resistance
	return e
}

// UniformStatusResistance construye un mapa de resistencia (Bloque 8) que aplica el mismo
// factor a los 12 tipos de efecto de estado del juego, para no tener que enumerarlos uno
// por uno al definir cada jefe. factor debe estar entre 0.5 y 0.7 según el diseño — nunca
// 0.0, para que ningún jefe quede inmune de facto al control y soporte.
func UniformStatusResistance(factor float64) map[string]float64 {
	kinds := []string{
		StatusBuffPhysicalAttack, StatusBuffMagicAttack, StatusBuffPhysicalDefense, StatusBuffMagicDefense,
		StatusDebuffPhysicalAttack, StatusDebuffMagicAttack, StatusDebuffPhysicalDefense, StatusDebuffMagicDefense,
		StatusBuffSpeed, StatusDebuffSpeed, StatusDamageOverTime, StatusStun,
	}
	resistance := make(map[string]float64, len(kinds))
	for _, kind := range kinds {
		resistance[kind] = factor
	}
	return resistance
}

// LootEntry es una entrada de la tabla de botín de un enemigo (Bloque 8): qué objeto
// puede caer y con qué probabilidad (0-100), evaluada de forma independiente del resto
// de entradas y del Oro/XP ya fijos del enemigo.
type LootEntry struct {
	item       Item
	dropChance int
}

// NewLootEntry construye una entrada de botín.
func NewLootEntry(item Item, dropChance int) LootEntry {
	return LootEntry{item: item, dropChance: dropChance}
}

// WithLoot encadena la tabla de botín sobre un enemigo recién construido.
func (e *Enemy) WithLoot(entries ...LootEntry) *Enemy {
	e.lootTable = entries
	return e
}

// RollLoot tira, de forma independiente, cada entrada de la tabla de botín del enemigo y
// retorna los objetos que cayeron (ninguno, uno o varios). La llama game.reportVictory al
// cerrar el combate.
func (e *Enemy) RollLoot() []Item {
	drops := make([]Item, 0)
	for _, entry := range e.lootTable {
		if rand.Intn(100) < entry.dropChance {
			drops = append(drops, entry.item)
		}
	}
	return drops
}

// SummonEsbirro construye el refuerzo débil que trae el Nigromante Menor al usar su
// movimiento de Invocar (Bloque 8). A diferencia del resto del bestiario nace siempre
// igual de fuerte: es un apoyo de oleada, no un enemigo principal que deba escalar con el
// nivel del jugador.
func SummonEsbirro() *Enemy {
	return NewEnemy("Esbirro Óseo", ElementDark, 1, 28, 8, 1, 2, 2, 7, 8, 12,
		NewAttackMove("Zarpazo Óseo", MoveKindPhysical, ElementNone, 0, 100),
	)
}

// SummonedSpecies lista las especies que solo existen como refuerzo invocado en combate
// (Bloque A, Semana 8): no viven en EnemyBestiary (no salen de una exploración) ni en
// BossRoster, pero sí son Inspeccionables y registrables en el Bestiario -- así que
// AllSpeciesNames necesita recorrer esta lista también, o el contador de fichas descubiertas
// puede superar el total de especies conocidas.
var SummonedSpecies = []func() *Enemy{
	SummonEsbirro,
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
		).WithLoot(NewLootEntry(NewItem("Poción de Vida", CategoryConsumable, 30, 20), 25))
	},
	"Esqueleto": func(lvl int) *Enemy {
		return NewEnemy("Esqueleto Guerrero", ElementDark, lvl, 55, 16, 3, 6, 4, 7, 25, 45,
			NewAttackMove("Tajo Óseo", MoveKindPhysical, ElementNone, 0, 65),
			NewEffectMove("Toque Espectral", MoveKindDebuff, StatusDebuffPhysicalAttack, ElementNone, 4, 3, 35),
		).WithLoot(NewLootEntry(NewItem("Poción de Vida", CategoryConsumable, 30, 20), 20))
	},
	"Orco": func(lvl int) *Enemy {
		return NewEnemy("Orco Brutal", ElementNone, lvl, 85, 22, 2, 9, 3, 6, 40, 65,
			NewAttackMove("Golpe Brutal", MoveKindPhysical, ElementNone, 0, 75),
			NewEffectMove("Grito de Guerra Orco", MoveKindBuff, StatusBuffPhysicalAttack, ElementNone, 6, 3, 25),
		).WithLoot(NewLootEntry(NewItem("Super Poción", CategoryConsumable, 80, 50), 15))
	},
	"ImpFuego": func(lvl int) *Enemy {
		return NewEnemy("Demonio de Fuego", ElementFire, lvl, 50, 14, 12, 2, 4, 11, 30, 50,
			NewAttackMove("Garra Ardiente", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Bola de Fuego", MoveKindMagic, ElementFire, 8, 30),
			NewEffectMove("Quemadura", MoveKindDebuff, StatusDamageOverTime, ElementFire, 5, 3, 15),
		).WithLoot(
			NewLootEntry(NewElementalWeapon("Espada Flamante", 20, 150, ElementFire, EffectNone, 0), 8),
			NewLootEntry(NewItem("Elixir de Maná", CategoryConsumable, 20, 25), 15),
		)
	},
	"EspectroHielo": func(lvl int) *Enemy {
		return NewEnemy("Espectro de Hielo", ElementWater, lvl, 60, 10, 14, 4, 8, 9, 35, 55,
			NewAttackMove("Golpe Fantasmal", MoveKindPhysical, ElementNone, 0, 60),
			NewAttackMove("Ráfaga Helada", MoveKindMagic, ElementWater, 7, 30),
			NewEffectMove("Escarcha Debilitante", MoveKindDebuff, StatusDebuffPhysicalDefense, ElementWater, 3, 3, 10),
		).WithLoot(
			NewLootEntry(NewElementalWeapon("Martillo de Escarcha", 18, 160, ElementWater, EffectDebuffAttack, 4), 8),
			NewLootEntry(NewItem("Elixir de Maná", CategoryConsumable, 20, 25), 15),
		)
	},
	"GolemPiedra": func(lvl int) *Enemy {
		return NewEnemy("Gólem de Piedra", ElementEarth, lvl, 110, 15, 2, 18, 6, 7, 50, 80,
			NewAttackMove("Puño de Piedra", MoveKindPhysical, ElementNone, 0, 60),
			NewEffectMove("Piel Pétrea", MoveKindBuff, StatusBuffPhysicalDefense, ElementEarth, 6, 3, 40),
		).WithLoot(NewLootEntry(NewItem("Armadura de Cuero", CategoryArmor, 5, 40), 15))
	},
	"HalconViento": func(lvl int) *Enemy {
		return NewEnemy("Halcón de Tormenta", ElementWind, lvl, 40, 18, 12, 3, 5, 18, 30, 50,
			NewAttackMove("Picotazo", MoveKindPhysical, ElementNone, 0, 55),
			NewAttackMove("Ráfaga Cortante", MoveKindMagic, ElementWind, 8, 45),
		).WithLoot(NewLootEntry(NewElementalWeapon("Arco Tormenta", 16, 170, ElementWind, EffectDrainMP, 5), 8))
	},
	"MagoOscuro": func(lvl int) *Enemy {
		return NewEnemy("Mago Arcano Oscuro", ElementDark, lvl, 70, 8, 22, 3, 9, 8, 60, 90,
			NewAttackMove("Golpe de Báculo", MoveKindPhysical, ElementNone, 0, 40),
			NewAttackMove("Rayo Oscuro", MoveKindMagic, ElementDark, 10, 35),
			NewEffectMove("Maldición Debilitante", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 4, 3, 25),
		).WithLoot(
			NewLootEntry(NewElementalWeapon("Hoja Sangrienta", 15, 180, ElementDark, EffectLifesteal, 20), 8),
			NewLootEntry(NewItem("Gran Elixir Maná", CategoryConsumable, 50, 60), 12),
		)
	},

	// --- Ampliación del bestiario (Bloque 8): cubre los huecos de comportamiento que no
	// existían hasta ahora — cura, invocación, defensa pura y "glass cannon" mágico — y los
	// elementos Ice y Light añadidos en el Bloque 1.
	"SacerdoteCorrupto": func(lvl int) *Enemy {
		return NewEnemy("Sacerdote Corrupto", ElementDark, lvl, 55, 6, 14, 5, 9, 10, 45, 65,
			NewAttackMove("Golpe de Báculo Profano", MoveKindPhysical, ElementNone, 0, 35),
			NewAttackMove("Rayo de Sombra", MoveKindMagic, ElementDark, 8, 25),
			NewHealMove("Plegaria Corrupta", 15, 40),
		).WithLoot(NewLootEntry(NewItem("Elixir de Maná", CategoryConsumable, 20, 25), 25))
	},
	"NigromanteMenor": func(lvl int) *Enemy {
		return NewEnemy("Nigromante Menor", ElementDark, lvl, 50, 5, 12, 4, 7, 8, 50, 70,
			NewAttackMove("Toque Marchito", MoveKindPhysical, ElementNone, 0, 45),
			NewAttackMove("Descarga Umbría", MoveKindMagic, ElementDark, 7, 35),
			NewSummonMove("Invocar Esbirro Óseo", 20),
		).WithLoot(NewLootEntry(NewItem("Poción de Vida", CategoryConsumable, 30, 20), 20))
	},
	"TortugaAcorazada": func(lvl int) *Enemy {
		return NewEnemy("Tortuga Acorazada", ElementEarth, lvl, 130, 10, 2, 22, 14, 6, 55, 60,
			NewAttackMove("Embestida Lenta", MoveKindPhysical, ElementNone, 0, 45),
			NewEffectMove("Caparazón de Piedra", MoveKindBuff, StatusBuffPhysicalDefense, ElementEarth, 10, 4, 40),
			NewEffectMove("Muro Mágico", MoveKindBuff, StatusBuffMagicDefense, ElementEarth, 8, 4, 15),
		).WithLoot(NewLootEntry(NewItem("Armadura de Cuero", CategoryArmor, 5, 40), 15))
	},
	"HechiceroCristal": func(lvl int) *Enemy {
		return NewEnemy("Hechicero de Cristal", ElementIce, lvl, 35, 3, 26, 2, 5, 12, 55, 75,
			NewAttackMove("Latigazo de Escarcha", MoveKindPhysical, ElementNone, 0, 20),
			NewAttackMove("Lanza de Hielo", MoveKindMagic, ElementIce, 14, 55),
			NewEffectMove("Fragmentación Helada", MoveKindDebuff, StatusDebuffMagicDefense, ElementIce, 5, 3, 25),
		).WithLoot(NewLootEntry(NewItem("Elixir de Maná", CategoryConsumable, 20, 25), 20))
	},
	"ElementalEscarcha": func(lvl int) *Enemy {
		return NewEnemy("Elemental de Escarcha", ElementIce, lvl, 65, 12, 15, 6, 10, 9, 45, 60,
			NewAttackMove("Golpe Congelante", MoveKindPhysical, ElementNone, 0, 50),
			NewAttackMove("Ventisca", MoveKindMagic, ElementIce, 9, 35),
			NewEffectMove("Escarcha Ralentizante", MoveKindDebuff, StatusDebuffSpeed, ElementIce, 4, 3, 15),
		).WithLoot(NewLootEntry(NewItem("Poción de Vida", CategoryConsumable, 30, 20), 20))
	},
	"GuardianLuz": func(lvl int) *Enemy {
		return NewEnemy("Guardián de Luz", ElementLight, lvl, 75, 14, 16, 9, 11, 11, 55, 80,
			NewAttackMove("Golpe Radiante", MoveKindPhysical, ElementNone, 0, 40),
			NewAttackMove("Juicio de Luz", MoveKindMagic, ElementLight, 11, 35),
			NewEffectMove("Aura Protectora", MoveKindBuff, StatusBuffPhysicalDefense, ElementLight, 6, 3, 25),
		).WithLoot(NewLootEntry(NewItem("Super Poción", CategoryConsumable, 80, 50), 15))
	},
}

// GetRandomEnemy selecciona un enemigo común aleatorio según el nivel dado. Los jefes
// (ver boss.go) no forman parte de este pool: se eligen desde el menú principal
// "Enfrentar a un Jefe". Con ~15% de probabilidad el enemigo elegido sale como variante
// Élite (Bloque 8: MakeElite).
func GetRandomEnemy(playerLevel int) *Enemy {
	keys := []string{
		"Goblin", "Esqueleto", "Orco", "ImpFuego", "EspectroHielo", "GolemPiedra", "HalconViento", "MagoOscuro",
		"SacerdoteCorrupto", "NigromanteMenor", "TortugaAcorazada", "HechiceroCristal", "ElementalEscarcha", "GuardianLuz",
	}
	selectedKey := keys[rand.Intn(len(keys))]
	enemy := EnemyBestiary[selectedKey](playerLevel)

	if rand.Intn(100) < 15 {
		enemy.MakeElite()
	}

	return enemy
}
