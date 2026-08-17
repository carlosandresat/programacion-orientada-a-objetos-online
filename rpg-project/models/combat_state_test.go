package models

import "testing"

// ==================================================
// PRUEBAS DEL MOTOR CTB (TESTING EJEMPLO — Semana 8)
// ==================================================
// Este archivo prueba la regla de balance más importante del juego, la que motivó todo el
// Bloque C: con el sistema CTB (Charge Time), la Velocidad decide CUÁNTAS VECES actúa un
// combatiente, no solo quién empieza. Un personaje con el doble de Velocidad debe actuar
// exactamente el doble de veces.
//
// Antes de este archivo, esa regla se comprobaba jugando y mirando. Eso funciona una vez;
// un test lo comprueba en cada cambio, para siempre.
//
// Nota sobre el paquete: al estar en `package models` podemos llamar a advanceToNextActor y
// a ctThreshold, que NO están exportados. Un test externo (package models_test) solo vería
// la API pública. Poder probar los detalles internos es una de las razones de la convención
// de Go de poner el test junto al código.

// newTestEnemy arma un enemigo mínimo con la Velocidad que nos interese. El resto de stats
// dan igual para estas pruebas: solo nos importa que esté vivo y que tenga esa Velocidad.
//
// Extraer esto a una función auxiliar mantiene cada test legible: la prueba habla de
// velocidades, no de los once parámetros de NewEnemy.
func newTestEnemy(name string, speed int) *Enemy {
	return NewEnemy(name, ElementNone, 1, 9999, 10, 10, 0, 0, speed, 0, 0)
}

// simulateActions ejecuta el bucle de ticks del CTB tal como lo hace AdvanceCombat: pide el
// siguiente actor y le descuenta el costo de una acción estándar, conservando el excedente.
// Devuelve cuántas veces actuó cada combatiente.
func simulateActions(actors []initiativeActor, actionCount int) map[string]int {
	ct := make(map[Combatant]int, len(actors))
	for _, a := range actors {
		ct[a.combatant()] = 0
	}

	counts := make(map[string]int)
	for i := 0; i < actionCount; i++ {
		actor := advanceToNextActor(ct, actors)
		combatant := actor.combatant()
		counts[combatant.Name()]++
		// El excedente se conserva a propósito (resta, no puesta a cero): es lo que hace que
		// la frecuencia de turnos sea proporcional a la Velocidad y no se pierda nada.
		ct[combatant] -= ctThreshold
	}
	return counts
}

// TestVelocidadDobleDaTurnosDobles es la prueba central del Bloque C, y está copiada
// literalmente del criterio de verificación que fijó el roadmap de la Semana 8.
func TestVelocidadDobleDaTurnosDobles(t *testing.T) {
	fast := newTestEnemy("Veloz", 18)
	slow := newTestEnemy("Lento", 9)

	actors := []initiativeActor{{enemy: fast}, {enemy: slow}}
	counts := simulateActions(actors, 300)

	// 18 es exactamente el doble de 9, así que de cada 3 acciones, 2 deben ser del veloz.
	wantFast, wantSlow := 200, 100

	if counts["Veloz"] != wantFast {
		t.Errorf("el combatiente veloz actuó %d veces; se esperaban %d", counts["Veloz"], wantFast)
	}
	if counts["Lento"] != wantSlow {
		t.Errorf("el combatiente lento actuó %d veces; se esperaban %d", counts["Lento"], wantSlow)
	}
}

// TestVelocidadIgualAlternaTurnos comprueba el caso más básico: a igual Velocidad, los dos
// actúan la misma cantidad de veces.
func TestVelocidadIgualAlternaTurnos(t *testing.T) {
	a := newTestEnemy("Gemelo A", 12)
	b := newTestEnemy("Gemelo B", 12)

	counts := simulateActions([]initiativeActor{{enemy: a}, {enemy: b}}, 200)

	if counts["Gemelo A"] != counts["Gemelo B"] {
		t.Errorf("con la misma Velocidad los turnos deberían repartirse por igual, pero fueron %d y %d",
			counts["Gemelo A"], counts["Gemelo B"])
	}
}

// TestNadieSeQuedaSinActuar comprueba que no haya inanición: aunque el rango de Velocidades
// del juego va de 8 a 18, hasta el más lento debe llegar a actuar.
//
// Este es exactamente el riesgo que documentó el roadmap: con las Velocidades ANTERIORES a
// la compresión del Bloque C.1 (que llegaban a 44 contra 4), el más lento actuaba una vez
// por cada once del más rápido. Este test es lo que impide que esa situación vuelva sin que
// nadie se dé cuenta.
func TestNadieSeQuedaSinActuar(t *testing.T) {
	slowest := newTestEnemy("Paladín", 8) // la clase más lenta tras el Bloque C.1
	fastest := newTestEnemy("Rogue", 18)  // la más rápida
	middle := newTestEnemy("Warrior", 10)

	actors := []initiativeActor{{enemy: slowest}, {enemy: fastest}, {enemy: middle}}
	counts := simulateActions(actors, 200)

	for _, name := range []string{"Paladín", "Rogue", "Warrior"} {
		if counts[name] == 0 {
			t.Errorf("%s no actuó ni una sola vez en 200 acciones", name)
		}
	}

	// La proporción máxima del juego es 18/8 = 2.25: notable, pero no injugable.
	ratio := float64(counts["Rogue"]) / float64(counts["Paladín"])
	if ratio > 2.5 {
		t.Errorf("el más rápido actuó %.2f veces por cada turno del más lento; el diseño del "+
			"Bloque C fija un máximo de 2.25", ratio)
	}
}

// TestCombatienteCaidoNoActua comprueba que un combatiente sin vida deja de sumar CT y no
// vuelve a aparecer en el orden de turnos.
func TestCombatienteCaidoNoActua(t *testing.T) {
	alive := newTestEnemy("Vivo", 10)
	dead := newTestEnemy("Caído", 30) // mucho más rápido, pero va a morir

	dead.TakeDamage(99999)
	if dead.IsAlive() {
		t.Fatal("el enemigo debería estar derrotado tras recibir daño masivo")
	}

	counts := simulateActions([]initiativeActor{{enemy: alive}, {enemy: dead}}, 50)

	if counts["Caído"] != 0 {
		t.Errorf("un combatiente derrotado actuó %d veces; no debería actuar nunca", counts["Caído"])
	}
	if counts["Vivo"] != 50 {
		t.Errorf("el único combatiente vivo actuó %d veces; se esperaban las 50", counts["Vivo"])
	}
}
