package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Probar servicios HTTP con net/http/httptest

// Probar un servidor tiene un problema evidente: levantar uno de verdad es lento, ocupa un
// puerto que puede estar en uso, y obliga a acordarse de apagarlo. httptest resuelve las
// dos formas de evitarlo.

// ─────────────────────────────────────────────────────────────────────────────
// FORMA 1: httptest.NewRecorder — sin red de por medio
// ─────────────────────────────────────────────────────────────────────────────
// NewRecorder es un http.ResponseWriter falso que, en vez de mandar bytes por un socket,
// se los guarda en memoria para que la prueba los revise. Llamamos al handler como a
// cualquier función. No hay puertos, no hay sockets, es instantáneo.

func TestGetPotionEncontrada(t *testing.T) {
	// NewRequest arma una petición de mentira. El último argumento es el cuerpo: nil
	// porque un GET no lleva.
	req := httptest.NewRequest(http.MethodGet, "/potions/pocion", nil)
	rec := httptest.NewRecorder()

	// Le pasamos la petición al enrutador REAL del programa (main.go), no a una copia
	NewRouter().ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("código = %d; se esperaba %d", res.StatusCode, http.StatusOK)
	}

	if contentType := res.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q; se esperaba \"application/json\"", contentType)
	}

	var potion Potion
	if err := json.NewDecoder(res.Body).Decode(&potion); err != nil {
		t.Fatalf("la respuesta no era JSON válido: %v", err)
	}

	if potion.Name != "Poción de Vida" {
		t.Errorf("nombre = %q; se esperaba \"Poción de Vida\"", potion.Name)
	}
	if potion.Heals != 30 {
		t.Errorf("curación = %d; se esperaba 30", potion.Heals)
	}
}

// Probar el caso de error importa tanto como el caso feliz: un handler que devuelve 200
// cuando algo no existe es un error que nadie nota hasta que rompe al cliente.
func TestGetPotionNoEncontrada(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/potions/veneno", nil)
	rec := httptest.NewRecorder()

	NewRouter().ServeHTTP(rec, req)

	// rec.Code es un atajo directo al código de estado, sin pasar por Result()
	if rec.Code != http.StatusNotFound {
		t.Errorf("código = %d; se esperaba %d", rec.Code, http.StatusNotFound)
	}
}

// Los métodos que no registramos los rechaza el propio ServeMux, sin que escribamos nada.
func TestMetodoNoPermitido(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/potions/pocion", nil)
	rec := httptest.NewRecorder()

	NewRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("código = %d; se esperaba %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// FORMA 2: httptest.NewServer — con red de verdad
// ─────────────────────────────────────────────────────────────────────────────
// NewServer levanta un servidor real en un puerto libre elegido al azar. Es más lento que
// NewRecorder, pero prueba el camino completo de extremo a extremo: cliente, red, servidor.
//
// Cuándo usar cada uno:
//   - NewRecorder → probar UN handler. Es lo que se usa el 90% de las veces.
//   - NewServer   → probar un CLIENTE, o el sistema completo funcionando junto.

func TestTiendaDeExtremoAExtremo(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	// Cerrar el servidor al terminar. Con defer no se olvida aunque la prueba falle antes.
	defer server.Close()

	// server.URL trae la dirección real que le tocó, del estilo http://127.0.0.1:54321
	client := &http.Client{Timeout: 2 * time.Second}

	resp, err := client.Get(server.URL + "/potions/elixir")
	if err != nil {
		t.Fatalf("la petición falló: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("código = %d; se esperaba %d", resp.StatusCode, http.StatusOK)
	}

	var potion Potion
	if err := json.NewDecoder(resp.Body).Decode(&potion); err != nil {
		t.Fatalf("la respuesta no era JSON válido: %v", err)
	}

	if potion.Price != 80 {
		t.Errorf("precio = %d; se esperaba 80", potion.Price)
	}
}
