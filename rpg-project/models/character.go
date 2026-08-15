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
	speed           int // Decide el orden de turno a partir del Bloque 3 (Semana 6)

	weapon    *Item   // Struct Composition (Semana 4)
	armor     *Item   // Struct Composition
	accessory *Item   // Tercer slot de equipo: anillos y amuletos con efectos pasivos (Bloque 10)
	spells    []Spell // Slice de Structs (Semana 3 & 4)

	statusEffects []StatusEffect // Efectos de estado activos (Ampliación Pre-Semana 7)

	triggers []CombatTrigger // Disparadores de combate (Bloque 6, ver models/trigger.go)

	pendingTalentPoints int            // Talentos pendientes por elegir (Ampliación Pre-Semana 7)
	appliedTalents      []TalentOption // Historial de talentos elegidos, ver ApplyTalent

	bloodthirstPercent int // Robavida permanente en ataques físicos, talento "Sed de Sangre" (%)
	fleetFootedPercent int // Bonus permanente a la probabilidad de huir, talento "Pies Ligeros" (%)

	// Talentos-truco pasivos (Bloque 7): no reaccionan a un evento puntual del turno, así
	// que viven como campos simples en vez de como CombatTrigger (mismo criterio que
	// bloodthirstPercent/fleetFootedPercent de arriba).
	statusDurationBonus int // +turnos de duración a los efectos de estado propios, "Llama Persistente"
	goldBonusPercent    int // % extra de Oro obtenido en combate, "Botín Afortunado"

	quests []Quest // Misiones activas y completadas (Ampliación Pre-Semana 7)

	// starterKitGranted evita que un personaje reciba dos veces el oro y las pociones
	// iniciales de su clase si sale y vuelve a entrar al party (ver Party.Add, Bloque 3):
	// el oro y la mochila ahora son del party, no del héroe individual.
	starterKitGranted bool
}

// Constructor NewCharacter instancía un héroe según su clase elegida
func NewCharacter(name, class string) *Character {
	c := &Character{
		name:     name,
		class:    class,
		level:    1,
		xp:       0,
		xpToNext: 100,
		spells:   make([]Spell, 0),
	}

	// Configuración inicial de atributos según clase consultando el registro de
	// clases (Semana 3 Maps — ver class.go). Reemplaza al antiguo switch: añadir una
	// clase nueva ya no requiere tocar este constructor (Bloque 1).
	def, ok := ClassRegistry[class]
	if !ok {
		def = defaultClassDefinition
	}

	c.hp = def.HP
	c.maxHP = def.HP
	c.mp = def.MP
	c.maxMP = def.MP
	c.physicalAttack = def.PhysicalAttack
	c.magicAttack = def.MagicAttack
	c.physicalDefense = def.PhysicalDefense
	c.magicDefense = def.MagicDefense
	c.speed = def.Speed

	// Equipamiento inicial de la clase
	c.weapon, c.armor = def.BuildEquipment()

	// Hechizos iniciales de la clase
	for _, spell := range def.BuildSpells() {
		c.LearnSpell(spell)
	}

	// Disparadores de ejemplo del motor de combate (Bloque 6): demuestran que el sistema
	// funciona de punta a punta con un evento de inicio de turno, uno de daño recibido y
	// uno de enemigo derrotado. Se otorgan a todo personaje mientras no existe un pool real
	// por talento -- el Bloque 7 los reemplaza concediendo disparadores concretos según los
	// talentos-truco elegidos.
	c.AddTrigger(exampleTurnStartTrigger())
	c.AddTrigger(exampleDamageTakenTrigger())
	c.AddTrigger(exampleEnemyDefeatedTrigger())

	// Cada clase trae su propio kit de hechizos vía def.BuildSpells; solo Mago Blanco y
	// Paladín arrancan con curación mágica real (Bloque 2). El oro y las pociones
	// iniciales ya no se asignan aquí: se otorgan una sola vez al unirse al party activo,
	// que es quien posee el oro y la mochila compartidos (ver StarterKit y Party.Add,
	// Bloque 3).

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

// StarterKit devuelve el oro y las pociones iniciales de una clase. Antes se asignaban
// directamente en NewCharacter; ahora se entregan al fondo común del party la primera vez
// que el personaje se une a uno (ver Party.Add), porque el oro y la mochila son
// compartidos por todo el party y ya no le pertenecen al héroe individual (Bloque 3).
func StarterKit(class string) (gold int, items []Item) {
	def, ok := ClassRegistry[class]
	if !ok {
		def = defaultClassDefinition
	}
	return def.Gold, []Item{
		NewItem("Poción de Vida", CategoryConsumable, 30, 20),
		NewItem("Poción de Vida", CategoryConsumable, 30, 20),
	}
}

// Getters (Semana 5 Encapsulación)
func (c *Character) Name() string  { return c.name }
func (c *Character) Class() string { return c.class }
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

// Speed implementa Combatant devolviendo la Velocidad efectiva (base + efectos de
// estado). Todavía no decide el orden de turno (eso llega en el Bloque 3).
func (c *Character) Speed() int { return c.EffectiveSpeed() }

// BasePhysicalAttack / BaseMagicAttack / BasePhysicalDefense / BaseMagicDefense / BaseSpeed
// exponen los valores sin contar equipo ni efectos de estado
func (c *Character) BasePhysicalAttack() int  { return c.physicalAttack }
func (c *Character) BaseMagicAttack() int     { return c.magicAttack }
func (c *Character) BasePhysicalDefense() int { return c.physicalDefense }
func (c *Character) BaseMagicDefense() int    { return c.magicDefense }
func (c *Character) BaseSpeed() int           { return c.speed }

func (c *Character) Weapon() *Item    { return c.weapon }
func (c *Character) Armor() *Item     { return c.armor }
func (c *Character) Accessory() *Item { return c.accessory }
func (c *Character) Spells() []Spell  { return c.spells }
func (c *Character) IsAlive() bool    { return c.hp > 0 }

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

// EffectiveMagicDefense calcula la Defensa Mágica total: base + bonus MagicDefense de la
// armadura equipada (Bloque 10 — antes ningún ítem lo otorgaba) + efectos de estado.
func (c *Character) EffectiveMagicDefense() int {
	def := c.magicDefense
	if c.armor != nil && c.armor.EffectType() == EffectMagicDefense {
		def += c.armor.EffectValue()
	}
	def += sumModifier(c.statusEffects, StatusBuffMagicDefense, StatusDebuffMagicDefense)
	if def < 0 {
		def = 0
	}
	return def
}

// EffectiveSpeed calcula la Velocidad total: base + bonus del accesorio equipado
// (EffectSpeedBoost, Bloque 10) + efectos de estado
func (c *Character) EffectiveSpeed() int {
	spd := c.speed
	if c.accessory != nil && c.accessory.EffectType() == EffectSpeedBoost {
		spd += c.accessory.EffectValue()
	}
	spd += sumModifier(c.statusEffects, StatusBuffSpeed, StatusDebuffSpeed)
	if spd < 1 {
		spd = 1
	}
	return spd
}

// ElementResistance implementa la interfaz opcional Resistant (ver models/interfaces.go,
// Bloque 10): un accesorio con efecto ResistElement reduce el % indicado del daño recibido
// de ese elemento específico. Sin accesorio, o con uno de otro elemento, no hay resistencia.
func (c *Character) ElementResistance(element string) int {
	if c.accessory != nil && c.accessory.EffectType() == EffectResistElement && c.accessory.Element() == element {
		return c.accessory.EffectValue()
	}
	return 0
}

// Setters y Métodos de Modificación con Validación y Manejo de Errores (Semana 5)

// Heal restaura Vida a un personaje vivo. Un personaje caído (0 HP) no puede curarse por
// esta vía -- antes una poción o hechizo de curación normal lo revivía por accidente (Bloque
// B, Semana 8); ahora falla con un mensaje claro y solo Revive puede levantarlo de nuevo.
func (c *Character) Heal(amount int) error {
	if !c.IsAlive() {
		return errors.New("no se puede curar a un personaje caído; usa un objeto o hechizo de resurrección")
	}
	c.hp += amount
	if c.hp > c.maxHP {
		c.hp = c.maxHP
	}
	return nil
}

// Revive resucita a un personaje caído con hpPercent% de su Vida máxima (Bloque B, Semana
// 8): solo funciona si está exactamente a 0 HP, para que no se pueda gastar una Pluma de
// Fénix o un hechizo de resurrección en alguien que ya sigue con vida.
func (c *Character) Revive(hpPercent int) error {
	if c.IsAlive() {
		return errors.New("no se puede resucitar a un personaje que sigue con vida")
	}
	c.hp = (c.maxHP * hpPercent) / 100
	if c.hp < 1 {
		c.hp = 1
	}
	return nil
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

func (c *Character) TakeDamage(amount int) {
	c.hp -= amount
	if c.hp < 0 {
		c.hp = 0
	}
	// Al caer se limpian los efectos de estado activos (Bloque B, Semana 8): un combatiente
	// caído nunca vuelve a tener su propio turno mientras dure el combate (advanceToNextActor
	// solo elige vivos), así que TickStatusEffects deja de descontar su duración -- sin este
	// borrado, la Quemadura o el Veneno que lo mataron seguían "activos" indefinidamente y
	// podían volver a matarlo apenas Revive lo devolvía a 1 HP o más.
	if c.hp == 0 {
		c.statusEffects = nil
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
// efectos de daño-por-turno, elimina los que ya expiraron y aplica la regeneración del
// accesorio equipado (EffectRegen, Bloque 10) y del bono persistente "Buen Presagio"
// (StatusManaRegen, Bloque 11), si tiene alguno y sigue con vida.
func (c *Character) TickStatusEffects() []string {
	// La regeneración de Maná se calcula ANTES de tickStatusEffects, igual que el daño de un
	// DoT: se cuenta la magnitud de los efectos todavía activos en este turno, antes de que
	// se les reduzca la duración.
	manaRegen := 0
	for _, effect := range c.statusEffects {
		if effect.Kind() == StatusManaRegen {
			manaRegen += effect.Magnitude()
		}
	}

	updated, messages := tickStatusEffects(c.statusEffects, c.name, c.TakeDamage)
	c.statusEffects = updated

	if manaRegen > 0 && c.IsAlive() {
		c.RestoreMP(manaRegen)
		messages = append(messages, fmt.Sprintf("🔮 %s regenera %d de Maná gracias a [Buen Presagio].", c.name, manaRegen))
	}

	if c.accessory != nil && c.accessory.EffectType() == EffectRegen && c.IsAlive() {
		c.Heal(c.accessory.EffectValue())
		messages = append(messages, fmt.Sprintf("💚 %s regenera %d de Vida gracias a [%s].", c.name, c.accessory.EffectValue(), c.accessory.Name()))
	}

	return messages
}

func (c *Character) HasStatus(kind string) bool {
	return hasStatusKind(c.statusEffects, kind)
}

// RemoveStatusEffectsOfKind elimina todos los efectos de estado activos de un kind dado
// (ej. limpiar una Quemadura/Veneno con un Antídoto, Bloque 10) y retorna cuántos se
// quitaron.
func (c *Character) RemoveStatusEffectsOfKind(kind string) int {
	kept := make([]StatusEffect, 0, len(c.statusEffects))
	removed := 0
	for _, effect := range c.statusEffects {
		if effect.Kind() == kind {
			removed++
			continue
		}
		kept = append(kept, effect)
	}
	c.statusEffects = kept
	return removed
}

// Disparadores de Combate (Bloque 6) — ver models/trigger.go

// AddTrigger agrega un disparador de combate al personaje.
func (c *Character) AddTrigger(t CombatTrigger) {
	c.triggers = append(c.triggers, t)
}

func (c *Character) Triggers() []CombatTrigger {
	return c.triggers
}

// ResetTriggerUses reinicia el contador de usos de todos los disparadores del personaje.
// Se llama al empezar cada combate (ver game.StartCombat) para que los límites de uso sean
// "por combate" y no se agoten permanentemente en la primera pelea de la partida.
func (c *Character) ResetTriggerUses() {
	for i := range c.triggers {
		c.triggers[i].resetUses()
	}
}

// FireTriggers recorre los disparadores registrados para el evento dado, tira la
// probabilidad y el límite de usos de cada uno, y acumula los mensajes de los que sí
// ocurrieron. Un disparador con probabilidad fallida, sin usos restantes, o cuyo Effect
// decide que no aplica (mensaje vacío) simplemente no aporta nada a la lista.
func (c *Character) FireTriggers(event TriggerEvent, ctx *TriggerContext) []string {
	messages := make([]string, 0)
	for i := range c.triggers {
		if c.triggers[i].Event != event {
			continue
		}
		if msg := c.triggers[i].tryFire(ctx); msg != "" {
			messages = append(messages, msg)
		}
	}
	return messages
}

// Progresión de Talentos (Ampliación Pre-Semana 7)

func (c *Character) PendingTalentPoints() int { return c.pendingTalentPoints }
func (c *Character) BloodthirstPercent() int  { return c.bloodthirstPercent }
func (c *Character) FleetFootedPercent() int  { return c.fleetFootedPercent }
func (c *Character) StatusDurationBonus() int { return c.statusDurationBonus }

// GoldBonusPercent suma el % del talento "Botín Afortunado" con el del accesorio equipado
// (EffectGoldBonus, Bloque 10), si tiene uno.
func (c *Character) GoldBonusPercent() int {
	total := c.goldBonusPercent
	if c.accessory != nil && c.accessory.EffectType() == EffectGoldBonus {
		total += c.accessory.EffectValue()
	}
	return total
}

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
	case TalentSpeed:
		c.speed += option.Magnitude
	case TalentBloodthirst:
		c.bloodthirstPercent += option.Magnitude
	case TalentFleetFooted:
		c.fleetFootedPercent += option.Magnitude

	// Talentos-truco (Bloque 7): los que reaccionan a un evento puntual se resuelven
	// añadiendo un CombatTrigger nuevo vía triggerFromTalent (trigger.go), que centraliza
	// qué builder corresponde a cada talento -- la misma función se usa para reconstruir
	// estos disparadores al cargar una partida guardada, ver RebuildTriggersFromTalents más
	// abajo. Los talentos-truco que no reaccionan a un evento puntual suman directo a su
	// campo pasivo, igual que Sed de Sangre/Pies Ligeros arriba.
	case TalentOpportunistStrike, TalentCounterattack, TalentSecondWind, TalentHarvest:
		if trigger, ok := triggerFromTalent(option); ok {
			c.AddTrigger(trigger)
		}
	case TalentLingeringFlame:
		c.statusDurationBonus += option.Magnitude
	case TalentLuckyLoot:
		c.goldBonusPercent += option.Magnitude
	default:
		return errors.New("talento inválido")
	}

	// Se registra la elección completa (incluidos los talentos numéricos, cuyo efecto ya
	// quedó sumado a las stats base de arriba) para poder reconstruir los CombatTrigger tras
	// cargar una partida guardada: CombatTrigger.Effect es una función y las funciones no
	// se pueden serializar (ver models/savegame.go y RebuildTriggersFromTalents).
	c.appliedTalents = append(c.appliedTalents, option)
	c.pendingTalentPoints--
	return nil
}

// AppliedTalents devuelve el historial completo de talentos elegidos por este personaje.
func (c *Character) AppliedTalents() []TalentOption {
	return c.appliedTalents
}

// RebuildTriggersFromTalents reconstruye los CombatTrigger de los talentos-truco ya
// elegidos, a partir del historial en appliedTalents. Se usa al cargar una partida
// guardada en vez de volver a llamar a ApplyTalent (que ya no está disponible: sumaría las
// stats numéricas por segunda vez). Los talentos puramente numéricos no generan ningún
// trigger -- su efecto ya vive en las stats base que sí se guardaron y restauraron tal
// cual -- así que se ignoran aquí sin error.
func (c *Character) RebuildTriggersFromTalents() {
	for _, option := range c.appliedTalents {
		if trigger, ok := triggerFromTalent(option); ok {
			c.AddTrigger(trigger)
		}
	}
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

// ClaimQuestReward entrega la recompensa de una misión completada y la marca como
// reclamada (Manejo de Errores - Semana 5). El oro y el objeto van al fondo común del
// party, que es quien posee el oro y la mochila compartidos (Bloque 3).
func (c *Character) ClaimQuestReward(index int, party *Party) error {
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

	party.AddGold(quest.rewardGold)
	if quest.rewardItem != nil {
		party.AddToBag(*quest.rewardItem)
	}
	quest.claimed = true
	return nil
}

// Equipamiento (Validaciones Semana 5). Devuelven el objeto previamente equipado (nil si
// no había ninguno) para que el llamador lo regrese a la mochila del party: el equipo
// sigue siendo individual de cada personaje, pero la mochila ahora es compartida por todo
// el party (Bloque 3), así que Character ya no puede empujarle nada por su cuenta.
func (c *Character) EquipWeapon(item *Item) (*Item, error) {
	if item == nil || !item.IsWeapon() {
		return nil, errors.New("el objeto seleccionado no es un arma válida")
	}

	previous := c.weapon
	c.weapon = item
	return previous, nil
}

func (c *Character) EquipArmor(item *Item) (*Item, error) {
	if item == nil || !item.IsArmor() {
		return nil, errors.New("el objeto seleccionado no es una armadura válida")
	}

	previous := c.armor
	c.armor = item
	return previous, nil
}

// EquipAccessory equipa el tercer slot de equipo (Bloque 10): anillos y amuletos con
// efectos pasivos (resistencia elemental, regeneración, +oro, +Velocidad).
func (c *Character) EquipAccessory(item *Item) (*Item, error) {
	if item == nil || !item.IsAccessory() {
		return nil, errors.New("el objeto seleccionado no es un accesorio válido")
	}

	previous := c.accessory
	c.accessory = item
	return previous, nil
}

func (c *Character) LearnSpell(spell Spell) {
	c.spells = append(c.spells, spell)
}

// CanInspect indica si la clase del personaje tiene acceso a la habilidad Inspeccionar
// (Bloque 5): exclusiva de Mago Blanco y Paladín, la recompensa a quien estudia el juego.
func (c *Character) CanInspect() bool {
	return c.class == "Mago Blanco" || c.class == "Paladín"
}

// GainXP suma experiencia y gestiona el aumento de nivel (Level Up). Un personaje caído no
// gana experiencia (Bloque B, Semana 8): subir de nivel curaba por completo, lo que
// premiaba la muerte con una resurrección accidental. Retorna, además de si subió de nivel,
// los mensajes de hechizo aprendido que antes imprimía levelUp directamente (Bloque D,
// Semana 8: models no puede imprimir -- el motor de combate los recoge como eventos y el
// cliente consola los muestra).
func (c *Character) GainXP(amount int) (leveledUp bool, messages []string) {
	if !c.IsAlive() {
		return false, nil
	}
	c.xp += amount
	for c.xp >= c.xpToNext {
		messages = append(messages, c.levelUp()...)
		leveledUp = true
	}
	return leveledUp, messages
}

// levelUp sube un nivel y retorna un mensaje por cada hechizo nuevo aprendido en ese nivel
// (antes los imprimía directamente -- ver la nota en GainXP, Bloque D).
func (c *Character) levelUp() []string {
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

	// Aprendizaje de hechizos por nivel (Bloque 4): resuelve el hueco histórico de que
	// el arsenal mágico nunca crecía tras la creación del personaje. Cada clase tiene su
	// propia progresión en models.SpellBook.
	messages := make([]string, 0)
	for _, spell := range LearnSpellsForLevel(c.class, c.level) {
		c.LearnSpell(spell)
		messages = append(messages, fmt.Sprintf("📖 ¡%s aprendió el hechizo [%s]!", c.name, spell.Name()))
	}
	return messages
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
	accessoryName := "Ninguno"
	if c.accessory != nil {
		accessoryName = c.accessory.Name()
	}

	return fmt.Sprintf(
		"🛡️ HEROE: %s (Clase: %s | Nivel: %d)\n"+
			"❤️  Vida: %d/%d  | 🧪 Maná: %d/%d\n"+
			"⚔️  Ataque Físico: %d (Base: %d) | 🔮 Ataque Mágico: %d (Base: %d)\n"+
			"🛡️ Defensa Física: %d (Base: %d) | 🌀 Defensa Mágica: %d (Base: %d)\n"+
			"🏃 Velocidad: %d (Base: %d)\n"+
			"⭐ XP: %d/%d\n"+
			"🗡️ Arma: %s | 🛡️ Armadura: %s | 🧿 Accesorio: %s",
		c.name, c.class, c.level,
		c.hp, c.maxHP, c.mp, c.maxMP,
		c.EffectivePhysicalAttack(), c.physicalAttack, c.EffectiveMagicAttack(), c.magicAttack,
		c.EffectivePhysicalDefense(), c.physicalDefense, c.EffectiveMagicDefense(), c.magicDefense,
		c.EffectiveSpeed(), c.speed,
		c.xp, c.xpToNext,
		weaponName, armorName, accessoryName,
	)
}
