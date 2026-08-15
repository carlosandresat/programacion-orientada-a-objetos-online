package models

import "sort"

// ==================================================
// BESTIARIO (Bloque A — Semana 8)
// ==================================================
//
// Antes de este bloque, StartCombat regalaba elemento y estadísticas completas de cada
// enemigo apenas empezaba el combate (ver Enemy.StatusString en enemy.go), lo que anulaba
// la habilidad Inspeccionar. Ahora esa información solo se revela inspeccionando, y queda
// registrada aquí para no tener que volver a inspeccionar al mismo enemigo dos veces.

// BestiaryEntry es la ficha completa de un enemigo, capturada la primera vez que se lo
// Inspecciona en combate (ver game.executeInspect). Las debilidades elementales no se
// guardan como campo: se derivan en el momento con GetWeaknesses(Element), igual que ya
// hace Inspeccionar.
type BestiaryEntry struct {
	Name            string
	Element         string
	PhysicalAttack  int
	MagicAttack     int
	PhysicalDefense int
	MagicDefense    int
	Speed           int
	Moves           []EnemyMove
}

// Bestiary registra, por nombre de enemigo, la ficha capturada al inspeccionarlo. Vive en
// el Party y se persiste (ver BestiaryEntryDTO en savegame.go).
type Bestiary struct {
	entries map[string]BestiaryEntry
}

// NewBestiary crea un bestiario vacío.
func NewBestiary() *Bestiary {
	return &Bestiary{entries: make(map[string]BestiaryEntry)}
}

// Record captura la ficha del enemigo dado bajo su nombre. Si ya estaba registrado no lo
// sobreescribe y devuelve false, para que quien llama pueda avisar que no aporta nada nuevo.
func (b *Bestiary) Record(e *Enemy) bool {
	if _, known := b.entries[e.Name()]; known {
		return false
	}
	b.entries[e.Name()] = BestiaryEntry{
		Name:            e.Name(),
		Element:         e.Element(),
		PhysicalAttack:  e.PhysicalAttack(),
		MagicAttack:     e.MagicAttack(),
		PhysicalDefense: e.PhysicalDefense(),
		MagicDefense:    e.MagicDefense(),
		Speed:           e.Speed(),
		Moves:           append([]EnemyMove(nil), e.Moves()...),
	}
	return true
}

// IsKnown indica si ya se registró una ficha para ese nombre de enemigo.
func (b *Bestiary) IsKnown(name string) bool {
	_, known := b.entries[name]
	return known
}

// Entry devuelve la ficha guardada de ese enemigo, si existe.
func (b *Bestiary) Entry(name string) (BestiaryEntry, bool) {
	entry, ok := b.entries[name]
	return entry, ok
}

// Entries devuelve todas las fichas registradas, en un slice (para persistencia y listados).
func (b *Bestiary) Entries() []BestiaryEntry {
	entries := make([]BestiaryEntry, 0, len(b.entries))
	for _, entry := range b.entries {
		entries = append(entries, entry)
	}
	return entries
}

// Count devuelve cuántas especies distintas se han registrado.
func (b *Bestiary) Count() int { return len(b.entries) }

// AllSpeciesNames devuelve, ordenado alfabéticamente, el nombre de combate de todas las
// especies del juego (enemigos comunes de EnemyBestiary + jefes de BossRoster), para que el
// menú de Bestiario pueda listar también los huecos sin descubrir como "???".
func AllSpeciesNames() []string {
	names := make([]string, 0, len(EnemyBestiary)+len(BossRoster))
	for _, build := range EnemyBestiary {
		names = append(names, build(1).Name())
	}
	for _, boss := range BossRoster {
		names = append(names, boss.Name)
	}
	sort.Strings(names)
	return names
}
