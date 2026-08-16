package models

import (
	"fmt"
	"strings"
	"time"
)

// ==================================================
// GUARDADO Y CARGA DE PARTIDA (SERIALIZACIÓN EJEMPLO — adelanto de Semana 8)
// ==================================================
//
// SERIALIZACIÓN EJEMPLO: este archivo es el ejemplo central para la clase de Serialización.
// Todos los structs del juego (Character, Item, Spell, Quest, StatusEffect, Party, Roster)
// tienen sus campos NO exportados (encapsulación, Semana 5) — encoding/json solo puede
// leer/escribir campos EXPORTADOS, así que un json.Marshal(character) directo produciría
// literalmente "{}". La solución, y el patrón que vale la pena mostrar en clase, es un DTO
// (Data Transfer Object): un struct paralelo, exportado, con tags `json:"..."`, más un par
// de métodos de conversión (toDTO / toX) que sí pueden tocar los campos privados porque
// viven en este mismo paquete `models`. La encapsulación de cara al resto del programa no
// se rompe: nada fuera de este archivo necesita saber que estos DTOs existen.
//
// El otro obstáculo real está en Character.triggers: CombatTrigger.Effect es un
// func(ctx *TriggerContext) string (ver models/trigger.go), y una función — con su closure
// capturando variables — no se puede serializar de ninguna forma. Por eso CharacterDTO NO
// guarda los triggers: guarda appliedTalents (el historial de qué talento se eligió, ya
// 100% serializable) y, al reconstruir el Character, se llama a
// Character.RebuildTriggersFromTalents() para recrearlos desde cero.

// SaveFormatVersion identifica la versión del formato de guardado. Si el formato cambia en
// el futuro (ej. al desplegar online, Semana 8), esto permite detectar un archivo viejo y
// decidir cómo migrarlo en vez de fallar en silencio.
const SaveFormatVersion = 1

// SaveGame es la partida completa que se escribe en un archivo saves/slotN.json.
type SaveGame struct {
	Version int       `json:"version"`
	SavedAt time.Time `json:"savedAt"`

	Roster []CharacterDTO `json:"roster"`

	// PartyIndices son posiciones dentro de Roster, no una copia de los personajes: Party y
	// Roster comparten los mismos *Character en memoria (hay comparaciones por puntero en
	// party.go y main.go), así que guardar el party como una lista aparte de personajes
	// crearía copias y rompería esas comparaciones al cargar. Guardando índices, ambos
	// vuelven a apuntar exactamente al mismo objeto reconstruido.
	PartyIndices []int `json:"partyIndices"`

	Bag          []ItemDTO         `json:"bag"`
	Gold         int               `json:"gold"`
	PendingBuffs []StatusEffectDTO `json:"pendingBuffs"`

	// Bestiary guarda las fichas de enemigo ya Inspeccionadas (Bloque A, Semana 8).
	Bestiary []BestiaryEntryDTO `json:"bestiary"`
}

// CharacterDTO es el espejo exportado y serializable de Character.
type CharacterDTO struct {
	Name  string `json:"name"`
	Class string `json:"class"`

	Level    int `json:"level"`
	XP       int `json:"xp"`
	XPToNext int `json:"xpToNext"`

	HP    int `json:"hp"`
	MaxHP int `json:"maxHP"`
	MP    int `json:"mp"`
	MaxMP int `json:"maxMP"`

	PhysicalAttack  int `json:"physicalAttack"`
	MagicAttack     int `json:"magicAttack"`
	PhysicalDefense int `json:"physicalDefense"`
	MagicDefense    int `json:"magicDefense"`
	Speed           int `json:"speed"`

	Weapon    *ItemDTO `json:"weapon,omitempty"`
	Armor     *ItemDTO `json:"armor,omitempty"`
	Accessory *ItemDTO `json:"accessory,omitempty"`

	Spells        []SpellDTO        `json:"spells"`
	StatusEffects []StatusEffectDTO `json:"statusEffects"`

	// Triggers deliberadamente ausente: ver la nota SERIALIZACIÓN EJEMPLO arriba. Se
	// reconstruyen desde AppliedTalents al cargar.
	PendingTalentPoints int            `json:"pendingTalentPoints"`
	AppliedTalents      []TalentOption `json:"appliedTalents"`

	BloodthirstPercent  int `json:"bloodthirstPercent"`
	FleetFootedPercent  int `json:"fleetFootedPercent"`
	StatusDurationBonus int `json:"statusDurationBonus"`
	GoldBonusPercent    int `json:"goldBonusPercent"`

	Quests            []QuestDTO `json:"quests"`
	StarterKitGranted bool       `json:"starterKitGranted"`
}

// ItemDTO es el espejo exportado de Item. Se guarda el ítem completo por valor (no solo su
// nombre) porque no todo ítem existe en un catálogo reconstruible: los legendarios de botín
// de jefe y las recompensas de misión se crean ad-hoc y no viven en GetShopCatalog ni en
// GetTomeCatalog.
type ItemDTO struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Value       int      `json:"value"`
	Price       int      `json:"price"`
	Element     string   `json:"element"`
	EffectType  string   `json:"effectType"`
	EffectValue int      `json:"effectValue"`
	Rarity      string   `json:"rarity"`
	TomeClass   string   `json:"tomeClass,omitempty"`
	TomeSpell   SpellDTO `json:"tomeSpell,omitempty"`
}

// SpellDTO es el espejo exportado de Spell.
type SpellDTO struct {
	Name      string    `json:"name"`
	Element   string    `json:"element"`
	MPCost    int       `json:"mpCost"`
	Power     int       `json:"power"`
	SpellType SpellType `json:"spellType"`

	StatusKind string `json:"statusKind,omitempty"`
	Duration   int    `json:"duration,omitempty"`

	DrainPercent  int  `json:"drainPercent,omitempty"`
	TargetsAll    bool `json:"targetsAll,omitempty"`
	SelfHPPercent int  `json:"selfHPPercent,omitempty"`
	HPCost        int  `json:"hpCost,omitempty"`
}

// QuestDTO es el espejo exportado de Quest.
type QuestDTO struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	TargetEnemy string   `json:"targetEnemy,omitempty"`
	Required    int      `json:"required"`
	Progress    int      `json:"progress"`
	RewardGold  int      `json:"rewardGold"`
	RewardItem  *ItemDTO `json:"rewardItem,omitempty"`
	Completed   bool     `json:"completed"`
	Claimed     bool     `json:"claimed"`
}

// StatusEffectDTO es el espejo exportado de StatusEffect.
type StatusEffectDTO struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Element   string `json:"element"`
	Magnitude int    `json:"magnitude"`
	Remaining int    `json:"remaining"`
}

// EnemyMoveDTO es el espejo exportado de EnemyMove (solo se usa hoy dentro de
// BestiaryEntryDTO; el DTO de Enemy en sí llega con el Bloque D).
type EnemyMoveDTO struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Element    string `json:"element"`
	StatusKind string `json:"statusKind"`
	Power      int    `json:"power"`
	Duration   int    `json:"duration"`
	Weight     int    `json:"weight"`
}

// BestiaryEntryDTO es el espejo exportado de BestiaryEntry. SeenAtLevel puede faltar en un
// save anterior a este campo -- el cero valor de JSON para un int ausente es 0, que ya se lee
// como "nivel desconocido" (ningún enemigo real nace a nivel 0), así que no hace falta subir
// SaveFormatVersion por este cambio.
type BestiaryEntryDTO struct {
	Name            string         `json:"name"`
	Element         string         `json:"element"`
	PhysicalAttack  int            `json:"physicalAttack"`
	MagicAttack     int            `json:"magicAttack"`
	PhysicalDefense int            `json:"physicalDefense"`
	MagicDefense    int            `json:"magicDefense"`
	Speed           int            `json:"speed"`
	Moves           []EnemyMoveDTO `json:"moves"`
	SeenAtLevel     int            `json:"seenAtLevel"`
}

// EnemyDTO es el espejo exportado y serializable de Enemy (Bloque D, Semana 8): hasta ahora
// no hacía falta -- ningún combate se guardaba a mitad de pelea -- pero CombatState (ver
// models/combat_state.go) necesita poder describirse por completo, jefes multifase
// incluidos, para dejar de depender de la consola.
type EnemyDTO struct {
	Name       string `json:"name"`
	Element    string `json:"element"`
	HP         int    `json:"hp"`
	MaxHP      int    `json:"maxHP"`
	GoldReward int    `json:"goldReward"`
	XPReward   int    `json:"xpReward"`
	Level      int    `json:"level"`

	PhysicalAttack  int `json:"physicalAttack"`
	MagicAttack     int `json:"magicAttack"`
	PhysicalDefense int `json:"physicalDefense"`
	MagicDefense    int `json:"magicDefense"`
	Speed           int `json:"speed"`

	StatusEffects []StatusEffectDTO `json:"statusEffects,omitempty"`
	Moves         []EnemyMoveDTO    `json:"moves,omitempty"`

	IsBoss  bool `json:"isBoss,omitempty"`
	IsElite bool `json:"isElite,omitempty"`

	// Phases/PhasesTriggered solo aplican a jefes (Bloque 9): qué fases quedan por
	// disparar en un combate ya en curso.
	Phases          []BossPhaseDTO `json:"phases,omitempty"`
	PhasesTriggered []bool         `json:"phasesTriggered,omitempty"`

	StatusResistance map[string]float64 `json:"statusResistance,omitempty"`
	LootTable        []LootEntryDTO     `json:"lootTable,omitempty"`
}

// BossPhaseDTO es el espejo exportado de BossPhase. Moves ausente (nil) significa "conserva
// el moveset actual" -- se preserva esa distinción entre nil y slice vacío en toBossPhase.
type BossPhaseDTO struct {
	Threshold int              `json:"threshold"`
	Message   string           `json:"message"`
	Moves     []EnemyMoveDTO   `json:"moves,omitempty"`
	Buff      *StatusEffectDTO `json:"buff,omitempty"`
}

// LootEntryDTO es el espejo exportado de LootEntry.
type LootEntryDTO struct {
	Item       ItemDTO `json:"item"`
	DropChance int     `json:"dropChance"`
}

// ==================================================
// Conversiones Item / Spell / Quest / StatusEffect
// ==================================================

func (i Item) toDTO() ItemDTO {
	return ItemDTO{
		Name: i.name, Category: i.category, Value: i.value, Price: i.price,
		Element: i.element, EffectType: i.effectType, EffectValue: i.effectValue,
		Rarity: i.rarity, TomeClass: i.tomeClass, TomeSpell: i.tomeSpell.toDTO(),
	}
}

func (dto ItemDTO) toItem() Item {
	return Item{
		name: dto.Name, category: dto.Category, value: dto.Value, price: dto.Price,
		element: dto.Element, effectType: dto.EffectType, effectValue: dto.EffectValue,
		rarity: dto.Rarity, tomeClass: dto.TomeClass, tomeSpell: dto.TomeSpell.toSpell(),
	}
}

// itemPtrToDTO / itemPtrFromDTO manejan el equipo, que es *Item nilable (arma/armadura/
// accesorio vacíos), a diferencia del Item por valor de dentro de un Grimorio.
func itemPtrToDTO(item *Item) *ItemDTO {
	if item == nil {
		return nil
	}
	dto := item.toDTO()
	return &dto
}

func itemPtrFromDTO(dto *ItemDTO) *Item {
	if dto == nil {
		return nil
	}
	item := dto.toItem()
	return &item
}

func (s Spell) toDTO() SpellDTO {
	return SpellDTO{
		Name: s.name, Element: s.element, MPCost: s.mpCost, Power: s.power, SpellType: s.spellType,
		StatusKind: s.statusKind, Duration: s.duration, DrainPercent: s.drainPercent,
		TargetsAll: s.targetsAll, SelfHPPercent: s.selfHPPercent, HPCost: s.hpCost,
	}
}

func (dto SpellDTO) toSpell() Spell {
	return Spell{
		name: dto.Name, element: dto.Element, mpCost: dto.MPCost, power: dto.Power, spellType: dto.SpellType,
		statusKind: dto.StatusKind, duration: dto.Duration, drainPercent: dto.DrainPercent,
		targetsAll: dto.TargetsAll, selfHPPercent: dto.SelfHPPercent, hpCost: dto.HPCost,
	}
}

func (q Quest) toDTO() QuestDTO {
	return QuestDTO{
		Name: q.name, Description: q.description, TargetEnemy: q.targetEnemy,
		Required: q.required, Progress: q.progress, RewardGold: q.rewardGold,
		RewardItem: itemPtrToDTO(q.rewardItem), Completed: q.completed, Claimed: q.claimed,
	}
}

func (dto QuestDTO) toQuest() Quest {
	return Quest{
		name: dto.Name, description: dto.Description, targetEnemy: dto.TargetEnemy,
		required: dto.Required, progress: dto.Progress, rewardGold: dto.RewardGold,
		rewardItem: itemPtrFromDTO(dto.RewardItem), completed: dto.Completed, claimed: dto.Claimed,
	}
}

func (se StatusEffect) toDTO() StatusEffectDTO {
	return StatusEffectDTO{Name: se.name, Kind: se.kind, Element: se.element, Magnitude: se.magnitude, Remaining: se.remaining}
}

func (dto StatusEffectDTO) toStatusEffect() StatusEffect {
	return StatusEffect{name: dto.Name, kind: dto.Kind, element: dto.Element, magnitude: dto.Magnitude, remaining: dto.Remaining}
}

func (m EnemyMove) toDTO() EnemyMoveDTO {
	return EnemyMoveDTO{
		Name: m.name, Kind: m.kind, Element: m.element, StatusKind: m.statusKind,
		Power: m.power, Duration: m.duration, Weight: m.weight,
	}
}

func (dto EnemyMoveDTO) toEnemyMove() EnemyMove {
	return EnemyMove{
		name: dto.Name, kind: dto.Kind, element: dto.Element, statusKind: dto.StatusKind,
		power: dto.Power, duration: dto.Duration, weight: dto.Weight,
	}
}

func (p BossPhase) toDTO() BossPhaseDTO {
	var moves []EnemyMoveDTO
	if len(p.moves) > 0 {
		moves = make([]EnemyMoveDTO, len(p.moves))
		for i, m := range p.moves {
			moves[i] = m.toDTO()
		}
	}
	var buff *StatusEffectDTO
	if p.buff != nil {
		dto := p.buff.toDTO()
		buff = &dto
	}
	return BossPhaseDTO{Threshold: p.threshold, Message: p.message, Moves: moves, Buff: buff}
}

func (dto BossPhaseDTO) toBossPhase() BossPhase {
	var moves []EnemyMove
	if len(dto.Moves) > 0 {
		moves = make([]EnemyMove, len(dto.Moves))
		for i, m := range dto.Moves {
			moves[i] = m.toEnemyMove()
		}
	}
	var buff *StatusEffect
	if dto.Buff != nil {
		se := dto.Buff.toStatusEffect()
		buff = &se
	}
	return BossPhase{threshold: dto.Threshold, message: dto.Message, moves: moves, buff: buff}
}

func (e *Enemy) toDTO() EnemyDTO {
	effects := make([]StatusEffectDTO, len(e.statusEffects))
	for i, se := range e.statusEffects {
		effects[i] = se.toDTO()
	}
	moves := make([]EnemyMoveDTO, len(e.moves))
	for i, m := range e.moves {
		moves[i] = m.toDTO()
	}

	var phases []BossPhaseDTO
	if len(e.phases) > 0 {
		phases = make([]BossPhaseDTO, len(e.phases))
		for i, p := range e.phases {
			phases[i] = p.toDTO()
		}
	}

	var loot []LootEntryDTO
	if len(e.lootTable) > 0 {
		loot = make([]LootEntryDTO, len(e.lootTable))
		for i, l := range e.lootTable {
			loot[i] = LootEntryDTO{Item: l.item.toDTO(), DropChance: l.dropChance}
		}
	}

	return EnemyDTO{
		Name: e.name, Element: e.element, HP: e.hp, MaxHP: e.maxHP,
		GoldReward: e.goldReward, XPReward: e.xpReward, Level: e.level,
		PhysicalAttack: e.physicalAttack, MagicAttack: e.magicAttack,
		PhysicalDefense: e.physicalDefense, MagicDefense: e.magicDefense, Speed: e.speed,
		StatusEffects: effects, Moves: moves,
		IsBoss: e.isBoss, IsElite: e.isElite,
		Phases: phases, PhasesTriggered: append([]bool(nil), e.phasesTriggered...),
		StatusResistance: e.statusResistance, LootTable: loot,
	}
}

// ToDTO expone toDTO fuera de package models (Bloque E, Semana 8): la vista de combate de la
// sala web filtrada por Bestiario (E.7) necesita mapear cada *Enemy conocido a su EnemyDTO
// para mandarlo como JSON, sin duplicar a mano los mismos campos que ya tiene el DTO de
// guardado.
func (e *Enemy) ToDTO() EnemyDTO { return e.toDTO() }

// toEnemy reconstruye un *Enemy completo a partir de su DTO, jefes multifase incluidos.
func (dto EnemyDTO) toEnemy() *Enemy {
	effects := make([]StatusEffect, len(dto.StatusEffects))
	for i, se := range dto.StatusEffects {
		effects[i] = se.toStatusEffect()
	}
	moves := make([]EnemyMove, len(dto.Moves))
	for i, m := range dto.Moves {
		moves[i] = m.toEnemyMove()
	}

	var phases []BossPhase
	if len(dto.Phases) > 0 {
		phases = make([]BossPhase, len(dto.Phases))
		for i, p := range dto.Phases {
			phases[i] = p.toBossPhase()
		}
	}

	var loot []LootEntry
	if len(dto.LootTable) > 0 {
		loot = make([]LootEntry, len(dto.LootTable))
		for i, l := range dto.LootTable {
			loot[i] = LootEntry{item: l.Item.toItem(), dropChance: l.DropChance}
		}
	}

	return &Enemy{
		name: dto.Name, element: dto.Element, hp: dto.HP, maxHP: dto.MaxHP,
		goldReward: dto.GoldReward, xpReward: dto.XPReward, level: dto.Level,
		physicalAttack: dto.PhysicalAttack, magicAttack: dto.MagicAttack,
		physicalDefense: dto.PhysicalDefense, magicDefense: dto.MagicDefense, speed: dto.Speed,
		statusEffects: effects, moves: moves,
		isBoss: dto.IsBoss, isElite: dto.IsElite,
		phases: phases, phasesTriggered: append([]bool(nil), dto.PhasesTriggered...),
		statusResistance: dto.StatusResistance, lootTable: loot,
	}
}

func (be BestiaryEntry) toDTO() BestiaryEntryDTO {
	moves := make([]EnemyMoveDTO, len(be.Moves))
	for i, m := range be.Moves {
		moves[i] = m.toDTO()
	}
	return BestiaryEntryDTO{
		Name: be.Name, Element: be.Element,
		PhysicalAttack: be.PhysicalAttack, MagicAttack: be.MagicAttack,
		PhysicalDefense: be.PhysicalDefense, MagicDefense: be.MagicDefense,
		Speed: be.Speed, Moves: moves, SeenAtLevel: be.SeenAtLevel,
	}
}

func (dto BestiaryEntryDTO) toBestiaryEntry() BestiaryEntry {
	moves := make([]EnemyMove, len(dto.Moves))
	for i, m := range dto.Moves {
		moves[i] = m.toEnemyMove()
	}
	return BestiaryEntry{
		Name: dto.Name, Element: dto.Element,
		PhysicalAttack: dto.PhysicalAttack, MagicAttack: dto.MagicAttack,
		PhysicalDefense: dto.PhysicalDefense, MagicDefense: dto.MagicDefense,
		Speed: dto.Speed, Moves: moves, SeenAtLevel: dto.SeenAtLevel,
	}
}

// ==================================================
// Conversión Character
// ==================================================

func (c *Character) toDTO() CharacterDTO {
	spells := make([]SpellDTO, len(c.spells))
	for i, s := range c.spells {
		spells[i] = s.toDTO()
	}

	effects := make([]StatusEffectDTO, len(c.statusEffects))
	for i, e := range c.statusEffects {
		effects[i] = e.toDTO()
	}

	quests := make([]QuestDTO, len(c.quests))
	for i, q := range c.quests {
		quests[i] = q.toDTO()
	}

	return CharacterDTO{
		Name: c.name, Class: c.class,
		Level: c.level, XP: c.xp, XPToNext: c.xpToNext,
		HP: c.hp, MaxHP: c.maxHP, MP: c.mp, MaxMP: c.maxMP,
		PhysicalAttack: c.physicalAttack, MagicAttack: c.magicAttack,
		PhysicalDefense: c.physicalDefense, MagicDefense: c.magicDefense, Speed: c.speed,
		Weapon: itemPtrToDTO(c.weapon), Armor: itemPtrToDTO(c.armor), Accessory: itemPtrToDTO(c.accessory),
		Spells: spells, StatusEffects: effects,
		PendingTalentPoints: c.pendingTalentPoints,
		AppliedTalents:      append([]TalentOption(nil), c.appliedTalents...),
		BloodthirstPercent:  c.bloodthirstPercent, FleetFootedPercent: c.fleetFootedPercent,
		StatusDurationBonus: c.statusDurationBonus, GoldBonusPercent: c.goldBonusPercent,
		Quests: quests, StarterKitGranted: c.starterKitGranted,
	}
}

// toCharacter reconstruye un *Character completo a partir de su DTO. Las estadísticas base
// ya vienen con los talentos numéricos aplicados (se guardaron después de sumarse), así que
// no se vuelve a llamar a ApplyTalent -- eso los sumaría dos veces. Solo se reconstruyen los
// CombatTrigger de los talentos-truco, vía RebuildTriggersFromTalents (ver la nota
// SERIALIZACIÓN EJEMPLO al inicio del archivo).
func (dto CharacterDTO) toCharacter() *Character {
	spells := make([]Spell, len(dto.Spells))
	for i, s := range dto.Spells {
		spells[i] = s.toSpell()
	}

	effects := make([]StatusEffect, len(dto.StatusEffects))
	for i, e := range dto.StatusEffects {
		effects[i] = e.toStatusEffect()
	}

	quests := make([]Quest, len(dto.Quests))
	for i, q := range dto.Quests {
		quests[i] = q.toQuest()
	}

	c := &Character{
		name: dto.Name, class: dto.Class,
		level: dto.Level, xp: dto.XP, xpToNext: dto.XPToNext,
		hp: dto.HP, maxHP: dto.MaxHP, mp: dto.MP, maxMP: dto.MaxMP,
		physicalAttack: dto.PhysicalAttack, magicAttack: dto.MagicAttack,
		physicalDefense: dto.PhysicalDefense, magicDefense: dto.MagicDefense, speed: dto.Speed,
		weapon: itemPtrFromDTO(dto.Weapon), armor: itemPtrFromDTO(dto.Armor), accessory: itemPtrFromDTO(dto.Accessory),
		spells: spells, statusEffects: effects,
		pendingTalentPoints: dto.PendingTalentPoints,
		appliedTalents:      append([]TalentOption(nil), dto.AppliedTalents...),
		bloodthirstPercent:  dto.BloodthirstPercent, fleetFootedPercent: dto.FleetFootedPercent,
		statusDurationBonus: dto.StatusDurationBonus, goldBonusPercent: dto.GoldBonusPercent,
		quests: quests, starterKitGranted: dto.StarterKitGranted,
	}

	// SERIALIZACIÓN EJEMPLO: aquí es donde se paga el precio de no poder guardar
	// CombatTrigger.Effect -- se reconstruye desde el historial de talentos en vez de desde
	// el propio trigger, que nunca se guardó.
	c.RebuildTriggersFromTalents()

	return c
}

// ToDTO expone toDTO fuera de package models (Bloque E, Semana 8): la sala de combate web
// manda el estado de cada aliado como JSON en /api/state reutilizando el mismo DTO que ya usa
// el guardado, en vez de definir una vista aparte con los mismos campos.
func (c *Character) ToDTO() CharacterDTO { return c.toDTO() }

// ToCharacter expone toCharacter fuera de package models (Bloque H, Semana 8): el servidor
// web reconstruye el pool de personajes pre-hechos leyendo saves/pool.json (el mismo
// []CharacterDTO que escribe cmd/seed con Character.ToDTO), sin duplicar la conversión.
func (dto CharacterDTO) ToCharacter() *Character { return dto.toCharacter() }

// ==================================================
// Conversión Roster + Party ⇄ SaveGame
// ==================================================

// ToSaveGame arma el snapshot completo de la partida lista para serializar a JSON.
func ToSaveGame(roster *Roster, party *Party) SaveGame {
	rosterDTO := make([]CharacterDTO, len(roster.characters))
	for i, c := range roster.characters {
		rosterDTO[i] = c.toDTO()
	}

	// El party se guarda como índices dentro del roster, no como copias de los personajes
	// (ver el comentario de PartyIndices en el struct SaveGame).
	partyIndices := make([]int, 0, len(party.members))
	for _, member := range party.members {
		for i, rc := range roster.characters {
			if rc == member {
				partyIndices = append(partyIndices, i)
				break
			}
		}
	}

	bag := make([]ItemDTO, len(party.bag))
	for i, it := range party.bag {
		bag[i] = it.toDTO()
	}

	pending := make([]StatusEffectDTO, len(party.pendingBuffs))
	for i, e := range party.pendingBuffs {
		pending[i] = e.toDTO()
	}

	bestiaryEntries := party.bestiary.Entries()
	bestiaryDTO := make([]BestiaryEntryDTO, len(bestiaryEntries))
	for i, entry := range bestiaryEntries {
		bestiaryDTO[i] = entry.toDTO()
	}

	return SaveGame{
		Version: SaveFormatVersion,
		SavedAt: time.Now(),
		Roster:  rosterDTO, PartyIndices: partyIndices,
		Bag: bag, Gold: party.gold, PendingBuffs: pending,
		Bestiary: bestiaryDTO,
	}
}

// FromSaveGame reconstruye el Roster y el Party activo a partir de un SaveGame ya
// deserializado. El party reapunta a los MISMOS *Character del roster reconstruido (no
// copias), reproduciendo la relación de identidad que Party.Add mantiene en una partida
// normal -- por eso se rellenan los miembros directamente en vez de llamar a Party.Add, que
// además volvería a conceder el kit inicial (ya reflejado en Bag/Gold/StarterKitGranted).
func FromSaveGame(save SaveGame) (*Roster, *Party, error) {
	roster := NewRoster()
	for _, characterDTO := range save.Roster {
		roster.Add(characterDTO.toCharacter())
	}

	party := NewParty()
	for _, idx := range save.PartyIndices {
		member, err := roster.Get(idx)
		if err != nil {
			return nil, nil, fmt.Errorf("índice de party inválido en el archivo guardado: %w", err)
		}
		party.members = append(party.members, member)
	}

	bag := make([]Item, len(save.Bag))
	for i, itemDTO := range save.Bag {
		bag[i] = itemDTO.toItem()
	}
	party.bag = bag
	party.gold = save.Gold

	pending := make([]StatusEffect, len(save.PendingBuffs))
	for i, effectDTO := range save.PendingBuffs {
		pending[i] = effectDTO.toStatusEffect()
	}
	party.pendingBuffs = pending

	bestiary := NewBestiary()
	for _, entryDTO := range save.Bestiary {
		entry := entryDTO.toBestiaryEntry()
		bestiary.entries[entry.Name] = entry
	}
	party.bestiary = bestiary

	return roster, party, nil
}

// Summary arma una línea legible de esta partida para listarla en el menú de carga
// (game/savefile.go): quiénes están en el party activo, su nivel promedio, cuántos
// personajes tiene el roster completo y cuándo se guardó.
func (s SaveGame) Summary() string {
	if len(s.Roster) == 0 {
		return "(vacía)"
	}

	names := make([]string, 0, len(s.PartyIndices))
	totalLevel := 0
	for _, idx := range s.PartyIndices {
		if idx < 0 || idx >= len(s.Roster) {
			continue
		}
		names = append(names, s.Roster[idx].Name)
		totalLevel += s.Roster[idx].Level
	}

	partyDesc := "(sin party activo)"
	avgLevel := 0
	if len(names) > 0 {
		partyDesc = strings.Join(names, ", ")
		avgLevel = totalLevel / len(names)
	}

	return fmt.Sprintf("%s | Nivel promedio %d | %d en el roster | Guardado: %s",
		partyDesc, avgLevel, len(s.Roster), s.SavedAt.Format("2006-01-02 15:04"))
}
