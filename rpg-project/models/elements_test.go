package models

import "testing"

// ==================================================
// PRUEBAS DEL SISTEMA ELEMENTAL (TESTING EJEMPLO — Semana 8)
// ==================================================
// Este archivo es el ejemplo más simple de la clase de Testing: GetElementalModifier es una
// función PURA (mismas entradas, misma salida, sin tocar archivos ni consola ni estado
// global mutable), y eso es justo lo que la hace fácil de probar.
//
// Fíjense en el nombre del archivo y del paquete: elements_test.go, package models. Las dos
// cosas son obligatorias -- un archivo de prueba vive en el MISMO paquete que el código que
// prueba, y por eso puede llamar a funciones no exportadas (ver combat_state_test.go).

// TestGetElementalModifier usa el estilo table-driven, que es el idioma habitual de Go:
// una tabla de casos y un t.Run por cada uno. Agregar un caso nuevo es agregar una fila,
// no copiar y pegar una función entera.
func TestGetElementalModifier(t *testing.T) {
	cases := []struct {
		name     string
		attacker string
		defender string
		want     float64
	}{
		{"fuego derrite el hielo", ElementFire, ElementIce, 2.0},
		{"fuego se apaga contra el agua", ElementFire, ElementWater, 0.5},
		{"agua apaga el fuego", ElementWater, ElementFire, 2.0},
		{"mismo elemento es neutral", ElementFire, ElementFire, 1.0},
		{"la luz purga la oscuridad", ElementLight, ElementDark, 2.0},
		{"la oscuridad devora la luz", ElementDark, ElementLight, 2.0},
		{"la luz es neutral contra el resto", ElementLight, ElementFire, 1.0},
		{"un atacante sin elemento no modifica", ElementNone, ElementIce, 1.0},
		{"un defensor sin elemento no modifica", ElementFire, ElementNone, 1.0},
		{"un elemento inexistente no rompe nada", "Plasma", ElementIce, 1.0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := GetElementalModifier(c.attacker, c.defender)
			if got != c.want {
				t.Errorf("GetElementalModifier(%q, %q) = %v; se esperaba %v",
					c.attacker, c.defender, got, c.want)
			}
		})
	}
}

// TestElementTableRespetaLasReglasDeDiseño es el test más interesante del archivo, porque no
// comprueba un caso concreto sino una REGLA DE DISEÑO del juego, escrita en el comentario de
// ElementTable: ningún elemento puede quedar sin fortaleza ni sin debilidad.
//
// Antes de existir este test, esa regla era una promesa en un comentario que nadie
// verificaba. Ahora, si alguien agrega un octavo elemento y se olvida de darle una
// debilidad, la prueba falla y dice exactamente cuál quedó incompleto.
func TestElementTableRespetaLasReglasDeDiseño(t *testing.T) {
	for _, element := range Elements {
		t.Run("el elemento "+element+" tiene al menos una fortaleza", func(t *testing.T) {
			strong := false
			for _, defender := range Elements {
				if GetElementalModifier(element, defender) >= 2.0 {
					strong = true
					break
				}
			}
			if !strong {
				t.Errorf("%s no es súper efectivo contra ningún elemento: es un atacante inútil", element)
			}
		})

		t.Run("el elemento "+element+" tiene al menos una debilidad", func(t *testing.T) {
			// Reutilizamos la función del propio juego en vez de recorrer la tabla a mano:
			// así el test también comprueba, de paso, que GetWeaknesses funciona.
			if weaknesses := GetWeaknesses(element); len(weaknesses) == 0 {
				t.Errorf("nada es súper efectivo contra %s: es un defensor invencible", element)
			}
		})
	}
}

// TestGetWeaknesses comprueba el resultado concreto que la habilidad Inspeccionar le muestra
// al jugador. Es la función que alimenta el Bestiario.
func TestGetWeaknesses(t *testing.T) {
	cases := []struct {
		defender string
		want     []string
	}{
		{ElementIce, []string{ElementFire, ElementEarth}},
		{ElementLight, []string{ElementDark}},
		{ElementDark, []string{ElementLight}},
	}

	for _, c := range cases {
		t.Run("debilidades de "+c.defender, func(t *testing.T) {
			got := GetWeaknesses(c.defender)

			if len(got) != len(c.want) {
				// Fatalf corta aquí: si la cantidad ya no coincide, comparar elemento por
				// elemento solo produciría un segundo mensaje de error confuso.
				t.Fatalf("GetWeaknesses(%q) = %v; se esperaba %v", c.defender, got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("GetWeaknesses(%q)[%d] = %q; se esperaba %q",
						c.defender, i, got[i], c.want[i])
				}
			}
		})
	}
}
