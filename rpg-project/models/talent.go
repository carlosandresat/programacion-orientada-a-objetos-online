package models

import (
	"fmt"
	"math/rand"
)

// ==================================================
// TALENTOS (Ampliación de Gameplay Pre-Semana 7)
// ==================================================
// Cada nivel el jugador elige uno de 3 talentos ofrecidos. Cada talento base
// puede aparecer en 3 niveles de potencia (Base/Plus/ExtraPlus); en niveles
// múltiplos de 5 las 3 opciones salen en Plus, y en múltiplos de 10 en
// ExtraPlus. Fuera de esos niveles especiales, cada opción tiene una chance
// baja de "subir de categoría" por su cuenta.

// TalentTier indica el nivel de potencia de una opción de talento
type TalentTier string

const (
	TierBase      TalentTier = "Base"
	TierPlus      TalentTier = "Plus"      // "+"
	TierExtraPlus TalentTier = "ExtraPlus" // "++"
)

func (t TalentTier) suffix() string {
	switch t {
	case TierPlus:
		return "+"
	case TierExtraPlus:
		return "++"
	default:
		return ""
	}
}

// TalentKind identifica qué mejora otorga el talento
type TalentKind string

const (
	TalentPhysicalAttack  TalentKind = "PhysicalAttack"
	TalentMagicAttack     TalentKind = "MagicAttack"
	TalentPhysicalDefense TalentKind = "PhysicalDefense"
	TalentMagicDefense    TalentKind = "MagicDefense"
	TalentVitality        TalentKind = "Vitality"
	TalentManaWell        TalentKind = "ManaWell"
	TalentBloodthirst     TalentKind = "Bloodthirst" // Robavida permanente en ataques físicos
	TalentFleetFooted     TalentKind = "FleetFooted" // Bonus permanente a la probabilidad de huir
)

// talentDefinition describe un talento base del pool: su nombre de base, una
// breve descripción del efecto y su magnitud en cada uno de los 3 tiers.
type talentDefinition struct {
	kind       TalentKind
	baseName   string
	effect     string // texto corto reutilizado en la descripción, ej. "Ataque Físico"
	magnitudes [3]int // [Base, Plus, ExtraPlus]
	isPercent  bool   // true para Sed de Sangre / Pies Ligeros (se muestran con %)
}

// talentPool es el catálogo completo de talentos disponibles al subir de nivel.
var talentPool = []talentDefinition{
	{TalentPhysicalAttack, "Fuerza Bruta", "Ataque Físico", [3]int{6, 10, 15}, false},
	{TalentMagicAttack, "Mente Arcana", "Ataque Mágico", [3]int{6, 10, 15}, false},
	{TalentPhysicalDefense, "Piel de Acero", "Defensa Física", [3]int{5, 9, 14}, false},
	{TalentMagicDefense, "Barrera Mística", "Defensa Mágica", [3]int{5, 9, 14}, false},
	{TalentVitality, "Vitalidad", "Vida Máxima", [3]int{25, 45, 70}, false},
	{TalentManaWell, "Pozo de Maná", "Maná Máximo", [3]int{15, 28, 45}, false},
	{TalentBloodthirst, "Sed de Sangre", "Robavida en ataques físicos", [3]int{5, 9, 14}, true},
	{TalentFleetFooted, "Pies Ligeros", "probabilidad de huir", [3]int{8, 15, 25}, true},
}

func (d talentDefinition) magnitudeFor(tier TalentTier) int {
	switch tier {
	case TierPlus:
		return d.magnitudes[1]
	case TierExtraPlus:
		return d.magnitudes[2]
	default:
		return d.magnitudes[0]
	}
}

func (d talentDefinition) describe(tier TalentTier) string {
	magnitude := d.magnitudeFor(tier)
	unit := ""
	if d.isPercent {
		unit = "%"
	}
	return fmt.Sprintf("%s%s: +%d%s %s", d.baseName, tier.suffix(), magnitude, unit, d.effect)
}

// TalentOption es una de las 3 alternativas ofrecidas al subir de nivel
type TalentOption struct {
	Kind        TalentKind
	Tier        TalentTier
	Name        string // ej. "Fuerza Bruta++"
	Description string
	Magnitude   int
}

// rollTier decide el tier de una opción cuando el nivel no fuerza uno:
// Base 85% / Plus 12% / Extra Plus 3%.
func rollTier() TalentTier {
	roll := rand.Intn(100)
	switch {
	case roll < 85:
		return TierBase
	case roll < 97:
		return TierPlus
	default:
		return TierExtraPlus
	}
}

// forcedTierForLevel indica si el nivel obliga a un tier fijo para las 3 opciones:
// múltiplos de 10 → ExtraPlus, múltiplos de 5 → Plus, cualquier otro → sin forzar.
func forcedTierForLevel(level int) (TalentTier, bool) {
	if level%10 == 0 {
		return TierExtraPlus, true
	}
	if level%5 == 0 {
		return TierPlus, true
	}
	return TierBase, false
}

// RollTalentOptions genera las 3 opciones de talento ofrecidas al subir a `level`.
// Es una función pura (sin I/O) para que game/talents.go solo se encargue de
// mostrar el menú y leer la elección del jugador.
func RollTalentOptions(level int) []TalentOption {
	forcedTier, forced := forcedTierForLevel(level)

	// Elegir 3 talentos base distintos del pool (Semana 3: slices + índices aleatorios)
	indices := rand.Perm(len(talentPool))[:3]

	options := make([]TalentOption, 0, 3)
	for _, idx := range indices {
		def := talentPool[idx]

		tier := forcedTier
		if !forced {
			tier = rollTier()
		}

		options = append(options, TalentOption{
			Kind:        def.kind,
			Tier:        tier,
			Name:        def.baseName + tier.suffix(),
			Description: def.describe(tier),
			Magnitude:   def.magnitudeFor(tier),
		})
	}

	return options
}
