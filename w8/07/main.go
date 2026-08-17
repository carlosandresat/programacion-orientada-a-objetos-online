package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Una API pequeña, escrita para poder probarla (el test vive en main_test.go)

type Potion struct {
	Name  string `json:"name"`
	Heals int    `json:"heals"`
	Price int    `json:"price"`
}

var shop = map[string]Potion{
	"pocion": {Name: "Poción de Vida", Heals: 30, Price: 50},
	"elixir": {Name: "Elixir de Maná", Heals: 0, Price: 80},
}

func handleGetPotion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	potion, found := shop[id]
	if !found {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "no existe la poción " + id})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(potion)
}

// NewRouter devuelve el enrutador ya armado, en vez de registrarlo dentro de main.
//
// Este pequeño cambio es lo que hace testeable al servidor: el test puede pedir el mismo
// enrutador que usa el programa de verdad, sin copiar rutas ni levantar main(). Si las
// rutas se registraran dentro de main, la prueba tendría que reconstruirlas a mano y ya no
// estaría probando lo mismo que corre en producción.
func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /potions/{id}", handleGetPotion)
	return mux
}

func main() {
	fmt.Println("🌐 Tienda escuchando en http://localhost:8080")
	fmt.Println("     curl http://localhost:8080/potions/pocion")
	fmt.Println("     curl -i http://localhost:8080/potions/veneno   (404)")
	fmt.Println("\n👉 Ejecuten los tests con:  go test -v ./07")

	if err := http.ListenAndServe(":8080", NewRouter()); err != nil {
		fmt.Println("❌ El servidor se detuvo:", err)
	}
}

/*
El Reto de la Tienda Completa:
Agreguen la ruta "GET /potions" que devuelva la lista completa de pociones en JSON, y
escriban en main_test.go la prueba correspondiente con httptest.NewRecorder: debe
verificar que el código sea 200, que la cabecera Content-Type sea "application/json",
y que la lista deserializada tenga exactamente 2 elementos.
Reto extra: agreguen "POST /potions" y prueben que enviar un cuerpo JSON inválido
(por ejemplo la cadena "esto no es json") responda 400 y no 500.
*/
