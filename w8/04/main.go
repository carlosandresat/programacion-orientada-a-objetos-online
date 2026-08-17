package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// API REST que habla JSON

// Este demo junta los tres anteriores: rutas REST por verbo (demo 02) que leen y escriben
// JSON (demo 03). Es, en miniatura, exactamente lo que hace el servidor del proyecto RPG.

// Monster es el recurso que expone la API. Las etiquetas definen el contrato con el
// cliente: estos nombres son los que verá quien consuma el servicio.
type Monster struct {
	Name     string `json:"name"`
	Element  string `json:"element"`
	HP       int    `json:"hp"`
	Defeated bool   `json:"defeated,omitempty"`
}

// bestiary es el almacén en memoria. El mutex lo protege porque net/http atiende cada
// petición en su propia goroutine (Semana 7): dos clientes escribiendo a la vez sobre el
// mismo mapa es una condición de carrera real, no una hipótesis.
var (
	mu       sync.RWMutex
	bestiary = map[string]Monster{
		"Goblin": {Name: "Goblin", Element: "Earth", HP: 40},
		"Dragón": {Name: "Dragón", Element: "Fire", HP: 500},
	}
)

// writeJSON centraliza las tres cosas que toda respuesta JSON necesita: la cabecera, el
// código de estado y el cuerpo. Tenerlo en un solo lugar evita olvidar el Content-Type.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Encoder escribe DIRECTAMENTE en w, sin construir antes un []byte intermedio en
	// memoria. Con un solo monstruo da igual, pero con una respuesta grande esta diferencia
	// importa: es la ventaja de trabajar por flujos (streams).
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// GET /monsters → la lista completa
func handleListMonsters(w http.ResponseWriter, r *http.Request) {
	mu.RLock() // RLock: varios lectores a la vez sí pueden convivir
	defer mu.RUnlock()

	list := make([]Monster, 0, len(bestiary))
	for _, m := range bestiary {
		list = append(list, m)
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /monsters/{name} → uno solo
func handleGetMonster(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	mu.RLock()
	monster, found := bestiary[name]
	mu.RUnlock()

	if !found {
		writeError(w, http.StatusNotFound, "no hay ningún monstruo llamado "+name)
		return
	}
	writeJSON(w, http.StatusOK, monster)
}

// POST /monsters → crear uno nuevo a partir del JSON del cuerpo de la petición
func handleCreateMonster(w http.ResponseWriter, r *http.Request) {
	var monster Monster

	// Decoder lee directamente del flujo del cuerpo (r.Body), sin cargarlo entero antes.
	// Igual que Unmarshal, necesita un puntero (&monster) para poder rellenar los campos.
	if err := json.NewDecoder(r.Body).Decode(&monster); err != nil {
		writeError(w, http.StatusBadRequest, "el cuerpo no es JSON válido: "+err.Error())
		return
	}

	// Validar SIEMPRE lo que llega de fuera: el cliente puede mandar cualquier cosa.
	if monster.Name == "" {
		writeError(w, http.StatusBadRequest, "el campo name es obligatorio")
		return
	}

	mu.Lock() // Lock completo: vamos a escribir
	bestiary[monster.Name] = monster
	mu.Unlock()

	writeJSON(w, http.StatusCreated, monster)
}

// DELETE /monsters/{name}
func handleDeleteMonster(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	mu.Lock()
	_, found := bestiary[name]
	delete(bestiary, name)
	mu.Unlock()

	if !found {
		writeError(w, http.StatusNotFound, "no hay ningún monstruo llamado "+name)
		return
	}
	// 204 No Content: se hizo lo pedido y no hay nada que devolver
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /monsters", handleListMonsters)
	mux.HandleFunc("GET /monsters/{name}", handleGetMonster)
	mux.HandleFunc("POST /monsters", handleCreateMonster)
	mux.HandleFunc("DELETE /monsters/{name}", handleDeleteMonster)

	fmt.Println("🌐 API del Bestiario escuchando en http://localhost:8080")
	fmt.Println("   Pruébalo desde otra terminal:")
	fmt.Println("     curl http://localhost:8080/monsters")
	fmt.Println("     curl http://localhost:8080/monsters/Goblin")
	fmt.Println("     curl -X POST http://localhost:8080/monsters \\")
	fmt.Println("          -d '{\"name\":\"Esqueleto\",\"element\":\"Dark\",\"hp\":60}'")
	fmt.Println("     curl -i -X DELETE http://localhost:8080/monsters/Goblin")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("❌ El servidor se detuvo:", err)
	}
}

/*
El Reto del Monstruo Derrotado:
Agreguen la ruta "PUT /monsters/{name}/defeat" que marque un monstruo como derrotado
(poniendo su campo Defeated en true) y devuelva el monstruo actualizado en JSON.
Debe responder 404 si el monstruo no existe, y acordarse de tomar el mutex con Lock()
porque está escribiendo.
Reto extra: ¿qué pasa si dos clientes mandan un POST con el mismo "name" al mismo tiempo?
Prueben a quitar el mutex y ejecutar `go run -race ./04` para verlo. (El detector de
carreras necesita cgo y un compilador de C instalado; si no lo tienen, el programa sigue
funcionando pero no podrán ver el aviso.)
*/
