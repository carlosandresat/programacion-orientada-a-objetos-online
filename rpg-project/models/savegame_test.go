package models

import (
	"encoding/json"
	"testing"
)

// ==================================================
// PRUEBAS DE SERIALIZACIÓN (TESTING EJEMPLO — Semana 8)
// ==================================================
// Este archivo une los dos temas de la semana: prueba (Testing) el sistema de guardado
// (Serialización). El patrón que usa se llama prueba de ida y vuelta (round-trip):
//
//	objeto → DTO → JSON → DTO → objeto
//
// y después se comprueba que lo que salió sea igual a lo que entró. Es la forma correcta de
// probar cualquier serialización, porque falla en cuanto alguien agrega un campo al struct
// y se olvida de agregarlo al DTO — que es exactamente el error más común de este patrón.

// newTestParty arma un roster y un party pequeños pero realistas para las pruebas.
func newTestParty(t *testing.T) (*Roster, *Party) {
	t.Helper() // marca esta función como auxiliar: si algo falla aquí, Go reporta la línea
	// del test que la llamó, no la de adentro. Hace los errores mucho más legibles.

	roster := NewRoster()
	party := NewParty()

	hero := NewCharacter("Arthur", "Paladín")
	mage := NewCharacter("Merlin", "Mago Blanco")

	roster.Add(hero)
	roster.Add(mage)

	if err := party.Add(hero); err != nil {
		t.Fatalf("no se pudo agregar a Arthur al party: %v", err)
	}
	if err := party.Add(mage); err != nil {
		t.Fatalf("no se pudo agregar a Merlin al party: %v", err)
	}

	return roster, party
}

// TestGuardadoYCargaConservaLosDatos es la prueba principal: una partida que da la vuelta
// completa por JSON debe volver idéntica.
func TestGuardadoYCargaConservaLosDatos(t *testing.T) {
	roster, party := newTestParty(t)
	party.AddGold(1250)

	original := party.Members()[0]
	originalName := original.Name()
	originalClass := original.Class()
	originalMaxHP := original.MaxHP()
	originalSpells := len(original.Spells())

	// --- IDA: objeto → DTO → JSON ---
	save := ToSaveGame(roster, party)

	data, err := json.Marshal(save)
	if err != nil {
		t.Fatalf("no se pudo serializar la partida: %v", err)
	}

	// --- VUELTA: JSON → DTO → objeto ---
	var decoded SaveGame
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("no se pudo deserializar la partida: %v", err)
	}

	loadedRoster, loadedParty, err := FromSaveGame(decoded)
	if err != nil {
		t.Fatalf("no se pudo reconstruir la partida: %v", err)
	}

	// --- COMPROBACIONES ---
	if got := len(loadedRoster.Characters()); got != 2 {
		t.Fatalf("el roster cargado tiene %d personajes; se esperaban 2", got)
	}
	if got := loadedParty.Gold(); got != party.Gold() {
		t.Errorf("oro = %d; se esperaba %d", got, party.Gold())
	}

	loaded := loadedParty.Members()[0]
	if loaded.Name() != originalName {
		t.Errorf("nombre = %q; se esperaba %q", loaded.Name(), originalName)
	}
	if loaded.Class() != originalClass {
		t.Errorf("clase = %q; se esperaba %q", loaded.Class(), originalClass)
	}
	if loaded.MaxHP() != originalMaxHP {
		t.Errorf("vida máxima = %d; se esperaba %d", loaded.MaxHP(), originalMaxHP)
	}
	if got := len(loaded.Spells()); got != originalSpells {
		t.Errorf("cantidad de hechizos = %d; se esperaba %d", got, originalSpells)
	}
}

// TestPartyYRosterCompartenLosMismosPunteros comprueba el detalle más sutil del sistema de
// guardado, explicado en el comentario de SaveGame.PartyIndices: el party se guarda como
// ÍNDICES dentro del roster, no como una lista aparte de personajes.
//
// Si se guardara como una lista aparte, al cargar habría dos copias distintas del mismo
// héroe, y todas las comparaciones por puntero (==) que hace el juego dejarían de funcionar
// en silencio: curar al del party no curaría al del roster.
func TestPartyYRosterCompartenLosMismosPunteros(t *testing.T) {
	roster, party := newTestParty(t)

	data, _ := json.Marshal(ToSaveGame(roster, party))
	var decoded SaveGame
	json.Unmarshal(data, &decoded)

	loadedRoster, loadedParty, err := FromSaveGame(decoded)
	if err != nil {
		t.Fatalf("no se pudo reconstruir la partida: %v", err)
	}

	// Comparación por PUNTERO, no por valor: tienen que ser literalmente el mismo objeto.
	if loadedParty.Members()[0] != loadedRoster.Characters()[0] {
		t.Error("el personaje del party y el del roster son objetos distintos; deberían ser " +
			"el mismo puntero, o las comparaciones con == del juego dejan de funcionar")
	}
}

// TestLosTriggersSeReconstruyenAlCargar prueba la limitación fundamental de cualquier
// serialización: una FUNCIÓN no se puede guardar.
//
// CombatTrigger.Effect es un func(...) string con una clausura dentro. No hay formato — ni
// JSON, ni XML, ni binario — capaz de escribir eso en un archivo. La solución del proyecto
// es no intentarlo: se guarda el historial de talentos elegidos (que sí es serializable) y
// al cargar se llama a RebuildTriggersFromTalents para recrear las funciones desde cero.
func TestLosTriggersSeReconstruyenAlCargar(t *testing.T) {
	roster := NewRoster()
	party := NewParty()

	hero := NewCharacter("Arthur", "Warrior")
	roster.Add(hero)
	if err := party.Add(hero); err != nil {
		t.Fatalf("no se pudo agregar al party: %v", err)
	}

	// Subimos de nivel para conseguir el punto de talento que exige ApplyTalent. Al estar
	// en el mismo paquete, el test puede leer el campo privado directamente.
	hero.GainXP(500)
	if hero.pendingTalentPoints == 0 {
		t.Fatal("el personaje debería tener puntos de talento tras subir de nivel")
	}

	// Contraataque es un talento-truco: no suma a una estadística, instala un CombatTrigger
	// (una FUNCIÓN), que es justo lo que no se puede serializar.
	trickTalent := TalentOption{
		Kind:        TalentCounterattack,
		Tier:        TierBase,
		Name:        "Contraataque",
		Description: "Devuelve parte del daño físico recibido",
		Magnitude:   25,
	}

	if err := hero.ApplyTalent(trickTalent); err != nil {
		t.Fatalf("no se pudo aplicar el talento %q: %v", trickTalent.Name, err)
	}
	if len(hero.Triggers()) == 0 {
		t.Fatal("el talento debería haber instalado al menos un trigger antes de guardar")
	}

	// Ida y vuelta completa
	data, _ := json.Marshal(ToSaveGame(roster, party))
	var decoded SaveGame
	json.Unmarshal(data, &decoded)

	_, loadedParty, err := FromSaveGame(decoded)
	if err != nil {
		t.Fatalf("no se pudo reconstruir la partida: %v", err)
	}

	loaded := loadedParty.Members()[0]

	// El JSON nunca contuvo los triggers, pero el personaje cargado debe tenerlos igual:
	// se reconstruyeron a partir de los talentos aplicados.
	if len(loaded.Triggers()) == 0 {
		t.Error("el personaje cargado no tiene triggers: RebuildTriggersFromTalents no los recreó")
	}
	if len(loaded.AppliedTalents()) != len(hero.AppliedTalents()) {
		t.Errorf("talentos aplicados = %d; se esperaban %d",
			len(loaded.AppliedTalents()), len(hero.AppliedTalents()))
	}
}

// TestElJSONGuardadoEsLegible comprueba algo que no es una regla de corrección sino una
// decisión pedagógica del proyecto: el archivo guardado usa MarshalIndent, para que un
// estudiante pueda abrirlo con un editor y entender qué guardó el juego.
func TestElJSONGuardadoEsLegible(t *testing.T) {
	roster, party := newTestParty(t)

	data, err := json.MarshalIndent(ToSaveGame(roster, party), "", "  ")
	if err != nil {
		t.Fatalf("no se pudo serializar: %v", err)
	}

	// Un JSON con sangría tiene saltos de línea; uno compacto es una sola línea larga.
	if len(data) > 0 && !containsNewline(data) {
		t.Error("el JSON guardado no tiene saltos de línea: se serializó compacto en vez de " +
			"con sangría, y deja de ser legible para el jugador")
	}
}

func containsNewline(data []byte) bool {
	for _, b := range data {
		if b == '\n' {
			return true
		}
	}
	return false
}
