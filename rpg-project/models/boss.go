package models

// ==================================================
// JEFES (Ampliación de Gameplay Pre-Semana 7)
// ==================================================
// Los jefes ya no se mezclan en el pool aleatorio de GetRandomEnemy: aparecen como
// encuentro garantizado cuando ShouldTriggerBoss lo indica, y siempre pelean en
// solitario (nunca forman parte de un grupo de "oleada").

// NewBossEnemy construye un enemigo de jefe: mismo escalado por nivel que un enemigo
// común, pero marcado con isBoss=true para habilitar su fase de furia.
func NewBossEnemy(name, element string, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, gold, xp int, moves ...EnemyMove) *Enemy {
	e := newEnemyBase(name, element, level, baseHP, basePhysicalAttack, baseMagicAttack, basePhysicalDefense, baseMagicDefense, gold, xp)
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

// BossBestiary — mismo patrón que EnemyBestiary (Semana 2 Funciones como Valores),
// pero exclusivo para encuentros de jefe.
var BossBestiary = map[string]func(int) *Enemy{
	"Dragón": func(lvl int) *Enemy {
		return NewBossEnemy("Gran Dragón Carmesí", ElementFire, lvl, 180, 26, 22, 12, 10, 150, 200,
			NewAttackMove("Garra Feroz", MoveKindPhysical, ElementNone, 0, 40),
			NewAttackMove("Aliento de Fuego", MoveKindMagic, ElementFire, 18, 35),
			NewEffectMove("Rugido Aterrador", MoveKindDebuff, StatusStun, ElementNone, 0, 1, 15),
			NewEffectMove("Escamas Endurecidas", MoveKindBuff, StatusBuffPhysicalDefense, ElementFire, 6, 3, 10),
		)
	},
}

// GetBossEncounter selecciona el jefe correspondiente al nivel del jugador.
// Por ahora solo existe el Dragón, pero el mapa está listo para agregar más jefes.
func GetBossEncounter(level int) *Enemy {
	return BossBestiary["Dragón"](level)
}

// ShouldTriggerBoss decide si la próxima exploración debe ser un encuentro de jefe
// garantizado en vez de una tirada normal: el jugador debe haber alcanzado al menos
// el nivel 3 y haber completado 5 encuentros comunes desde el último jefe.
func ShouldTriggerBoss(player *Character) bool {
	return player.Level() >= 3 && player.EncountersSinceBoss() >= 5
}
