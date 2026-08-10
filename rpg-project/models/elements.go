package models

// Constantes para identificar los elementos en el juego
const (
	ElementNone  = "None"
	ElementFire  = "Fire"
	ElementWater = "Water"
	ElementIce   = "Ice"
	ElementEarth = "Earth"
	ElementWind  = "Wind"
	ElementDark  = "Dark"
	ElementLight = "Light"
)

// Listado de todos los elementos interactivos
var Elements = []string{ElementFire, ElementWater, ElementIce, ElementEarth, ElementWind, ElementDark, ElementLight}

// ElementTable representa la matriz de interacciones elementales
// Uso de Map anidado (Demostración Semana 3): map[Atacante]map[Defensor]Multiplicador
//
// Regla de diseño (Bloque 1): ningún elemento puede quedar sin fortaleza (al menos un
// x2.0 en su propia fila) ni sin debilidad como defensor (al menos un x2.0 en su contra
// desde otra fila). Light y Dark son un par mutuamente destructivo (x2.0 en ambas
// direcciones) y neutros (x1.0) al resto de elementos, incluido a sí mismos.
var ElementTable = map[string]map[string]float64{
	ElementFire: {
		ElementFire:  1.0,
		ElementWater: 0.5, // Resistencia (fuego contra agua hace menos daño)
		ElementIce:   2.0, // Efectividad (fuego derrite hielo)
		ElementEarth: 2.0, // Efectividad (fuego vence tierra)
		ElementWind:  1.0,
		ElementDark:  1.0,
		ElementLight: 1.0,
	},
	ElementWater: {
		ElementFire:  2.0, // Efectividad (agua apaga fuego)
		ElementWater: 1.0,
		ElementIce:   0.5, // Resistencia (el agua ya está cerca del hielo)
		ElementEarth: 1.0,
		ElementWind:  0.5, // Resistencia (viento evapora/desvía agua)
		ElementDark:  1.0,
		ElementLight: 1.0,
	},
	ElementIce: {
		ElementFire:  0.5, // Resistencia (el fuego derrite el hielo, no al revés)
		ElementWater: 2.0, // Efectividad (el hielo congela el agua)
		ElementIce:   1.0,
		ElementEarth: 0.5, // Resistencia (la tierra absorbe el frío)
		ElementWind:  2.0, // Efectividad (el hielo frena/quiebra el viento)
		ElementDark:  1.0,
		ElementLight: 1.0,
	},
	ElementEarth: {
		ElementFire:  0.5,
		ElementWater: 1.0,
		ElementIce:   2.0, // Efectividad (la tierra resiste y agrieta el hielo)
		ElementEarth: 1.0,
		ElementWind:  2.0, // Efectividad (tierra/roca contra viento)
		ElementDark:  1.0,
		ElementLight: 1.0,
	},
	ElementWind: {
		ElementFire:  1.0,
		ElementWater: 2.0, // Efectividad (viento agita agua)
		ElementIce:   0.5, // Resistencia (el hielo frena al viento)
		ElementEarth: 2.0, // Efectividad (el viento erosiona la tierra)
		ElementWind:  1.0,
		ElementDark:  1.0,
		ElementLight: 1.0,
	},
	ElementDark: {
		ElementFire:  1.0,
		ElementWater: 1.0,
		ElementIce:   1.0,
		ElementEarth: 1.0,
		ElementWind:  1.0,
		ElementDark:  1.0,
		ElementLight: 2.0, // Efectividad (la oscuridad devora la luz)
	},
	ElementLight: {
		ElementFire:  1.0,
		ElementWater: 1.0,
		ElementIce:   1.0,
		ElementEarth: 1.0,
		ElementWind:  1.0,
		ElementDark:  2.0, // Efectividad (la luz purga la oscuridad)
		ElementLight: 1.0,
	},
}

// GetElementalModifier calcula el multiplicador de daño según el elemento atacante y defensor
func GetElementalModifier(attackerElement, defenderElement string) float64 {
	if attackerElement == ElementNone || defenderElement == ElementNone {
		return 1.0
	}

	if defenderMap, exists := ElementTable[attackerElement]; exists {
		if modifier, ok := defenderMap[defenderElement]; ok {
			return modifier
		}
	}

	return 1.0
}

// GetWeaknesses devuelve los elementos atacantes que son SÚPER EFECTIVOS (x2.0) contra el
// elemento defensor dado. Es la información táctica que revela la habilidad Inspeccionar
// (Bloque 5): a qué elemento conviene cambiar de hechizo para golpear más fuerte.
func GetWeaknesses(defenderElement string) []string {
	weaknesses := make([]string, 0)
	for _, attackerElement := range Elements {
		if GetElementalModifier(attackerElement, defenderElement) >= 2.0 {
			weaknesses = append(weaknesses, attackerElement)
		}
	}
	return weaknesses
}

// GetElementalMessage devuelve un texto explicativo sobre la efectividad del golpe
func GetElementalMessage(modifier float64) string {
	switch {
	case modifier >= 2.0:
		return "💥 ¡Es SÚPER EFECTIVO! (Daño x2)"
	case modifier == 0.5:
		return "🛡️ No es muy efectivo... (Daño x0.5)"
	case modifier == 0.0:
		return "⛔ ¡No surtió EFECTO! El enemigo es inmune (Daño x0)"
	default:
		return ""
	}
}
