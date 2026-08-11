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
	TalentSpeed           TalentKind = "Speed"       // Bonus permanente a la Velocidad (Bloque 7)
	TalentBloodthirst     TalentKind = "Bloodthirst" // Robavida permanente en ataques físicos
	TalentFleetFooted     TalentKind = "FleetFooted" // Bonus permanente a la probabilidad de huir

	// Talentos-truco (Bloque 7): se apoyan en el motor de disparadores del Bloque 6
	// (ver models/trigger.go) salvo Llama Persistente y Botín Afortunado, que son campos
	// pasivos porque no reaccionan a un evento puntual del turno.
	TalentOpportunistStrike TalentKind = "OpportunistStrike" // Fractura gratis si el objetivo ya tiene un DoT
	TalentCounterattack     TalentKind = "Counterattack"     // % de devolver daño físico recibido
	TalentLingeringFlame    TalentKind = "LingeringFlame"    // +turnos de duración a tus efectos de estado
	TalentSecondWind        TalentKind = "SecondWind"        // Cura % de Vida máx. una vez por combate bajo 25% HP
	TalentHarvest           TalentKind = "Harvest"           // Recupera Maná al derrotar un enemigo
	TalentLuckyLoot         TalentKind = "LuckyLoot"         // +% de Oro obtenido en combate
)

// talentDefinition describe un talento base del pool: su nombre de base, una
// breve descripción del efecto, su magnitud en cada uno de los 3 tiers y a qué
// clases está restringido (vacío = universal, Bloque 7).
type talentDefinition struct {
	kind           TalentKind
	baseName       string
	effect         string // texto corto reutilizado en la descripción, ej. "Ataque Físico"
	magnitudes     [3]int // [Base, Plus, ExtraPlus]
	isPercent      bool   // true para Sed de Sangre / Pies Ligeros (se muestran con %)
	allowedClasses []string
}

// talentPool es el catálogo completo de talentos disponibles al subir de nivel. Desde el
// Bloque 7 mezcla dos familias: talentos numéricos (suman directo a una estadística) y
// talentos-truco (se apoyan en el motor de disparadores del Bloque 6, ver models/trigger.go,
// o en un campo pasivo del Character para los que no reaccionan a un evento puntual).
var talentPool = []talentDefinition{
	// --- Numéricos, universales ---
	{TalentPhysicalAttack, "Fuerza Bruta", "Ataque Físico", [3]int{6, 10, 15}, false, nil},
	{TalentMagicAttack, "Mente Arcana", "Ataque Mágico", [3]int{6, 10, 15}, false, nil},
	{TalentPhysicalDefense, "Piel de Acero", "Defensa Física", [3]int{5, 9, 14}, false, nil},
	{TalentMagicDefense, "Barrera Mística", "Defensa Mágica", [3]int{5, 9, 14}, false, nil},
	{TalentVitality, "Vitalidad", "Vida Máxima", [3]int{25, 45, 70}, false, nil},
	{TalentManaWell, "Pozo de Maná", "Maná Máximo", [3]int{15, 28, 45}, false, nil},
	{TalentSpeed, "Paso Veloz", "Velocidad", [3]int{3, 5, 8}, false, nil},
	{TalentBloodthirst, "Sed de Sangre", "Robavida en ataques físicos", [3]int{5, 9, 14}, true, nil},
	{TalentFleetFooted, "Pies Ligeros", "probabilidad de huir", [3]int{8, 15, 25}, true, nil},

	// --- Trucos, universales ---
	{TalentSecondWind, "Segundo Impulso", "de Vida recuperada al caer bajo el 25% de HP (una vez por combate)", [3]int{20, 30, 45}, true, nil},
	{TalentLuckyLoot, "Botín Afortunado", "de Oro obtenido en combate", [3]int{25, 40, 60}, true, nil},

	// --- Trucos, restringidos por clase ---
	{TalentOpportunistStrike, "Golpe Oportunista", "Defensa Física infligida como [Fractura] gratis a enemigos con un DoT activo", [3]int{6, 10, 15}, false, []string{"Rogue"}},
	{TalentCounterattack, "Contraataque", "probabilidad de devolver el daño físico recibido", [3]int{30, 45, 60}, true, []string{"Warrior"}},
	{TalentLingeringFlame, "Llama Persistente", "turno(s) extra de duración a tus efectos de estado", [3]int{1, 2, 3}, false, []string{"Mago Negro"}},
	{TalentHarvest, "Cosecha", "de Maná recuperado al derrotar a un enemigo", [3]int{8, 14, 22}, false, []string{"Nigromante"}},
}

// allowsClass indica si class puede recibir este talento: un talentDefinition sin
// allowedClasses es universal; si lo tiene, class debe figurar en la lista (Bloque 7).
func (d talentDefinition) allowsClass(class string) bool {
	if len(d.allowedClasses) == 0 {
		return true
	}
	for _, allowed := range d.allowedClasses {
		if allowed == class {
			return true
		}
	}
	return false
}

// tierScale resuelve un valor propio de un talento-truco (ej. duración, usos por combate)
// según el tier, sin pasar por talentDefinition.magnitudes -- útil cuando el disparador
// necesita más de un número y solo uno de ellos es el "Magnitude" mostrado en el menú.
func tierScale(tier TalentTier, base, plus, extraPlus int) int {
	switch tier {
	case TierPlus:
		return plus
	case TierExtraPlus:
		return extraPlus
	default:
		return base
	}
}

func (d talentDefinition) magnitudeFor(tier TalentTier) int {
	return tierScale(tier, d.magnitudes[0], d.magnitudes[1], d.magnitudes[2])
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
	Kind        TalentKind `json:"kind"`
	Tier        TalentTier `json:"tier"`
	Name        string     `json:"name"` // ej. "Fuerza Bruta++"
	Description string     `json:"description"`
	Magnitude   int        `json:"magnitude"`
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

// RollTalentOptions genera las 3 opciones de talento ofrecidas al subir a `level`, ya
// filtradas por la clase del personaje (Bloque 7): un talento con allowedClasses no vacío
// solo puede aparecer para las clases listadas. Es una función pura (sin I/O) para que
// game/talents.go solo se encargue de mostrar el menú y leer la elección del jugador.
func RollTalentOptions(level int, class string) []TalentOption {
	forcedTier, forced := forcedTierForLevel(level)

	eligible := make([]int, 0, len(talentPool))
	for idx, def := range talentPool {
		if def.allowsClass(class) {
			eligible = append(eligible, idx)
		}
	}

	// Elegir hasta 3 talentos base distintos del pool elegible (Semana 3: slices + índices
	// aleatorios). El pool universal ya garantiza al menos 3 opciones para cualquier clase.
	count := 3
	if count > len(eligible) {
		count = len(eligible)
	}
	picks := rand.Perm(len(eligible))[:count]

	options := make([]TalentOption, 0, count)
	for _, pick := range picks {
		def := talentPool[eligible[pick]]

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
