package models

import (
	"errors"
	"fmt"
)

// Character representa al héroe controlado por el jugador (Semana 4 Structs)
type Character struct {
	name     string // Campos privados / no exportados (Semana 5 Encapsulación)
	class    string
	level    int
	xp       int
	xpToNext int
	hp       int
	maxHP    int
	mp       int
	maxMP    int

	// Estadísticas de combate separadas en Física y Mágica (Ampliación de Estadísticas)
	physicalAttack  int
	magicAttack     int
	physicalDefense int
	magicDefense    int

	gold   int
	weapon *Item   // Struct Composition (Semana 4)
	armor  *Item   // Struct Composition
	bag    []Item  // Slice de Structs (Semana 3 & 4)
	spells []Spell // Slice de Structs (Semana 3 & 4)

	statusEffects []StatusEffect // Efectos de estado activos (Ampliación Pre-Semana 7)

	encountersSinceBoss int // Encuentros comunes desde el último jefe (Ampliación Pre-Semana 7)
	pendingTalentPoints int // Talentos pendientes por elegir (Ampliación Pre-Semana 7)

	bloodthirstPercent int // Robavida permanente en ataques físicos, talento "Sed de Sangre" (%)
	fleetFootedPercent int // Bonus permanente a la probabilidad de huir, talento "Pies Ligeros" (%)

	quests []Quest // Misiones activas y completadas (Ampliación Pre-Semana 7)
}

// Constructor NewCharacter instancía un héroe según su clase elegida
func NewCharacter(name, class string) *Character {
	c := &Character{
		name:     name,
		class:    class,
		level:    1,
		xp:       0,
		xpToNext: 100,
		bag:      make([]Item, 0),
		spells:   make([]Spell, 0),
	}

	// Configuración inicial de atributos según clase mediante switch (Semana 1)
	switch class {
	case "Warrior":
		c.hp = 120
		c.maxHP = 120
		c.mp = 30
		c.maxMP = 30
		c.physicalAttack = 22
		c.magicAttack = 4
		c.physicalDefense = 10
		c.magicDefense = 4
		c.gold = 50

		// Equipamiento inicial
		starterWeapon := NewItem("Espada Corta de Hierro", CategoryWeapon, 10, 30)
		starterArmor := NewItem("Armadura de Cuero", CategoryArmor, 5, 40)
		c.weapon = &starterWeapon
		c.armor = &starterArmor

		// Hechizo inicial
		c.LearnSpell(NewSpell("Grito de Guerra", ElementNone, "Buff", 6, 8))

	case "Mage":
		c.hp = 75
		c.maxHP = 75
		c.mp = 90
		c.maxMP = 90
		c.physicalAttack = 4
		c.magicAttack = 20
		c.physicalDefense = 3
		c.magicDefense = 8
		c.gold = 75

		// Equipamiento inicial
		starterWeapon := NewElementalWeapon("Varita de Aprendiz", 5, 40, ElementNone, EffectBoostMagic, 10)
		starterArmor := NewItem("Túnica Básica", CategoryArmor, 2, 20)
		c.weapon = &starterWeapon
		c.armor = &starterArmor

		// Hechizos iniciales
		c.LearnSpell(NewSpell("Bola de Fuego", ElementFire, "Damage", 8, 35))
		c.LearnSpell(NewSpell("Ráfaga de Hielo", ElementWater, "Damage", 6, 25))

	case "Rogue":
		c.hp = 95
		c.maxHP = 95
		c.mp = 55
		c.maxMP = 55
		c.physicalAttack = 16
		c.magicAttack = 8
		c.physicalDefense = 5
		c.magicDefense = 6
		c.gold = 60

		// Equipamiento inicial
		starterWeapon := NewElementalWeapon("Dagas Gemelas", 12, 45, ElementWind, EffectDrainMP, 3)
		starterArmor := NewItem("Chaqueta Reforzada", CategoryArmor, 4, 35)
		c.weapon = &starterWeapon
		c.armor = &starterArmor

		// Hechizo inicial
		c.LearnSpell(NewSpell("Golpe Sombrío", ElementDark, "Damage", 7, 30))

	default:
		// Clase genérica
		c.hp = 100
		c.maxHP = 100
		c.mp = 50
		c.maxMP = 50
		c.physicalAttack = 12
		c.magicAttack = 8
		c.physicalDefense = 5
		c.magicDefense = 5
		c.gold = 50
	}

	// Curación y consommables iniciales
	c.AddToBag(NewItem("Poción de Vida", CategoryConsumable, 30, 20))
	c.AddToBag(NewItem("Poción de Vida", CategoryConsumable, 30, 20))
	c.LearnSpell(NewSpell("Curación Menor", ElementNone, "Heal", 8, 30))

	// Misiones iniciales (Ampliación Pre-Semana 7)
	potionReward := NewItem("Poción de Vida", CategoryConsumable, 30, 20)
	elixirReward := NewItem("Elixir de Maná", CategoryConsumable, 20, 25)
	dragonScalesReward := NewItem("Escamas de Dragón", CategoryArmor, 15, 250)

	c.AddQuest(NewQuest("Cazador de Goblins", "Derrota 3 Goblin del Bosque", "Goblin del Bosque", 3, 50, &potionReward))
	c.AddQuest(NewQuest("Exterminador", "Derrota 5 enemigos, del tipo que sea", "", 5, 80, nil))
	c.AddQuest(NewQuest("El Acecho del Esqueleto", "Derrota 2 Esqueleto Guerrero", "Esqueleto Guerrero", 2, 40, &elixirReward))
	c.AddQuest(NewQuest("El Desafío del Dragón", "Derrota al Gran Dragón Carmesí", "Gran Dragón Carmesí", 1, 200, &dragonScalesReward))

	return c
}

// Getters (Semana 5 Encapsulación)
func (c *Character) Name() string     { return c.name }
func (c *Character) Class() string    { return c.class }
func (c *Character) Level() int    { return c.level }
func (c *Character) XP() int       { return c.xp }
func (c *Character) XPToNext() int { return c.xpToNext }
func (c *Character) HP() int       { return c.hp }
func (c *Character) MaxHP() int    { return c.maxHP }
func (c *Character) MP() int       { return c.mp }
func (c *Character) MaxMP() int    { return c.maxMP }

// Element implementa la interfaz Combatant (Semana 6).
// Los héroes no tienen elemento propio, pero la interfaz lo requiere.
func (c *Character) Element() string { return ElementNone }

// PhysicalAttack, MagicAttack, PhysicalDefense y MagicDefense implementan Combatant
// devolviendo los valores efectivos (con equipo y efectos de estado incluidos).
func (c *Character) PhysicalAttack() int  { return c.EffectivePhysicalAttack() }
func (c *Character) MagicAttack() int     { return c.EffectiveMagicAttack() }
func (c *Character) PhysicalDefense() int { return c.EffectivePhysicalDefense() }
func (c *Character) MagicDefense() int    { return c.EffectiveMagicDefense() }

// BasePhysicalAttack / BaseMagicAttack / BasePhysicalDefense / BaseMagicDefense
// exponen los valores sin contar equipo ni efectos de estado
func (c *Character) BasePhysicalAttack() int  { return c.physicalAttack }
func (c *Character) BaseMagicAttack() int     { return c.magicAttack }
func (c *Character) BasePhysicalDefense() int { return c.physicalDefense }
func (c *Character) BaseMagicDefense() int    { return c.magicDefense }

func (c *Character) Gold() int       { return c.gold }
func (c *Character) Weapon() *Item   { return c.weapon }
func (c *Character) Armor() *Item    { return c.armor }
func (c *Character) Bag() []Item     { return c.bag }
func (c *Character) Spells() []Spell { return c.spells }
func (c *Character) IsAlive() bool   { return c.hp > 0 }

// EffectivePhysicalAttack calcula el Ataque Físico total: base + arma equipada + efectos de estado
func (c *Character) EffectivePhysicalAttack() int {
	atk := c.physicalAttack
	if c.weapon != nil {
		atk += c.weapon.ValueInt()
	}
	atk += sumModifier(c.statusEffects, StatusBuffPhysicalAttack, StatusDebuffPhysicalAttack)
	if atk < 1 {
		atk = 1
	}
	return atk
}

// EffectiveMagicAttack calcula el Ataque Mágico total: base + bonus BoostMagic de
// arma/armadura equipada + efectos de estado
func (c *Character) EffectiveMagicAttack() int {
	atk := c.magicAttack
	if c.weapon != nil && c.weapon.EffectType() == EffectBoostMagic {
		atk += c.weapon.EffectValue()
	}
	if c.armor != nil && c.armor.EffectType() == EffectBoostMagic {
		atk += c.armor.EffectValue()
	}
	atk += sumModifier(c.statusEffects, StatusBuffMagicAttack, StatusDebuffMagicAttack)
	if atk < 1 {
		atk = 1
	}
	return atk
}

// EffectivePhysicalDefense calcula la Defensa Física total: base + armadura equipada + efectos de estado
func (c *Character) EffectivePhysicalDefense() int {
	def := c.physicalDefense
	if c.armor != nil {
		def += c.armor.ValueInt()
	}
	def += sumModifier(c.statusEffects, StatusBuffPhysicalDefense, StatusDebuffPhysicalDefense)
	if def < 0 {
		def = 0
	}
	return def
}

// EffectiveMagicDefense calcula la Defensa Mágica total: base + efectos de estado
// (por ahora ningún ítem otorga Defensa Mágica directamente).
func (c *Character) EffectiveMagicDefense() int {
	def := c.magicDefense
	def += sumModifier(c.statusEffects, StatusBuffMagicDefense, StatusDebuffMagicDefense)
	if def < 0 {
		def = 0
	}
	return def
}

// Setters y Métodos de Modificación con Validación y Manejo de Errores (Semana 5)

func (c *Character) Heal(amount int) {
	c.hp += amount
	if c.hp > c.maxHP {
		c.hp = c.maxHP
	}
}

func (c *Character) RestoreMP(amount int) {
	c.mp += amount
	if c.mp > c.maxMP {
		c.mp = c.maxMP
	}
}

func (c *Character) SpendMP(amount int) error {
	if c.mp < amount {
		return errors.New("¡Maná insuficiente para lanzar el hechizo!")
	}
	c.mp -= amount
	return nil
}

func (c *Character) SpendGold(amount int) error {
	if c.gold < amount {
		return errors.New("¡Oro insuficiente para realizar la compra!")
	}
	c.gold -= amount
	return nil
}

func (c *Character) AddGold(amount int) {
	c.gold += amount
}

func (c *Character) TakeDamage(amount int) {
	c.hp -= amount
	if c.hp < 0 {
		c.hp = 0
	}
}

// Efectos de Estado (Ampliación Pre-Semana 7) — implementan Combatant

func (c *Character) AddStatusEffect(se StatusEffect) {
	c.statusEffects = append(c.statusEffects, se)
}

func (c *Character) StatusEffects() []StatusEffect {
	return c.statusEffects
}

// TickStatusEffects reduce la duración de cada efecto activo, aplica el daño de los
// efectos de daño-por-turno y elimina los que ya expiraron.
func (c *Character) TickStatusEffects() []string {
	updated, messages := tickStatusEffects(c.statusEffects, c.name, c.TakeDamage)
	c.statusEffects = updated
	return messages
}

func (c *Character) HasStatus(kind string) bool {
	return hasStatusKind(c.statusEffects, kind)
}

// Contador de Encuentros para Jefes (Ampliación Pre-Semana 7)

func (c *Character) EncountersSinceBoss() int { return c.encountersSinceBoss }
func (c *Character) RecordEncounter()         { c.encountersSinceBoss++ }
func (c *Character) ResetBossCounter()        { c.encountersSinceBoss = 0 }

// Progresión de Talentos (Ampliación Pre-Semana 7)

func (c *Character) PendingTalentPoints() int { return c.pendingTalentPoints }
func (c *Character) BloodthirstPercent() int  { return c.bloodthirstPercent }
func (c *Character) FleetFootedPercent() int  { return c.fleetFootedPercent }

// ApplyTalent gasta un punto de talento pendiente en la opción elegida (ya con su
// tier y magnitud resueltos por models.RollTalentOptions) (Manejo de Errores - Semana 5).
func (c *Character) ApplyTalent(option TalentOption) error {
	if c.pendingTalentPoints <= 0 {
		return errors.New("no tienes talentos pendientes por asignar")
	}

	switch option.Kind {
	case TalentPhysicalAttack:
		c.physicalAttack += option.Magnitude
	case TalentMagicAttack:
		c.magicAttack += option.Magnitude
	case TalentPhysicalDefense:
		c.physicalDefense += option.Magnitude
	case TalentMagicDefense:
		c.magicDefense += option.Magnitude
	case TalentVitality:
		c.maxHP += option.Magnitude
		c.hp = c.maxHP
	case TalentManaWell:
		c.maxMP += option.Magnitude
		c.mp = c.maxMP
	case TalentBloodthirst:
		c.bloodthirstPercent += option.Magnitude
	case TalentFleetFooted:
		c.fleetFootedPercent += option.Magnitude
	default:
		return errors.New("talento inválido")
	}

	c.pendingTalentPoints--
	return nil
}

// Misiones (Ampliación Pre-Semana 7)

func (c *Character) Quests() []Quest { return c.quests }

func (c *Character) AddQuest(q Quest) {
	c.quests = append(c.quests, q)
}

// UpdateQuestsOnKill actualiza el progreso de todas las misiones activas tras
// derrotar a un enemigo, y retorna un mensaje por cada misión recién completada.
func (c *Character) UpdateQuestsOnKill(enemyName string) []string {
	messages := make([]string, 0)
	for i := range c.quests {
		if c.quests[i].recordKill(enemyName) {
			messages = append(messages, fmt.Sprintf("🎉 ¡Misión completada: %s!", c.quests[i].Name()))
		}
	}
	return messages
}

// ClaimQuestReward entrega la recompensa de una misión completada y la marca
// como reclamada (Manejo de Errores - Semana 5).
func (c *Character) ClaimQuestReward(index int) error {
	if index < 0 || index >= len(c.quests) {
		return errors.New("índice de misión fuera de rango")
	}

	quest := &c.quests[index]
	if !quest.completed {
		return errors.New("esta misión todavía no está completada")
	}
	if quest.claimed {
		return errors.New("ya reclamaste la recompensa de esta misión")
	}

	c.AddGold(quest.rewardGold)
	if quest.rewardItem != nil {
		c.AddToBag(*quest.rewardItem)
	}
	quest.claimed = true
	return nil
}

// Equipamiento (Validaciones Semana 5)
func (c *Character) EquipWeapon(item *Item) error {
	if item == nil || !item.IsWeapon() {
		return errors.New("el objeto seleccionado no es un arma válida")
	}

	// Si ya tiene arma equipada, se regresa a la mochila
	if c.weapon != nil {
		c.bag = append(c.bag, *c.weapon)
	}

	c.weapon = item
	return nil
}

func (c *Character) EquipArmor(item *Item) error {
	if item == nil || !item.IsArmor() {
		return errors.New("el objeto seleccionado no es una armadura válida")
	}

	// Si ya tiene armadura equipada, se regresa a la mochila
	if c.armor != nil {
		c.bag = append(c.bag, *c.armor)
	}

	c.armor = item
	return nil
}

// Gestión de Inventario (Slices Semana 3)
func (c *Character) AddToBag(item Item) {
	c.bag = append(c.bag, item)
}

func (c *Character) RemoveFromBag(index int) (Item, error) {
	if index < 0 || index >= len(c.bag) {
		return Item{}, errors.New("índice de inventario fuera de rango")
	}

	item := c.bag[index]
	// Eliminación de un elemento en un slice (Semana 3)
	c.bag = append(c.bag[:index], c.bag[index+1:]...)
	return item, nil
}

func (c *Character) LearnSpell(spell Spell) {
	c.spells = append(c.spells, spell)
}

// GainXP suma experiencia y gestiona el aumento de nivel (Level Up)
func (c *Character) GainXP(amount int) bool {
	c.xp += amount
	leveledUp := false
	for c.xp >= c.xpToNext {
		c.levelUp()
		leveledUp = true
	}
	return leveledUp
}

func (c *Character) levelUp() {
	c.level++
	c.xp -= c.xpToNext
	c.xpToNext = int(float64(c.xpToNext) * 1.5)

	// Incrementos automáticos de Vida y Maná (curación completa incluida)
	c.maxHP += 20
	c.hp = c.maxHP
	c.maxMP += 15
	c.mp = c.maxMP

	// El crecimiento de Ataque/Defensa ya no es automático: el jugador elige un
	// talento (ver ApplyTalent) por cada nivel alcanzado (Ampliación Pre-Semana 7).
	c.pendingTalentPoints++
}

// StatusString devuelve un resumen detallado del personaje
func (c *Character) StatusString() string {
	weaponName := "Ninguna"
	if c.weapon != nil {
		weaponName = c.weapon.Name()
	}
	armorName := "Ninguna"
	if c.armor != nil {
		armorName = c.armor.Name()
	}

	return fmt.Sprintf(
		"🛡️ HEROE: %s (Clase: %s | Nivel: %d)\n"+
			"❤️  Vida: %d/%d  | 🧪 Maná: %d/%d\n"+
			"⚔️  Ataque Físico: %d (Base: %d) | 🔮 Ataque Mágico: %d (Base: %d)\n"+
			"🛡️ Defensa Física: %d (Base: %d) | 🌀 Defensa Mágica: %d (Base: %d)\n"+
			"💰 Oro: %d | ⭐ XP: %d/%d\n"+
			"🗡️ Arma: %s | 🛡️ Armadura: %s",
		c.name, c.class, c.level,
		c.hp, c.maxHP, c.mp, c.maxMP,
		c.EffectivePhysicalAttack(), c.physicalAttack, c.EffectiveMagicAttack(), c.magicAttack,
		c.EffectivePhysicalDefense(), c.physicalDefense, c.EffectiveMagicDefense(), c.magicDefense,
		c.gold, c.xp, c.xpToNext,
		weaponName, armorName,
	)
}
