package models

// Constantes para identificar los elementos en el juego
const (
	ElementNone  = "None"
	ElementFire  = "Fire"
	ElementWater = "Water"
	ElementEarth = "Earth"
	ElementWind  = "Wind"
	ElementDark  = "Dark"
)

// Listado de todos los elementos interactivos
var Elements = []string{ElementFire, ElementWater, ElementEarth, ElementWind, ElementDark}

// ElementTable representa la matriz de interacciones elementales
// Uso de Map anidado (Demostración Semana 3): map[Atacante]map[Defensor]Multiplicador
var ElementTable = map[string]map[string]float64{
	ElementFire: {
		ElementFire:  1.0,
		ElementWater: 0.5, // Resistencia (fuego contra agua hace menos daño)
		ElementEarth: 2.0, // Efecividad (fuego vence tierra)
		ElementWind:  1.0,
		ElementDark:  1.0,
	},
	ElementWater: {
		ElementFire:  2.0, // Efectividad (agua apaga fuego)
		ElementWater: 1.0,
		ElementEarth: 1.0,
		ElementWind:  0.5, // Resistencia (viento evapora/desvía agua)
		ElementDark:  1.0,
	},
	ElementEarth: {
		ElementFire:  0.5,
		ElementWater: 1.0,
		ElementEarth: 1.0,
		ElementWind:  2.0, // Efectividad (tierra/roca contra viento)
		ElementDark:  1.0,
	},
	ElementWind: {
		ElementFire:  1.0,
		ElementWater: 2.0, // Efectividad (viento agita agua)
		ElementEarth: 0.5,
		ElementWind:  1.0,
		ElementDark:  1.0,
	},
	ElementDark: {
		ElementFire:  1.0,
		ElementWater: 1.0,
		ElementEarth: 1.0,
		ElementWind:  1.0,
		ElementDark:  0.0, // Inmunidad (oscuridad no afecta oscuridad)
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
