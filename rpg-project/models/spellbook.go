package models

// ==================================================
// CATÁLOGO DE HECHIZOS Y APRENDIZAJE POR NIVEL (Bloque 4)
// ==================================================
// El kit inicial de cada clase (Nivel 1) sigue viviendo en class.go, vía BuildSpells.
// Aquí está lo que resuelve el hueco histórico del proyecto: el arsenal mágico ya NO se
// queda congelado tras la creación del personaje. Cada clase tiene su propia progresión
// de hechizos que se desbloquean automáticamente al subir de nivel (ver
// Character.levelUp en character.go), cubriendo los 7 elementos y los 6 SpellType.
//
// LevelSpell asocia un hechizo con el nivel exacto en el que una clase lo aprende.
type LevelSpell struct {
	Level int
	Spell Spell
}

// SpellBook — progresión mágica de cada clase (Semana 3 Maps + Semana 3 Slices de Structs).
// Ejemplo de escalado de poder pedido por el diseño: el Mago Negro pasa de "Chispa de
// Fuego" (Nivel 1, en class.go) a "Bola de Fuego" (Nivel 6) y finalmente "Infierno"
// (Nivel 10) — el mismo elemento, cada vez más fuerte.
var SpellBook = map[string][]LevelSpell{
	"Warrior": {
		{Level: 4, Spell: NewEffectSpell("Grito Intimidante", ElementNone, SpellDebuff, StatusDebuffPhysicalDefense, 8, 6, 3)},
		{Level: 8, Spell: NewEffectSpell("Furia Berserker", ElementNone, SpellBuff, StatusBuffPhysicalAttack, 12, 16, 4)},
		// Riesgo/recompensa (Bloque 5): daño físico x2 a costa de 15% de la Vida máxima propia.
		{Level: 10, Spell: NewRiskyPhysicalSpell("Filo Sangriento", ElementNone, 10, 20, 15)},
	},
	"Rogue": {
		{Level: 4, Spell: NewEffectSpell("Veneno de Sombra", ElementDark, SpellDoT, StatusDamageOverTime, 10, 12, 3)},
		{Level: 8, Spell: NewSpell("Emboscada Letal", ElementDark, SpellDamage, 14, 55)},
		// Riesgo/recompensa (Bloque 5): apuesta 50/50 entre daño físico triple o fallo total.
		{Level: 10, Spell: NewGambleSpell("Todo o Nada", ElementNone, 12, 25)},
	},
	"Paladín": {
		{Level: 4, Spell: NewEffectSpell("Bendición Mayor", ElementLight, SpellBuff, StatusBuffPhysicalDefense, 12, 10, 4)},
		{Level: 8, Spell: NewSpell("Resplandor Divino", ElementLight, SpellHeal, 22, 40)},
		// Área (Bloque 5): golpea a toda la oleada de enemigos a ~60% de potencia.
		{Level: 8, Spell: NewSpell("Juicio Colectivo", ElementLight, SpellDamage, 18, 30).WithAreaEffect()},
		// Resurrección (Bloque B, Semana 8): nivel alto y costo de Maná muy alto a
		// propósito, refuerza el nicho de soporte del Paladín junto al Mago Blanco.
		{Level: 12, Spell: NewReviveSpell("Juramento de Luz", ElementLight, 40, 70)},
	},
	"Mago Blanco": {
		{Level: 4, Spell: NewEffectSpell("Escudo Sagrado", ElementLight, SpellBuff, StatusBuffMagicDefense, 14, 10, 4)},
		{Level: 8, Spell: NewSpell("Restauración Total", ElementLight, SpellHeal, 24, 55)},
		// Resurrección (Bloque B, Semana 8): nivel medio, costo de Maná muy alto -- la
		// primera clase de soporte en tener acceso a revivir en pleno combate.
		{Level: 10, Spell: NewReviveSpell("Reliquia de Vida", ElementLight, 35, 50)},
	},
	"Mago Negro": {
		{Level: 4, Spell: NewSpell("Corriente Oceánica", ElementWater, SpellDamage, 10, 32)},
		{Level: 6, Spell: NewSpell("Bola de Fuego", ElementFire, SpellDamage, 8, 35)},
		{Level: 10, Spell: NewSpell("Infierno", ElementFire, SpellDamage, 16, 60)},
		// Riesgo/recompensa (Bloque 5): daño mágico enorme, pero anula la Def. Mágica
		// propia durante 2 turnos -- el "de cristal" queda aún más expuesto.
		{Level: 12, Spell: NewRiskyMagicSpell("Canalización Arcana", ElementFire, 20, 70, 2)},
		// Área (Bloque 5): golpea a toda la oleada de enemigos a ~60% de potencia.
		{Level: 8, Spell: NewSpell("Lluvia de Meteoros", ElementFire, SpellDamage, 18, 34).WithAreaEffect()},
	},
	"Nigromante": {
		{Level: 4, Spell: NewEffectSpell("Plaga Corrosiva", ElementDark, SpellDoT, StatusDamageOverTime, 11, 14, 3)},
		{Level: 8, Spell: NewDrainSpell("Absorción Vital", ElementDark, 16, 45, 60)},
		// Riesgo/recompensa (Bloque 5): convierte Vida en Maná a razón 2:1, sin gastar
		// Maná propio -- el costo real es la Vida, la estadística más baja del Nigromante.
		{Level: 10, Spell: NewHPToMPSpell("Pacto Oscuro", 30)},
		// Área (Bloque 5): DoT que golpea a toda la oleada de enemigos a ~60% de potencia.
		{Level: 6, Spell: NewEffectSpell("Plaga Extendida", ElementDark, SpellDoT, StatusDamageOverTime, 14, 10, 3).WithAreaEffect()},
	},
	"Cazador": {
		{Level: 4, Spell: NewEffectSpell("Trampa de Raíces", ElementEarth, SpellDebuff, StatusDebuffPhysicalDefense, 9, 8, 3)},
		{Level: 8, Spell: NewSpell("Vendaval Cortante", ElementWind, SpellDamage, 12, 42)},
	},
}

// LearnSpellsForLevel retorna los hechizos que la clase dada aprende exactamente al
// alcanzar `level` (puede ser ninguno). La llama Character.levelUp cada vez que un
// personaje sube de nivel.
func LearnSpellsForLevel(class string, level int) []Spell {
	spells := make([]Spell, 0)
	for _, entry := range SpellBook[class] {
		if entry.Level == level {
			spells = append(spells, entry.Spell)
		}
	}
	return spells
}

// FindTaughtSpell busca por nombre un hechizo del SpellBook de una clase. Lo usan los
// Grimorios de la tienda (ver GetTomeCatalog en item.go) para enseñar el mismo hechizo
// que normalmente se aprendería al subir de nivel, sin duplicar su definición.
func FindTaughtSpell(class, name string) (Spell, bool) {
	for _, entry := range SpellBook[class] {
		if entry.Spell.Name() == name {
			return entry.Spell, true
		}
	}
	return Spell{}, false
}
