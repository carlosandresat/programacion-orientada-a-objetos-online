package models

import (
	"fmt"
)

// Tipos de categoría de Ítems
const (
	CategoryWeapon     = "Weapon"
	CategoryArmor      = "Armor"
	CategoryConsumable = "Consumable"
)

// Tipos de efectos especiales para armas
const (
	EffectNone          = "None"
	EffectBoostMagic    = "BoostMagic"    // Aumenta el poder de los hechizos
	EffectDrainMP       = "DrainMP"       // Roba MP al atacar
	EffectDebuffDefense = "DebuffDefense" // Reduce la defensa enemiga
	EffectDebuffAttack  = "DebuffAttack"  // Reduce el ataque enemigo
	EffectLifesteal     = "Lifesteal"     // Roba vida según el daño infligido (%)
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
	}
}

// Getters (Semana 5)
func (i Item) Name() string        { return i.name }
func (i Item) Category() string    { return i.category }
func (i Item) Value() stringValue  { return i.value } // Helper name or Value() int
func (i Item) ValueInt() int       { return i.value }
func (i Item) Price() int         { return i.price }
func (i Item) Element() string     { return i.element }
func (i Item) EffectType() string  { return i.effectType }
func (i Item) EffectValue() int   { return i.effectValue }

// Métodos de verificación
func (i Item) IsWeapon() bool     { return i.category == CategoryWeapon }
func (i Item) IsArmor() bool      { return i.category == CategoryArmor }
func (i Item) IsConsumable() bool { return i.category == CategoryConsumable }
func (i Item) HasEffect() bool    { return i.effectType != EffectNone }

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
		return fmt.Sprintf("%-18s | Arma (ATK: %2d)%s%s | Precio: %3d Oro", i.name, i.value, elemStr, effStr, i.price)

	case CategoryArmor:
		effStr := ""
		if i.effectType == EffectBoostMagic {
			effStr = fmt.Sprintf(" ✨ Magic +%d", i.effectValue)
		}
		return fmt.Sprintf("%-18s | Armadura (DEF: %2d)%s | Precio: %3d Oro", i.name, i.value, effStr, i.price)

	case CategoryConsumable:
		return fmt.Sprintf("%-18s | Consumible (Efecto: %2d) | Precio: %3d Oro", i.name, i.value, i.price)

	default:
		return fmt.Sprintf("%-18s | Precio: %d Oro", i.name, i.price)
	}
}

// Use implementa la interfaz Usable (Semana 6 — Polimorfismo).
// Aplica el efecto del ítem sobre el personaje objetivo y retorna un mensaje descriptivo.
// Solo los Consumibles tienen un efecto real; armas/armaduras devuelven un mensaje neutro.
func (i *Item) Use(target *Character) string {
	if !i.IsConsumable() {
		return fmt.Sprintf("❌ [%s] no puede usarse directamente. Equipa este objeto desde el inventario.", i.name)
	}
	switch {
	case i.name == "Elixir de Maná" || i.name == "Gran Elixir Maná":
		// Consumibles de Maná
		target.RestoreMP(i.value)
		return fmt.Sprintf("🧹 ¡Usaste %s! Restauraste %d puntos de Maná.", i.name, i.value)
	default:
		// Consumibles de Vida (comportamiento por defecto)
		target.Heal(i.value)
		return fmt.Sprintf("✨ ¡Usaste %s! Restauraste %d puntos de Vida.", i.name, i.value)
	}
}

// Catálogo de Ítems Disponibles en la Tienda (Slice de Structs - Semana 3 y 4)
func GetShopCatalog() []Item {
	return []Item{
		// Armas
		NewItem("Gran Espada de Hierro", CategoryWeapon, 25, 120),                                   // Daño puro alto
		NewElementalWeapon("Espada Flamante", 20, 150, ElementFire, EffectNone, 0),                 // Elemental Fuego
		NewElementalWeapon("Martillo de Escarcha", 18, 160, ElementWater, EffectDebuffAttack, 4),   // Aguar/Debuff Atk
		NewElementalWeapon("Daga Ácida", 12, 110, ElementEarth, EffectDebuffDefense, 3),            // Debuff Def
		NewElementalWeapon("Báculo Arcano", 8, 140, ElementNone, EffectBoostMagic, 15),             // Potenciador Mágico
		NewElementalWeapon("Hoja Sangrienta", 15, 180, ElementDark, EffectLifesteal, 20),           // Robavida
		NewElementalWeapon("Arco Tormenta", 16, 170, ElementWind, EffectDrainMP, 5),                // Drena MP

		// Armaduras
		NewItem("Armadura de Cuero", CategoryArmor, 5, 40),
		NewItem("Malla de Hierro", CategoryArmor, 10, 100),
		// Túnica de Mago: armadura con bonificación mágica (se crea con campos manuales)
		{name: "Túnica de Mago", category: CategoryArmor, value: 3, price: 130, element: ElementNone, effectType: EffectBoostMagic, effectValue: 8},
		NewItem("Escamas de Dragón", CategoryArmor, 15, 250),

		// Consumibles
		NewItem("Poción de Vida", CategoryConsumable, 30, 20),
		NewItem("Super Poción", CategoryConsumable, 80, 50),
		NewItem("Elixir de Maná", CategoryConsumable, 20, 25),
		NewItem("Gran Elixir Maná", CategoryConsumable, 50, 60),
	}
}

// Custom type alias stringValue for value to prevent ambiguities if needed, or simply helper
type stringValue = int
