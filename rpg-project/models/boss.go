package models

// ==================================================
// JEFES (Ampliación de Gameplay Pre-Semana 7)
// ==================================================
// Los jefes se eligen desde el menú principal ("Enfrentar a un Jefe"), no
// durante la exploración: cada uno se construye siempre a su propio Nivel
// Recomendado (no al nivel actual del jugador), para que la dificultad de
// cada uno sea consistente y el nivel mostrado en el menú sea información
// real sobre qué tan preparado conviene estar. Siempre pelean en solitario.

// NewBossEnemy construye un enemigo de jefe: mismo escalado por nivel que un enemigo
// común, pero marcado con isBoss=true para habilitar su fase de furia.
func NewBossEnemy(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp int, moves ...EnemyMove) *Enemy {
	e := newEnemyBase(name, element, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp)
	e.moves = moves
	e.isBoss = true
	return e
}

// Enrage activa la fase de furia de un jefe: un buff grande de Ataque Físico y de
// larga duración (99 turnos — en la práctica dura el resto del combate). Se dispara
// una sola vez, cuando el jefe cae al 50% de su HP máximo o menos (ver combat.go).
func (e *Enemy) Enrage() {
	if e.enraged {
		return
	}
	e.enraged = true
	e.AddStatusEffect(NewStatusEffect("Furia Dracónica", StatusBuffPhysicalAttack, e.element, 12, 99))
}

// BossEntry describe una entrada del roster de jefes: su nombre para mostrar en el
// menú, elemento, nivel recomendado y la función que lo construye a ese nivel fijo.
type BossEntry struct {
	Name             string
	Element          string
	RecommendedLevel int
	Profile          string // breve descripción de estilo de combate, para el menú
	Build            func() *Enemy
}

// BossRoster — pool de jefes disponibles desde el menú "Enfrentar a un Jefe",
// ordenado de más fácil a más difícil. Es un slice (no un map) para conservar un
// orden estable al listarlo.
var BossRoster = []BossEntry{
	{
		Name: "Gólem Primigenio", Element: ElementEarth, RecommendedLevel: 2,
		Profile: "Tanque lento y resistente — buen primer jefe",
		Build: func() *Enemy {
			return NewBossEnemy("Gólem Primigenio", ElementEarth, 2, 140, 16, 2, 20, 6, 5, 80, 120,
				NewAttackMove("Golpe Sísmico", MoveKindPhysical, ElementNone, 0, 55),
				NewEffectMove("Piel de Piedra Ancestral", MoveKindBuff, StatusBuffPhysicalDefense, ElementEarth, 8, 3, 30),
				NewAttackMove("Lanzazo de Tierra", MoveKindMagic, ElementEarth, 8, 15),
			)
		},
	},
	{
		Name: "Rey de los Huesos", Element: ElementDark, RecommendedLevel: 4,
		Profile: "Híbrido físico/mágico no-muerto",
		Build: func() *Enemy {
			return NewBossEnemy("Rey de los Huesos", ElementDark, 4, 170, 20, 16, 10, 8, 9, 130, 180,
				NewAttackMove("Tajo del Rey Caído", MoveKindPhysical, ElementNone, 0, 40),
				NewAttackMove("Rayo Umbrío", MoveKindMagic, ElementDark, 12, 35),
				NewEffectMove("Maldición Real", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 5, 3, 25),
			)
		},
	},
	{
		Name: "Coloso de Tormenta", Element: ElementWind, RecommendedLevel: 6,
		Profile: "Rápido y agresivo, puede aturdirte",
		Build: func() *Enemy {
			return NewBossEnemy("Coloso de Tormenta", ElementWind, 6, 190, 26, 14, 9, 7, 16, 180, 240,
				NewAttackMove("Embiste de Tormenta", MoveKindPhysical, ElementNone, 0, 40),
				NewAttackMove("Descarga de Rayo", MoveKindMagic, ElementWind, 14, 35),
				NewEffectMove("Rugido Ensordecedor", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 25),
			)
		},
	},
	{
		Name: "Leviatán de las Profundidades", Element: ElementWater, RecommendedLevel: 8,
		Profile: "Muy resistente, ofensiva mágica pesada",
		Build: func() *Enemy {
			return NewBossEnemy("Leviatán de las Profundidades", ElementWater, 8, 260, 16, 26, 12, 16, 7, 240, 320,
				NewAttackMove("Coletazo Abisal", MoveKindPhysical, ElementNone, 0, 30),
				NewAttackMove("Torrente Profundo", MoveKindMagic, ElementWater, 20, 45),
				NewEffectMove("Escamas Abisales", MoveKindBuff, StatusBuffMagicDefense, ElementWater, 10, 3, 25),
			)
		},
	},
	{
		Name: "Gran Dragón Carmesí", Element: ElementFire, RecommendedLevel: 10,
		Profile: "Jefe final: equilibrado y letal, con fase de furia",
		Build: func() *Enemy {
			return NewBossEnemy("Gran Dragón Carmesí", ElementFire, 10, 180, 26, 22, 12, 10, 12, 150, 200,
				NewAttackMove("Garra Feroz", MoveKindPhysical, ElementNone, 0, 40),
				NewAttackMove("Aliento de Fuego", MoveKindMagic, ElementFire, 18, 35),
				NewEffectMove("Rugido Aterrador", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 15),
				NewEffectMove("Escamas Endurecidas", MoveKindBuff, StatusBuffPhysicalDefense, ElementFire, 6, 3, 10),
			)
		},
	},
}
