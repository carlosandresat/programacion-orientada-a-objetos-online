package main

import (
	"errors"
	"testing"
)

// Pruebas unitarias con el paquete testing

// Go trae las pruebas incorporadas: no hace falta instalar ningún framework ni librería de
// aserciones. Las reglas son estrictas y hay que respetarlas o el archivo simplemente no
// se ejecuta:
//   1. El archivo debe terminar en _test.go
//   2. Debe estar en el MISMO paquete que el código que prueba
//   3. Cada función de prueba se llama TestAlgo y recibe (t *testing.T)

// TestGetElementalModifierBasico es la forma más simple: un caso, una comprobación.
func TestGetElementalModifierBasico(t *testing.T) {
	got := GetElementalModifier("Fire", "Ice")
	want := 2.0

	if got != want {
		// Errorf marca la prueba como fallida y sigue ejecutando el resto de la función.
		// Úsenlo cuando quieran ver TODOS los fallos de una sola corrida.
		t.Errorf("GetElementalModifier(Fire, Ice) = %v; se esperaba %v", got, want)
	}
}

// TestGetElementalModifier usa el estilo que de verdad se escribe en Go: una tabla de casos
// recorrida con t.Run. Cada caso es una subprueba con su propio nombre, así que si falla
// uno, la salida dice exactamente cuál.
func TestGetElementalModifier(t *testing.T) {
	// La tabla: cada fila es un caso completo, con su nombre y su resultado esperado.
	cases := []struct {
		name     string
		attacker string
		defender string
		want     float64
	}{
		{"fuego es fuerte contra hielo", "Fire", "Ice", 2.0},
		{"fuego es débil contra agua", "Fire", "Water", 0.5},
		{"fuego contra sí mismo es neutral", "Fire", "Fire", 1.0},
		{"agua es fuerte contra fuego", "Water", "Fire", 2.0},
		{"elemento desconocido no modifica", "Plasma", "Ice", 1.0},
		{"defensor desconocido no modifica", "Fire", "Plasma", 1.0},
	}

	for _, c := range cases {
		// t.Run crea una subprueba. Se pueden correr por separado con:
		//   go test -run "TestGetElementalModifier/fuego_es_fuerte" ./06
		t.Run(c.name, func(t *testing.T) {
			got := GetElementalModifier(c.attacker, c.defender)
			if got != c.want {
				t.Errorf("GetElementalModifier(%q, %q) = %v; se esperaba %v",
					c.attacker, c.defender, got, c.want)
			}
		})
	}
}

// TestCalculateDamage comprueba las reglas del cálculo, incluido el mínimo de 1.
func TestCalculateDamage(t *testing.T) {
	cases := []struct {
		name     string
		attack   int
		defense  int
		attacker string
		defender string
		want     int
	}{
		{"daño normal sin ventaja elemental", 50, 20, "Fire", "Fire", 30},
		{"el doble contra un elemento débil", 50, 20, "Fire", "Ice", 60},
		{"la mitad contra un elemento resistente", 50, 20, "Fire", "Water", 15},
		{"defensa altísima deja el mínimo de 1", 10, 999, "Fire", "Fire", 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CalculateDamage(c.attack, c.defense, c.attacker, c.defender, 100)

			// Fatalf marca el fallo y CORTA esta subprueba de inmediato. Se usa cuando
			// seguir no tiene sentido: si hubo un error, comparar el daño daría un segundo
			// mensaje confuso sobre un valor que nunca se calculó.
			if err != nil {
				t.Fatalf("no se esperaba ningún error, llegó: %v", err)
			}

			if got != c.want {
				t.Errorf("daño = %d; se esperaba %d", got, c.want)
			}
		})
	}
}

// TestCalculateDamageObjetivoCaido comprueba el camino del error. Probar que algo falla
// CUANDO DEBE fallar es tan importante como probar que funciona.
func TestCalculateDamageObjetivoCaido(t *testing.T) {
	_, err := CalculateDamage(50, 20, "Fire", "Ice", 0)

	if err == nil {
		t.Fatal("se esperaba un error al atacar a un objetivo con 0 de vida, no llegó ninguno")
	}

	// errors.Is compara por identidad del error, no por su texto. Comparar mensajes con ==
	// es frágil: cualquiera puede corregir una tilde y romper la prueba.
	if !errors.Is(err, ErrDefeated) {
		t.Errorf("se esperaba ErrDefeated, llegó: %v", err)
	}
}
