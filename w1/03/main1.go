package main

import "fmt"

func main1() {
	// --- SECCIÓN 1: if / else ---
	puntos := 85

	// Caso 1: if estándar (sin paréntesis)
	if puntos >= 90 {
		fmt.Println("Excelente")
	} else if puntos >= 70 { // El 'else' DEBE ir en la misma línea de la llave de cierre '}'
		fmt.Println("Aprobado")
	} else {
		fmt.Println("Reprobado")
	}

	// Caso 2: if con declaración corta previa.
	// 'limite' solo existe dentro del bloque del if/else (ideal para manejo de errores o alcance limpio)
	if limite := 100; puntos < limite {
		fmt.Println("Está dentro del límite permitido", limite)
	}
	// --- SECCIÓN 2: switch ---
	dia := "Lunes"

	// Caso 3: switch estándar (No necesita 'break', se detiene automáticamente al terminar el caso)
	switch dia {
	case "Lunes", "Martes", "Miércoles": // Múltiples valores en un solo caso
		fmt.Println("Día laboral")
	case "Sábado", "Domingo":
		fmt.Println("Fin de semana")
	default:
		fmt.Println("Día no válido")
	}

	// Caso 4: switch sin condición (funciona como un if/else largo y más limpio)
	edad := 18
	switch {
	case edad < 13:
		fmt.Println("Niño")
	case edad >= 13 && edad < 18:
		fmt.Println("Adolescente")
	default:
		fmt.Println("Adulto")
	}
}
