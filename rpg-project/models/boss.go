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
// común, pero marcado con isBoss=true para habilitar sus fases (Bloque 9, ver
// boss_phase.go y WithPhases).
func NewBossEnemy(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp int, moves ...EnemyMove) *Enemy {
	e := newEnemyBase(name, element, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, baseSpeed, gold, xp)
	e.moves = moves
	e.isBoss = true
	return e
}

// tomeByName busca en el catálogo de Grimorios (Bloque 4, ver GetTomeCatalog en item.go)
// el que tiene ese nombre exacto. Los jefes lo usan para armar su botín (Bloque 8) sin
// duplicar la definición del hechizo que enseña.
func tomeByName(name string) (Item, bool) {
	for _, tome := range GetTomeCatalog() {
		if tome.Name() == name {
			return tome, true
		}
	}
	return Item{}, false
}

// bossLoot arma la tabla de botín de un jefe (Bloque 8): siempre suelta el/los Grimorios
// pedidos por nombre, con hechizos raros y potentes que en la tienda cuestan mucho más.
func bossLoot(tomeNames ...string) []LootEntry {
	entries := make([]LootEntry, 0, len(tomeNames))
	for _, name := range tomeNames {
		if tome, ok := tomeByName(name); ok {
			entries = append(entries, NewLootEntry(tome, 100))
		}
	}
	return entries
}

// BossEntry describe una entrada del roster de jefes: su nombre para mostrar en el
// menú, elemento, nivel recomendado y la función que lo construye a ese nivel fijo.
type BossEntry struct {
	Name             string
	Element          string
	RecommendedLevel int
	Profile          string // breve descripción de estilo de combate, para el menú

	// RecommendedComposition es la pista de composición de party (Bloque 9): qué tipo de
	// personajes conviene llevar, más allá del nivel — algunos jefes están diseñados para
	// que ciertas composiciones no puedan ganar, así que esto no es solo un consejo, es
	// información necesaria para no perder tiempo con un party mal armado.
	RecommendedComposition string

	Build func() *Enemy
}

// BossRoster — pool de jefes disponibles desde el menú "Enfrentar a un Jefe",
// ordenado de más fácil a más difícil. Es un slice (no un map) para conservar un
// orden estable al listarlo.
//
// Diseño anti-solo (Bloque 9): a partir de aquí varios jefes están construidos a propósito
// para que ciertas composiciones de party NO puedan ganar sin importar cuánto se grindee —
// obligan a variar de clases, no solo a subir de nivel. RecommendedComposition documenta
// esa exigencia en el menú.
var BossRoster = []BossEntry{
	{
		Name: "Gólem Primigenio", Element: ElementEarth, RecommendedLevel: 2,
		Profile:                "Tanque lento y resistente — buen primer jefe",
		RecommendedComposition: "Cualquier composición funciona — pensado para probar al party por primera vez.",
		Build: func() *Enemy {
			return NewBossEnemy("Gólem Primigenio", ElementEarth, 2, 140, 16, 2, 20, 6, 10, 80, 120,
				NewAttackMove("Golpe Sísmico", MoveKindPhysical, ElementNone, 0, 55),
				NewEffectMove("Piel de Piedra Ancestral", MoveKindBuff, StatusBuffPhysicalDefense, ElementEarth, 8, 3, 30),
				NewAttackMove("Lanzazo de Tierra", MoveKindMagic, ElementEarth, 8, 15),
			).WithStatusResistance(UniformStatusResistance(0.5)).
				// Pluma de Fénix (Bloque B, Semana 8): todos los jefes pueden soltarla, además
				// de sus Grimorios habituales.
				WithLoot(append(bossLoot("Grimorio: Furia Berserker"), NewLootEntry(NewPhoenixFeather(), 15))...).
				// Multifase (Bloque 9): una sola fase de flavor para el primer jefe del
				// juego — demuestra el mecanismo sin castigar a un party novato.
				WithPhases(
					NewBossPhase(50, "🪨 ¡El núcleo del Gólem Primigenio se expone y su piel se endurece aún más!").
						WithPhaseBuff("Núcleo Expuesto", StatusBuffPhysicalDefense, ElementEarth, 8, 99),
				)
		},
	},
	{
		Name: "Rey de los Huesos", Element: ElementDark, RecommendedLevel: 4,
		Profile:                "Híbrido físico/mágico no-muerto que se regenera con las almas caídas",
		RecommendedComposition: "Necesita magia de Luz (Paladín o Mago Blanco) — sin ella se regenera más rápido de lo que el party puede desgastarlo.",
		Build: func() *Enemy {
			return NewBossEnemy("Rey de los Huesos", ElementDark, 4, 260, 20, 18, 12, 10, 11, 150, 220,
				NewAttackMove("Tajo del Rey Caído", MoveKindPhysical, ElementNone, 0, 40),
				NewAttackMove("Rayo Umbrío", MoveKindMagic, ElementDark, 12, 35),
				NewEffectMove("Maldición Real", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 5, 3, 25),
			).WithStatusResistance(UniformStatusResistance(0.6)).
				WithLoot(append(bossLoot("Grimorio: Absorción Vital", "Grimorio: Emboscada Letal"), NewLootEntry(NewPhoenixFeather(), 15))...).
				// Diseño anti-solo: al 65% empieza a curarse por sí solo. Como Dark solo es
				// débil (x2) contra Luz (ver elements.go), cualquier otro elemento apenas
				// alcanza a compensar esa curación — sin daño de Luz la pelea se alarga
				// indefinidamente.
				WithPhases(
					NewBossPhase(65, "👑 ¡El Rey de los Huesos comienza a devorar las almas caídas para sanar sus heridas! Sin daño de Luz, esta pelea es un pozo sin fondo.",
						NewAttackMove("Tajo del Rey Caído", MoveKindPhysical, ElementNone, 0, 35),
						NewAttackMove("Rayo Umbrío", MoveKindMagic, ElementDark, 12, 30),
						NewEffectMove("Maldición Real", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 5, 3, 20),
						NewHealMove("Banquete de Almas", 30, 15),
					),
					NewBossPhase(30, "💀 ¡El Rey de los Huesos entra en furia! Su magia oscura se vuelve devastadora.",
						NewAttackMove("Tajo del Rey Caído", MoveKindPhysical, ElementNone, 0, 25),
						NewAttackMove("Rayo Umbrío", MoveKindMagic, ElementDark, 12, 40),
						NewEffectMove("Maldición Real", MoveKindDebuff, StatusDebuffMagicAttack, ElementDark, 5, 3, 15),
						NewHealMove("Banquete de Almas", 30, 20),
					).WithPhaseBuff("Corona de Huesos Ardientes", StatusBuffMagicAttack, ElementDark, 14, 99),
				)
		},
	},
	{
		Name: "Coloso de Tormenta", Element: ElementWind, RecommendedLevel: 6,
		Profile:                "Rápido y agresivo, con daño sostenido brutal",
		RecommendedComposition: "Exige curación cada ronda (Mago Blanco o Paladín) — sin sanar de forma sostenida, el desgaste acaba con el party antes de derribarlo.",
		Build: func() *Enemy {
			return NewBossEnemy("Coloso de Tormenta", ElementWind, 6, 190, 30, 18, 9, 7, 16, 200, 260,
				NewAttackMove("Embiste de Tormenta", MoveKindPhysical, ElementNone, 0, 40),
				NewAttackMove("Descarga de Rayo", MoveKindMagic, ElementWind, 14, 35),
				NewEffectMove("Rugido Ensordecedor", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 25),
			).WithStatusResistance(UniformStatusResistance(0.55)).
				WithLoot(append(bossLoot("Grimorio: Vendaval Cortante"), NewLootEntry(NewPhoenixFeather(), 20))...).
				// Diseño anti-solo: el daño por turno solo escala a partir de aquí. Un party
				// sin sanación sostenida se va desangrando ronda a ronda sin margen para
				// recuperarse.
				WithPhases(
					NewBossPhase(60, "🌪️ ¡El Coloso empieza a invocar rayos en cadena, golpeando cada vez con más violencia!",
						NewAttackMove("Embiste de Tormenta", MoveKindPhysical, ElementNone, 0, 30),
						NewAttackMove("Descarga de Rayo", MoveKindMagic, ElementWind, 14, 30),
						NewEffectMove("Rugido Ensordecedor", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 20),
						NewAttackMove("Tormenta Eléctrica", MoveKindMagic, ElementWind, 18, 20),
					),
					NewBossPhase(25, "⚡ ¡El Coloso entra en el Ojo de la Tormenta! Sus golpes ahora son letales sin sanación constante.").
						WithPhaseBuff("Ojo de la Tormenta", StatusBuffPhysicalAttack, ElementWind, 16, 99),
				)
		},
	},
	{
		Name: "Leviatán de las Profundidades", Element: ElementWater, RecommendedLevel: 8,
		Profile:                "Muralla física casi impenetrable con ofensiva mágica devastadora",
		RecommendedComposition: "Requiere daño mágico (Mago Negro, Nigromante o Mago Blanco) — su Defensa Física es casi impenetrable, un party solo físico no lo raspa.",
		Build: func() *Enemy {
			// Diseño anti-solo: Defensa Física altísima + Defensa Mágica baja, a propósito
			// (ver Decisiones de diseño del Bloque 9) — un party 100% físico apenas hace 1 de
			// daño por golpe contra este muro, sin importar cuánto grindee.
			return NewBossEnemy("Leviatán de las Profundidades", ElementWater, 8, 260, 10, 28, 30, 8, 10, 240, 320,
				NewAttackMove("Coletazo Abisal", MoveKindPhysical, ElementNone, 0, 25),
				NewAttackMove("Torrente Profundo", MoveKindMagic, ElementWater, 20, 45),
				NewEffectMove("Escamas Abisales", MoveKindBuff, StatusBuffPhysicalDefense, ElementWater, 10, 3, 20),
			).WithStatusResistance(UniformStatusResistance(0.65)).
				// El botín incluye, además de los Grimorios habituales, una probabilidad de
				// soltar el accesorio Legendario "Corazón del Leviatán" (Bloque 10): los
				// Legendarios solo caen de jefes, nunca se venden en la tienda.
				WithLoot(append(bossLoot("Grimorio: Restauración Total", "Grimorio: Resplandor Divino"),
					NewLootEntry(NewLegendaryLeviathanHeart(), 30), NewLootEntry(NewPhoenixFeather(), 20))...).
				WithPhases(
					NewBossPhase(55, "🌊 ¡El Leviatán abre una fosa abisal! Su ofensiva mágica se vuelve aplastante.",
						NewAttackMove("Coletazo Abisal", MoveKindPhysical, ElementNone, 0, 20),
						NewAttackMove("Torrente Profundo", MoveKindMagic, ElementWater, 20, 40),
						NewEffectMove("Escamas Abisales", MoveKindBuff, StatusBuffPhysicalDefense, ElementWater, 10, 3, 15),
						NewAttackMove("Fosa Abisal", MoveKindMagic, ElementWater, 26, 25),
					),
					NewBossPhase(25, "🌊 ¡El Leviatán entra en ira abisal! Su ataque mágico se dispara.").
						WithPhaseBuff("Ira Abisal", StatusBuffMagicAttack, ElementWater, 14, 99),
				)
		},
	},
	{
		Name: "Gran Dragón Carmesí", Element: ElementFire, RecommendedLevel: 10,
		Profile:                "Jefe final: pelea físico y escala a un infierno mágico multifase",
		RecommendedComposition: "Exige daño sostenido y curación constante (Mago Blanco o Paladín) — sin sanar cada ronda, el party no aguanta sus fases finales.",
		Build: func() *Enemy {
			// Multifase de ejemplo del diseño (Bloque 9): pelea puramente físico al empezar,
			// al 70% añade Aliento de Fuego, y al 35% entra en furia y usa Rugido Aterrador
			// con mucha más frecuencia.
			return NewBossEnemy("Gran Dragón Carmesí", ElementFire, 10, 180, 26, 22, 12, 10, 14, 150, 200,
				NewAttackMove("Garra Feroz", MoveKindPhysical, ElementNone, 0, 70),
				NewEffectMove("Escamas Endurecidas", MoveKindBuff, StatusBuffPhysicalDefense, ElementFire, 6, 3, 30),
			).WithStatusResistance(UniformStatusResistance(0.7)).
				// El botín incluye, además del Grimorio, una probabilidad de soltar el arma
				// Legendaria "Colmillo del Dragón Carmesí" (Bloque 10): los Legendarios solo
				// caen de jefes, nunca se venden en la tienda.
				WithLoot(append(bossLoot("Grimorio: Infierno"), NewLootEntry(NewLegendaryDragonFang(), 30), NewLootEntry(NewPhoenixFeather(), 25))...).
				WithPhases(
					NewBossPhase(70, "🔥 ¡El Gran Dragón Carmesí despliega su Aliento de Fuego! Ya no basta con resistir sus garras.",
						NewAttackMove("Garra Feroz", MoveKindPhysical, ElementNone, 0, 45),
						NewEffectMove("Escamas Endurecidas", MoveKindBuff, StatusBuffPhysicalDefense, ElementFire, 6, 3, 15),
						NewAttackMove("Aliento de Fuego", MoveKindMagic, ElementFire, 18, 40),
					),
					NewBossPhase(35, "🔥🔥 ¡El Gran Dragón Carmesí entra en FURIA! Su Rugido Aterrador ahora es mucho más frecuente.",
						NewAttackMove("Garra Feroz", MoveKindPhysical, ElementNone, 0, 25),
						NewAttackMove("Aliento de Fuego", MoveKindMagic, ElementFire, 18, 35),
						NewEffectMove("Rugido Aterrador", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 40),
					).WithPhaseBuff("Furia Dracónica", StatusBuffPhysicalAttack, ElementFire, 12, 99),
				)
		},
	},
}
