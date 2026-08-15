package models

import (
	"errors"
	"fmt"
)

// Tipos de categoría de Ítems
const (
	CategoryWeapon     = "Weapon"
	CategoryArmor      = "Armor"
	CategoryAccessory  = "Accessory" // Tercer slot de equipo: anillos y amuletos con efectos pasivos (Bloque 10)
	CategoryConsumable = "Consumable"
	CategoryTome       = "Tome" // Grimorio: enseña un hechizo permanentemente al usarse (Bloque 4)
)

// Tipos de efectos especiales para armas
const (
	EffectNone          = "None"
	EffectBoostMagic    = "BoostMagic"    // Aumenta el poder de los hechizos
	EffectDrainMP       = "DrainMP"       // Roba MP al atacar
	EffectDebuffDefense = "DebuffDefense" // Reduce la defensa enemiga
	EffectDebuffAttack  = "DebuffAttack"  // Reduce el ataque enemigo
	EffectLifesteal     = "Lifesteal"     // Roba vida según el daño infligido (%)

	// EffectMagicDefense (Bloque 10) aumenta la Defensa Mágica al equiparse. Antes ningún
	// ítem otorgaba Defensa Mágica, así que no había forma de prepararse con equipo contra
	// jefes mágicos (ver models/boss.go).
	EffectMagicDefense = "MagicDefense"
)

// Tipos de efectos pasivos para accesorios (Bloque 10, tercer slot de equipo — ver
// Character.accessory en character.go)
const (
	EffectResistElement = "ResistElement" // Reduce % el daño recibido de un elemento (ver Character.ElementResistance)
	EffectRegen         = "Regen"         // Cura HP al inicio de cada turno propio del portador
	EffectGoldBonus     = "GoldBonus"     // % extra de Oro obtenido en combate
	EffectSpeedBoost    = "SpeedBoost"    // Aumenta la Velocidad
)

// Tipos de efecto para los consumibles tácticos (Bloque 10): dan una respuesta concreta a
// un Aturdimiento, una Quemadura o una pelea perdida, más allá de curar Vida/Maná.
const (
	EffectCureDoT            = "CureDoT"            // Antídoto: limpia los efectos de daño continuo activos
	EffectTacticalMagicBoost = "TacticalMagicBoost" // Elixir de Concentración: +Atq. Mágico temporal
	EffectTacticalIronSkin   = "TacticalIronSkin"   // Tónico de Hierro: +Def. Física temporal
	EffectGuaranteedFlee     = "GuaranteedFlee"     // Piedra de Retirada: huida garantizada del combate

	// EffectRevive (Bloque B, Semana 8): Pluma de Fénix, revive a un aliado caído con
	// effectValue% de su Vida máxima (ver Character.Revive). Usable dentro y fuera de
	// combate.
	EffectRevive = "Revive"
)

// Rareza de un ítem (Bloque 10): afecta el prefijo mostrado en menús y, indirectamente, el
// precio que se le asigna en el catálogo. Los Legendarios nunca se venden en la tienda — solo
// caen del botín de jefes (ver models/boss.go, bossLoot).
const (
	RarityCommon    = "Común"
	RarityRare      = "Raro"
	RarityEpic      = "Épico"
	RarityLegendary = "Legendario"
)

// Item representa un objeto del juego (Semana 4 Structs)
type Item struct {
	name        string // Campos no exportados para encapsular estado (Semana 5)
	category    string
	value       int // Daño (Arma), Defensa (Armadura), Curación/MP (Consumible)
	price       int
	element     string
	effectType  string
	effectValue int
	rarity      string // Común/Raro/Épico/Legendario (Bloque 10, ver constantes Rarity*)

	// tomeClass y tomeSpell solo aplican a CategoryTome (Bloque 4): la clase que puede
	// aprovechar el grimorio y el hechizo que enseña al usarse.
	tomeClass string
	tomeSpell Spell
}

// Constructor básico para ítems genéricos / consumibles
func NewItem(name, category string, value, price int) Item {
	return Item{
		name:        name,
		category:    category,
		value:       value,
		price:       price,
		element:     ElementNone,
		effectType:  EffectNone,
		effectValue: 0,
		rarity:      RarityCommon,
	}
}

// Constructor avanzado para armas elementales y con efectos especiales
func NewElementalWeapon(name string, value, price int, element, effectType string, effectValue int) Item {
	return Item{
		name:        name,
		category:    CategoryWeapon,
		value:       value,
		price:       price,
		element:     element,
		effectType:  effectType,
		effectValue: effectValue,
		rarity:      RarityCommon,
	}
}

// NewAccessory construye un accesorio (Bloque 10): el tercer slot de equipo, con un efecto
// pasivo elegido de las constantes Effect* de accesorios de arriba. `element` solo se usa
// cuando effectType es EffectResistElement (el elemento que resiste); en cualquier otro caso
// se pasa ElementNone.
func NewAccessory(name string, price int, element, effectType string, effectValue int, rarity string) Item {
	return Item{
		name:        name,
		category:    CategoryAccessory,
		price:       price,
		element:     element,
		effectType:  effectType,
		effectValue: effectValue,
		rarity:      rarity,
	}
}

// NewTacticalConsumable construye un consumible táctico (Bloque 10): usa el campo
// effectType para decidir su efecto en Item.Use en vez de curar Vida/Maná por defecto (ver
// constantes EffectCureDoT/EffectTacticalMagicBoost/EffectTacticalIronSkin/EffectGuaranteedFlee).
func NewTacticalConsumable(name, effectType string, effectValue, price int, rarity string) Item {
	return Item{
		name:        name,
		category:    CategoryConsumable,
		price:       price,
		element:     ElementNone,
		effectType:  effectType,
		effectValue: effectValue,
		rarity:      rarity,
	}
}

// WithRarity encadena la rareza sobre un ítem ya construido (Bloque 10), para no tener que
// añadir un parámetro de rareza a cada constructor existente.
func (i Item) WithRarity(rarity string) Item {
	i.rarity = rarity
	return i
}

// NewLegendaryDragonFang es el arma Legendaria exclusiva del botín del Gran Dragón Carmesí
// (Bloque 10, ver models/boss.go): los Legendarios solo caen de jefes, nunca se venden en
// la tienda.
func NewLegendaryDragonFang() Item {
	return Item{
		name: "Colmillo del Dragón Carmesí", category: CategoryWeapon,
		value: 32, price: 500, element: ElementFire,
		effectType: EffectLifesteal, effectValue: 15,
		rarity: RarityLegendary,
	}
}

// NewPhoenixFeather construye la Pluma de Fénix (Bloque B, Semana 8): el consumible de
// resurrección, revive a un aliado caído con un 30% de su Vida máxima (ver Character.Revive
// y Item.Use). Precio alto en la tienda a propósito -- revivir es el último recurso, no algo
// que se compre a la ligera -- y también cae del botín de jefes (ver models/boss.go).
func NewPhoenixFeather() Item {
	return NewTacticalConsumable("Pluma de Fénix", EffectRevive, 30, 450, RarityEpic)
}

// NewLegendaryLeviathanHeart es el accesorio Legendario exclusivo del botín del Leviatán de
// las Profundidades (Bloque 10, ver models/boss.go).
func NewLegendaryLeviathanHeart() Item {
	return Item{
		name: "Corazón del Leviatán", category: CategoryAccessory,
		price: 550, element: ElementWater,
		effectType: EffectResistElement, effectValue: 50,
		rarity: RarityLegendary,
	}
}

// NewTome construye un Grimorio (Bloque 4): un ítem consumible especial que, al usarse
// sobre un personaje de la clase correcta, le enseña `spell` para siempre (ver Item.Use
// y Item.CanTeach). Los tomos de clase equivocada no se pueden usar.
func NewTome(name, class string, spell Spell, price int) Item {
	return Item{
		name:      name,
		category:  CategoryTome,
		price:     price,
		element:   spell.Element(),
		tomeClass: class,
		tomeSpell: spell,
		rarity:    RarityCommon,
	}
}

// Getters (Semana 5)
func (i Item) Name() string       { return i.name }
func (i Item) Category() string   { return i.category }
func (i Item) ValueInt() int      { return i.value }
func (i Item) Price() int         { return i.price }
func (i Item) Element() string    { return i.element }
func (i Item) EffectType() string { return i.effectType }
func (i Item) EffectValue() int   { return i.effectValue }
func (i Item) TomeClass() string  { return i.tomeClass }
func (i Item) TomeSpell() Spell   { return i.tomeSpell }
func (i Item) Rarity() string     { return i.rarity }

// Métodos de verificación
func (i Item) IsWeapon() bool     { return i.category == CategoryWeapon }
func (i Item) IsArmor() bool      { return i.category == CategoryArmor }
func (i Item) IsAccessory() bool  { return i.category == CategoryAccessory }
func (i Item) IsConsumable() bool { return i.category == CategoryConsumable }
func (i Item) IsTome() bool       { return i.category == CategoryTome }
func (i Item) HasEffect() bool    { return i.effectType != EffectNone }

// rarityPrefix antepone un ícono corto según la rareza del ítem (Bloque 10), para que se
// distinga de un vistazo en los menús de tienda e inventario sin ocupar mucho espacio.
func (i Item) rarityPrefix() string {
	switch i.rarity {
	case RarityRare:
		return "🔵 "
	case RarityEpic:
		return "🟣 "
	case RarityLegendary:
		return "🟡 "
	default:
		return ""
	}
}

// CanTeach indica si este grimorio puede enseñarse al personaje dado: solo su propia
// clase puede aprovecharlo (Bloque 4). Se valida antes de sacar el ítem de la mochila
// del party, para no consumirlo en un intento fallido.
func (i Item) CanTeach(target *Character) bool {
	return i.category == CategoryTome && target.Class() == i.tomeClass
}

// CanUseOn indica si este consumible puede usarse sobre target sin fallar (Bloque B, Semana
// 8), por el mismo motivo que CanTeach: se valida antes de sacar el ítem de la mochila del
// party, para no consumirlo en un intento fallido. Solo dos casos dependen del estado de vida
// del objetivo -- los mismos que Character.Heal y Character.Revive rechazan: un objeto de
// resurrección (EffectRevive) exige un objetivo caído, y un consumible de Vida (sin efecto
// especial, curación por defecto en Use) exige un objetivo vivo. El resto de consumibles
// (Maná, tácticos, Piedra de Retirada) no dependen de si el objetivo sigue con vida.
func (i Item) CanUseOn(target *Character) error {
	switch {
	case i.effectType == EffectRevive:
		if target.IsAlive() {
			return errors.New("no se puede resucitar a un personaje que sigue con vida")
		}
	case i.IsConsumable() && !i.HasEffect() && i.name != "Elixir de Maná" && i.name != "Gran Elixir Maná":
		if !target.IsAlive() {
			return errors.New("no se puede curar a un personaje caído; usa un objeto o hechizo de resurrección")
		}
	}
	return nil
}

// Description retorna una cadena descriptiva para menús de inventario y tienda
func (i Item) Description() string {
	switch i.category {
	case CategoryWeapon:
		elemStr := ""
		if i.element != ElementNone {
			elemStr = fmt.Sprintf(" [%s]", i.element)
		}
		effStr := ""
		switch i.effectType {
		case EffectBoostMagic:
			effStr = fmt.Sprintf(" ✨ Magic +%d", i.effectValue)
		case EffectDrainMP:
			effStr = fmt.Sprintf(" 🌀 Drain MP +%d", i.effectValue)
		case EffectDebuffDefense:
			effStr = fmt.Sprintf(" 🛡️ Debuff Def -%d", i.effectValue)
		case EffectDebuffAttack:
			effStr = fmt.Sprintf(" ⚔️ Debuff Atk -%d", i.effectValue)
		case EffectLifesteal:
			effStr = fmt.Sprintf(" 🩸 Lifesteal %d%%", i.effectValue)
		}
		return fmt.Sprintf("%s%-18s | Arma (ATK: %2d)%s%s | %s | Precio: %3d Oro", i.rarityPrefix(), i.name, i.value, elemStr, effStr, i.rarity, i.price)

	case CategoryArmor:
		effStr := ""
		if i.effectType == EffectBoostMagic {
			effStr = fmt.Sprintf(" ✨ Magic Atk +%d", i.effectValue)
		} else if i.effectType == EffectMagicDefense {
			effStr = fmt.Sprintf(" 🌀 Magic Def +%d", i.effectValue)
		}
		return fmt.Sprintf("%s%-18s | Armadura (DEF: %2d)%s | %s | Precio: %3d Oro", i.rarityPrefix(), i.name, i.value, effStr, i.rarity, i.price)

	case CategoryAccessory:
		effStr := ""
		switch i.effectType {
		case EffectResistElement:
			effStr = fmt.Sprintf(" 🌀 Resistencia %s -%d%% daño", i.element, i.effectValue)
		case EffectRegen:
			effStr = fmt.Sprintf(" 💚 Regeneración +%d HP/turno", i.effectValue)
		case EffectGoldBonus:
			effStr = fmt.Sprintf(" 🍀 Oro +%d%%", i.effectValue)
		case EffectSpeedBoost:
			effStr = fmt.Sprintf(" 🏃 Velocidad +%d", i.effectValue)
		}
		return fmt.Sprintf("%s%-18s | Accesorio%s | %s | Precio: %3d Oro", i.rarityPrefix(), i.name, effStr, i.rarity, i.price)

	case CategoryConsumable:
		effStr := ""
		switch i.effectType {
		case EffectCureDoT:
			effStr = " 🧪 Cura efectos de daño continuo"
		case EffectTacticalMagicBoost:
			effStr = fmt.Sprintf(" ✨ Atq. Mágico +%d (3 turnos)", i.effectValue)
		case EffectTacticalIronSkin:
			effStr = fmt.Sprintf(" 🛡️ Def. Física +%d (3 turnos)", i.effectValue)
		case EffectGuaranteedFlee:
			effStr = " 💨 Huida garantizada del combate"
		case EffectRevive:
			effStr = fmt.Sprintf(" 🪶 Revive a un caído con %d%% de Vida", i.effectValue)
		default:
			effStr = fmt.Sprintf(" (Efecto: %d)", i.value)
		}
		return fmt.Sprintf("%s%-18s | Consumible%s | %s | Precio: %3d Oro", i.rarityPrefix(), i.name, effStr, i.rarity, i.price)

	case CategoryTome:
		return fmt.Sprintf("%-18s | Grimorio de %-11s — Enseña [%s] | Precio: %3d Oro", i.name, i.tomeClass, i.tomeSpell.Name(), i.price)

	default:
		return fmt.Sprintf("%-18s | Precio: %d Oro", i.name, i.price)
	}
}

// Use implementa la interfaz Usable (Semana 6 — Polimorfismo).
// Aplica el efecto del ítem sobre el personaje objetivo y retorna un mensaje descriptivo.
// Solo los Consumibles tienen un efecto real; armas/armaduras devuelven un mensaje neutro.
func (i *Item) Use(target *Character) string {
	if i.IsTome() {
		if !i.CanTeach(target) {
			return fmt.Sprintf("❌ [%s] es un grimorio de %s. %s no puede aprovecharlo.", i.name, i.tomeClass, target.Name())
		}
		target.LearnSpell(i.tomeSpell)
		return fmt.Sprintf("📖 ¡%s estudia [%s] y aprende el hechizo [%s] para siempre!", target.Name(), i.name, i.tomeSpell.Name())
	}
	if !i.IsConsumable() {
		return fmt.Sprintf("❌ [%s] no puede usarse directamente. Equipa este objeto desde el inventario.", i.name)
	}

	// Consumibles tácticos (Bloque 10): dan una respuesta concreta a un Aturdimiento, una
	// Quemadura o una pelea perdida, en vez de solo curar Vida/Maná.
	switch i.effectType {
	case EffectCureDoT:
		removed := target.RemoveStatusEffectsOfKind(StatusDamageOverTime)
		if removed == 0 {
			return fmt.Sprintf("🧪 ¡Usaste %s! %s no tenía ningún efecto de daño continuo que curar.", i.name, target.Name())
		}
		return fmt.Sprintf("🧪 ¡Usaste %s! %s se libera de %d efecto(s) de daño continuo.", i.name, target.Name(), removed)

	case EffectTacticalMagicBoost:
		target.AddStatusEffect(NewStatusEffect(i.name, StatusBuffMagicAttack, ElementNone, i.effectValue, 3))
		return fmt.Sprintf("✨ ¡Usaste %s! %s gana +%d Ataque Mágico durante 3 turnos.", i.name, target.Name(), i.effectValue)

	case EffectTacticalIronSkin:
		target.AddStatusEffect(NewStatusEffect(i.name, StatusBuffPhysicalDefense, ElementNone, i.effectValue, 3))
		return fmt.Sprintf("🛡️ ¡Usaste %s! %s gana +%d Defensa Física durante 3 turnos.", i.name, target.Name(), i.effectValue)

	case EffectGuaranteedFlee:
		// La huida en sí la resuelve game.executeUseItem al detectar este efecto (necesita
		// terminar el combate, algo que Use() no puede señalizar solo con un string): aquí
		// únicamente se describe el objeto.
		return fmt.Sprintf("💨 %s sostiene en alto [%s], abriendo una vía de escape instantánea.", target.Name(), i.name)

	case EffectRevive:
		if err := target.Revive(i.effectValue); err != nil {
			return fmt.Sprintf("❌ %s", err)
		}
		return fmt.Sprintf("🪶 ¡Usaste %s! %s vuelve a levantarse con %d%% de su Vida máxima.", i.name, target.Name(), i.effectValue)
	}

	switch {
	case i.name == "Elixir de Maná" || i.name == "Gran Elixir Maná":
		// Consumibles de Maná
		target.RestoreMP(i.value)
		return fmt.Sprintf("🧹 ¡Usaste %s! Restauraste %d puntos de Maná.", i.name, i.value)
	default:
		// Consumibles de Vida (comportamiento por defecto)
		if err := target.Heal(i.value); err != nil {
			return fmt.Sprintf("❌ %s", err)
		}
		return fmt.Sprintf("✨ ¡Usaste %s! Restauraste %d puntos de Vida.", i.name, i.value)
	}
}

// Catálogo de Ítems Disponibles en la Tienda (Slice de Structs - Semana 3 y 4)
// Bloque 10: de 15 a ~30 ítems, rellenando el salto de precios entre el equipo inicial y el
// de 250 de oro, y sumando armaduras con Defensa Mágica, accesorios (tercer slot) y
// consumibles tácticos. Los Legendarios (NewLegendaryDragonFang, NewLegendaryLeviathanHeart)
// no aparecen aquí a propósito: solo caen del botín de jefes (ver models/boss.go).
func GetShopCatalog() []Item {
	return []Item{
		// Armas
		NewItem("Espada Corta", CategoryWeapon, 12, 60).WithRarity(RarityCommon),                                        // Relleno barato, entre el equipo inicial y las elementales
		NewItem("Gran Espada de Hierro", CategoryWeapon, 25, 120).WithRarity(RarityCommon),                              // Daño puro alto
		NewElementalWeapon("Espada Flamante", 20, 150, ElementFire, EffectNone, 0).WithRarity(RarityRare),               // Elemental Fuego
		NewElementalWeapon("Martillo de Escarcha", 18, 160, ElementWater, EffectDebuffAttack, 4).WithRarity(RarityRare), // Aguar/Debuff Atk
		NewElementalWeapon("Daga Ácida", 12, 110, ElementEarth, EffectDebuffDefense, 3).WithRarity(RarityCommon),        // Debuff Def
		NewElementalWeapon("Báculo Arcano", 8, 140, ElementNone, EffectBoostMagic, 15).WithRarity(RarityRare),           // Potenciador Mágico
		NewElementalWeapon("Vara Encantada", 10, 200, ElementNone, EffectBoostMagic, 22).WithRarity(RarityRare),         // Relleno de gama alta para magos
		NewElementalWeapon("Hoja Sangrienta", 15, 180, ElementDark, EffectLifesteal, 20).WithRarity(RarityEpic),         // Robavida
		NewElementalWeapon("Arco Tormenta", 16, 170, ElementWind, EffectDrainMP, 5).WithRarity(RarityRare),              // Drena MP
		NewItem("Hacha Colosal", CategoryWeapon, 28, 220).WithRarity(RarityRare),                                        // Relleno de gama alta, daño puro

		// Armaduras
		NewItem("Armadura de Cuero", CategoryArmor, 5, 40).WithRarity(RarityCommon),
		{name: "Escudo de Roble", category: CategoryArmor, value: 7, price: 65, element: ElementNone, effectType: EffectNone, rarity: RarityCommon}, // Relleno barato
		NewItem("Malla de Hierro", CategoryArmor, 10, 100).WithRarity(RarityCommon),
		// Túnica de Mago: armadura con bonificación de Ataque Mágico (se crea con campos manuales)
		{name: "Túnica de Mago", category: CategoryArmor, value: 3, price: 130, element: ElementNone, effectType: EffectBoostMagic, effectValue: 8, rarity: RarityRare},
		// Manto Sagrado: primera armadura del catálogo que otorga Defensa Mágica (Bloque 10)
		{name: "Manto Sagrado", category: CategoryArmor, value: 8, price: 170, element: ElementNone, effectType: EffectMagicDefense, effectValue: 10, rarity: RarityRare},
		NewItem("Escamas de Dragón", CategoryArmor, 15, 250).WithRarity(RarityEpic),
		NewItem("Placa del Guardián", CategoryArmor, 20, 300).WithRarity(RarityEpic), // Relleno de gama alta

		// Accesorios (Bloque 10 — tercer slot de equipo, ver Character.EquipAccessory)
		NewAccessory("Botas Veloces", 120, ElementNone, EffectSpeedBoost, 6, RarityCommon),
		NewAccessory("Anillo del Mercader", 130, ElementNone, EffectGoldBonus, 20, RarityCommon),
		NewAccessory("Amuleto de Regeneración", 140, ElementNone, EffectRegen, 8, RarityRare),
		NewAccessory("Anillo de Escamas de Hielo", 150, ElementIce, EffectResistElement, 30, RarityRare),

		// Consumibles de Vida/Maná
		NewItem("Poción de Vida", CategoryConsumable, 30, 20).WithRarity(RarityCommon),
		NewItem("Super Poción", CategoryConsumable, 80, 50).WithRarity(RarityCommon),
		NewItem("Poción Suprema", CategoryConsumable, 150, 130).WithRarity(RarityEpic), // Relleno de gama alta
		NewItem("Elixir de Maná", CategoryConsumable, 20, 25).WithRarity(RarityCommon),
		NewItem("Gran Elixir Maná", CategoryConsumable, 50, 60).WithRarity(RarityCommon),

		// Consumibles tácticos (Bloque 10): respuesta concreta a un Aturdimiento, una
		// Quemadura o una pelea perdida — hoy no había ninguna.
		NewTacticalConsumable("Antídoto", EffectCureDoT, 0, 25, RarityCommon),
		NewTacticalConsumable("Elixir de Concentración", EffectTacticalMagicBoost, 6, 45, RarityRare),
		NewTacticalConsumable("Tónico de Hierro", EffectTacticalIronSkin, 6, 40, RarityRare),
		NewTacticalConsumable("Piedra de Retirada", EffectGuaranteedFlee, 0, 60, RarityRare),

		// Resurrección (Bloque B, Semana 8): precio alto a propósito -- revivir a un aliado
		// caído es una decisión de último recurso, no algo que se compre a la ligera.
		NewPhoenixFeather(),
	}
}

// GetTomeCatalog agrupa los Grimorios disponibles en la sección "Grimorio" de la tienda
// (Bloque 4): comprar y usar un tomo enseña permanentemente un hechizo avanzado de la
// progresión de esa clase (models.SpellBook) sin esperar a subir de nivel. Cada tomo
// referencia el mismo hechizo por nombre vía FindTaughtSpell en vez de duplicar su
// definición, así ambos caminos de aprendizaje quedan siempre sincronizados.
func GetTomeCatalog() []Item {
	tomes := []struct {
		itemName  string
		class     string
		spellName string
		price     int
	}{
		{"Grimorio: Furia Berserker", "Warrior", "Furia Berserker", 180},
		{"Grimorio: Emboscada Letal", "Rogue", "Emboscada Letal", 190},
		{"Grimorio: Resplandor Divino", "Paladín", "Resplandor Divino", 200},
		{"Grimorio: Restauración Total", "Mago Blanco", "Restauración Total", 210},
		{"Grimorio: Infierno", "Mago Negro", "Infierno", 260},
		{"Grimorio: Absorción Vital", "Nigromante", "Absorción Vital", 220},
		{"Grimorio: Vendaval Cortante", "Cazador", "Vendaval Cortante", 190},
	}

	catalog := make([]Item, 0, len(tomes))
	for _, t := range tomes {
		if spell, ok := FindTaughtSpell(t.class, t.spellName); ok {
			catalog = append(catalog, NewTome(t.itemName, t.class, spell, t.price))
		}
	}
	return catalog
}
