package models

import "fmt"

// Spell representa un hechizo mágico que puede aprender y lanzar un personaje (Semana 4 Structs)
type Spell struct {
	name      string // Campos no exportados (Encapsulamiento Semana 5)
	element   string
	mpCost    int
	power     int
	spellType string // "Damage", "Heal", "Buff"
}

// Constructor (Factory Function - Semana 4)
func NewSpell(name, element, spellType string, mpCost, power int) Spell {
	return Spell{
		name:      name,
		element:   element,
		spellType: spellType,
		mpCost:    mpCost,
		power:     power,
	}
}

// Getters (Encapsulación - Semana 5)
func (s Spell) Name() string      { return s.name }
func (s Spell) Element() string   { return s.element }
func (s Spell) MPCost() int       { return s.mpCost }
func (s Spell) Power() int        { return s.power }
func (s Spell) SpellType() string { return s.spellType }

// Description retorna una cadena descriptiva para mostrar en menús (Receptor por valor - Semana 4)
func (s Spell) Description() string {
	switch s.spellType {
	case "Damage":
		return fmt.Sprintf("%-15s | Tipo: Daño (%-5s) | Costo MP: %2d | Poder: %d", s.name, s.element, s.mpCost, s.power)
	case "Heal":
		return fmt.Sprintf("%-15s | Tipo: Curación        | Costo MP: %2d | Poder: %d", s.name, s.mpCost, s.power)
	case "Buff":
		return fmt.Sprintf("%-15s | Tipo: Potenciador     | Costo MP: %2d | Bonus: +%d ATK", s.name, s.mpCost, s.power)
	default:
		return fmt.Sprintf("%-15s | Costo MP: %d", s.name, s.mpCost)
	}
}
