package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"rpg-project/models"
)

// ==================================================
// PRUEBAS DE LA API DE LA SALA (TESTING EJEMPLO — Semana 8)
// ==================================================
// Este archivo prueba el servidor web con net/http/httptest, que resuelve el problema
// evidente de probar una API: levantar un servidor de verdad es lento, ocupa un puerto que
// puede estar en uso, y obliga a acordarse de apagarlo.
//
// httptest.NewRecorder es un http.ResponseWriter falso que guarda la respuesta en memoria
// en vez de mandarla por un socket. Llamamos al handler como a cualquier otra función y
// después revisamos qué escribió. Sin red, sin puertos, instantáneo.

// newTestRoom arma una sala limpia para cada prueba. Es importante que cada test tenga la
// suya: la sala guarda estado (asientos ocupados, combate empezado) y compartirla haría que
// una prueba dependiera de si otra corrió antes -- el error clásico que hace que un test
// pase solo y falle en conjunto.
func newTestRoom(t *testing.T) *Room {
	t.Helper()
	return NewRoom(defaultPool())
}

// joinRoom sienta a un jugador y devuelve su token, fallando la prueba si algo sale mal.
func joinRoom(t *testing.T, room *Room, poolIndex int, name string) string {
	t.Helper()

	body := strings.NewReader(`{"poolIndex":` + strconv.Itoa(poolIndex) + `,"playerName":"` + name + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/join", body)
	rec := httptest.NewRecorder()

	handleJoin(room)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/join respondió %d; se esperaba 200. Cuerpo: %s", rec.Code, rec.Body)
	}

	var resp joinResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("la respuesta de /api/join no era JSON válido: %v", err)
	}
	return resp.Token
}

// TestJoinDevuelveTokenYMarcaAnfitrion comprueba la regla del lobby: el primero en sentarse
// es el anfitrión, y solo él puede iniciar el combate.
func TestJoinDevuelveTokenYMarcaAnfitrion(t *testing.T) {
	room := newTestRoom(t)

	req := httptest.NewRequest(http.MethodPost, "/api/join",
		strings.NewReader(`{"poolIndex":0,"playerName":"Ana"}`))
	rec := httptest.NewRecorder()

	handleJoin(room)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d; se esperaba 200", rec.Code)
	}

	var first joinResponse
	if err := json.NewDecoder(rec.Body).Decode(&first); err != nil {
		t.Fatalf("respuesta inválida: %v", err)
	}
	if first.Token == "" {
		t.Error("el token llegó vacío: sin él, el jugador no puede hacer nada más")
	}
	if !first.IsHost {
		t.Error("el primer jugador en unirse debería ser el anfitrión")
	}

	// El segundo NO debe ser anfitrión
	rec2 := httptest.NewRecorder()
	handleJoin(room)(rec2, httptest.NewRequest(http.MethodPost, "/api/join",
		strings.NewReader(`{"poolIndex":1,"playerName":"Beto"}`)))

	var second joinResponse
	json.NewDecoder(rec2.Body).Decode(&second)

	if second.IsHost {
		t.Error("el segundo jugador no debería ser anfitrión")
	}
	if second.Token == first.Token {
		t.Error("dos jugadores distintos recibieron el mismo token")
	}
}

// TestStateConTokenInvalidoDevuelve401 comprueba que no hay espectadores anónimos: sin un
// token de un asiento real, no se ve el estado de la sala.
func TestStateConTokenInvalidoDevuelve401(t *testing.T) {
	room := newTestRoom(t)

	req := httptest.NewRequest(http.MethodGet, "/api/state?token=token-inventado", nil)
	rec := httptest.NewRecorder()

	handleState(room)(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("código = %d; se esperaba %d para un token desconocido",
			rec.Code, http.StatusUnauthorized)
	}
}

// TestNoSePuedeActuarFueraDeTurno es la regla de seguridad más importante de la demo, y la
// razón por la que la validación vive en el SERVIDOR y no en el navegador: un cliente
// modificado puede mandar lo que quiera, así que el servidor tiene que ser quien diga que no.
func TestNoSePuedeActuarFueraDeTurno(t *testing.T) {
	room := newTestRoom(t)

	hostToken := joinRoom(t, room, 0, "Ana")
	guestToken := joinRoom(t, room, 1, "Beto")

	if err := room.Start(hostToken, "Coloso de Tormenta"); err != nil {
		t.Fatalf("no se pudo iniciar el combate: %v", err)
	}

	// Averiguamos de quién es el turno para mandar la acción con el token EQUIVOCADO.
	hostView, err := room.StateFor(hostToken)
	if err != nil {
		t.Fatalf("no se pudo leer el estado: %v", err)
	}

	wrongToken := guestToken
	if !hostView.YourTurn {
		wrongToken = hostToken // si le toca al invitado, el equivocado es el anfitrión
	}

	req := httptest.NewRequest(http.MethodPost, "/api/action",
		strings.NewReader(`{"token":"`+wrongToken+`","kind":"attack","enemyTargetIndex":0}`))
	rec := httptest.NewRecorder()

	handleAction(room)(rec, req)

	// 409 Conflict: la petición está bien formada, pero el estado del juego no la permite.
	// No es 400 (el cliente no se equivocó al escribirla) ni 401 (el token es válido).
	if rec.Code != http.StatusConflict {
		t.Errorf("código = %d; se esperaba %d al actuar fuera de turno",
			rec.Code, http.StatusConflict)
	}
	if !strings.Contains(rec.Body.String(), "no es tu turno") {
		t.Errorf("el mensaje de error no explica el problema: %s", rec.Body)
	}
}

// TestSoloElAnfitrionPuedeIniciar comprueba la otra regla de permisos del lobby.
func TestSoloElAnfitrionPuedeIniciar(t *testing.T) {
	room := newTestRoom(t)

	joinRoom(t, room, 0, "Ana") // anfitrión
	guestToken := joinRoom(t, room, 1, "Beto")

	req := httptest.NewRequest(http.MethodPost, "/api/start",
		strings.NewReader(`{"token":"`+guestToken+`"}`))
	rec := httptest.NewRecorder()

	handleStart(room)(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("código = %d; se esperaba %d: un invitado no puede iniciar el combate",
			rec.Code, http.StatusConflict)
	}
}

// TestMetodoIncorrectoDevuelve405 comprueba que cada endpoint acepte solo su verbo.
func TestMetodoIncorrectoDevuelve405(t *testing.T) {
	room := newTestRoom(t)

	cases := []struct {
		name    string
		method  string
		handler http.HandlerFunc
	}{
		{"join solo acepta POST", http.MethodGet, handleJoin(room)},
		{"state solo acepta GET", http.MethodPost, handleState(room)},
		{"action solo acepta POST", http.MethodGet, handleAction(room)},
		{"pool solo acepta GET", http.MethodDelete, handlePool(room)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c.handler(rec, httptest.NewRequest(c.method, "/", nil))

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("código = %d; se esperaba %d", rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}

// TestCuerpoInvalidoDevuelve400 comprueba que un JSON mal formado no tumbe el servidor.
func TestCuerpoInvalidoDevuelve400(t *testing.T) {
	room := newTestRoom(t)

	req := httptest.NewRequest(http.MethodPost, "/api/join",
		strings.NewReader("esto no es json"))
	rec := httptest.NewRecorder()

	handleJoin(room)(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("código = %d; se esperaba %d", rec.Code, http.StatusBadRequest)
	}
}

// TestSalaResisteJoinsSimultaneos es la prueba que justifica el sync.RWMutex de Room, y el
// cierre natural del hilo de concurrencia de la Semana 7: cada petición HTTP corre en su
// propia goroutine, así que cuatro estudiantes pulsando "unirse" a la vez es una condición
// de carrera real sobre los mismos asientos.
//
// La prueba pasa tal cual con `go test ./web`, pero donde de verdad se luce es con el
// detector de carreras:
//
//	go test -race ./web
//
// Sin el mutex, esa variante reporta la carrera señalando las dos goroutines en conflicto.
// Ojo: -race necesita cgo y un compilador de C instalado (gcc/clang). En una máquina Windows
// sin toolchain de C falla con "cgo: C compiler gcc not found" -- no es un problema del test.
func TestSalaResisteJoinsSimultaneos(t *testing.T) {
	room := newTestRoom(t)

	const attempts = 8 // más que los 4 asientos: algunos deben ser rechazados
	var wg sync.WaitGroup
	results := make([]int, attempts)

	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			rec := httptest.NewRecorder()
			handleJoin(room)(rec, httptest.NewRequest(http.MethodPost, "/api/join",
				strings.NewReader(`{"poolIndex":`+strconv.Itoa(idx)+`,"playerName":"J"}`)))
			results[idx] = rec.Code
		}(i)
	}
	wg.Wait()

	accepted := 0
	for _, code := range results {
		if code == http.StatusOK {
			accepted++
		}
	}

	// La sala tiene exactamente MaxPartySize asientos: ni uno más, pase lo que pase.
	if accepted != models.MaxPartySize {
		t.Errorf("se aceptaron %d jugadores; la sala tiene exactamente %d asientos",
			accepted, models.MaxPartySize)
	}
}
