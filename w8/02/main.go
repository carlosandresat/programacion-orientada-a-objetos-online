package main

import (
	"fmt"
	"net/http"
)

// La interfaz http.Handler y el enrutador

// Aquí se cierra el círculo con la Semana 6: http.Handler NO es magia del servidor, es una
// INTERFAZ normal de la biblioteca estándar, con un único método:
//
//	type Handler interface {
//		ServeHTTP(w http.ResponseWriter, r *http.Request)
//	}
//
// Cualquier tipo nuestro que implemente ese método ES un http.Handler, sin declararlo en
// ninguna parte: la satisfacción de interfaces en Go es implícita.

// TavernHandler es un handler CON ESTADO PROPIO. Una función suelta no puede recordar nada
// entre peticiones; un struct sí. Ese es el motivo real para preferir un tipo sobre una
// función cuando el handler necesita datos (una conexión a base de datos, un contador,
// un catálogo...).
type TavernHandler struct {
	TavernName string
	visits     int // encapsulado (Semana 5): nadie de fuera lo toca directamente
}

// ServeHTTP es lo único que hace falta para que *TavernHandler sea un http.Handler.
func (t *TavernHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t.visits++
	fmt.Fprintf(w, "🍺 %s — visita número %d\n", t.TavernName, t.visits)
}

// Comprobación en tiempo de compilación de que cumplimos la interfaz (mismo truco que usa
// models/interfaces.go en el proyecto RPG). Si algún día borramos ServeHTTP, esta línea
// rompe la compilación en vez de fallar en tiempo de ejecución.
var _ http.Handler = (*TavernHandler)(nil)

// heroes es nuestro "almacén" en memoria: el recurso que expone esta API.
var heroes = map[string]int{
	"Arthur":  12,
	"Ginebra": 8,
}

// --- Handlers por verbo HTTP ---
// Una API REST modela RECURSOS con URLs unívocas, y usa los verbos estándar para decir qué
// se hace con ellos: GET lee, POST crea, PUT reemplaza, DELETE elimina. La URL dice QUÉ,
// el verbo dice QUÉ SE LE HACE.

func handleGetHero(w http.ResponseWriter, r *http.Request) {
	// PathValue extrae el comodín {name} declarado en el patrón de la ruta
	name := r.PathValue("name")

	level, found := heroes[name]
	if !found {
		// 404: la petición es válida, pero el recurso no existe
		http.Error(w, "No existe ningún héroe llamado "+name, http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "🛡️ %s es de nivel %d\n", name, level)
}

func handleCreateHero(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		// 400: el cliente se equivocó al armar la petición
		http.Error(w, "Falta el parámetro name", http.StatusBadRequest)
		return
	}

	heroes[name] = 1
	// 201 Created es más preciso que un 200 genérico cuando se crea un recurso nuevo
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "✨ Héroe %s reclutado en el nivel 1\n", name)
}

func handleDeleteHero(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	if _, found := heroes[name]; !found {
		http.Error(w, "No existe ningún héroe llamado "+name, http.StatusNotFound)
		return
	}

	delete(heroes, name)
	fmt.Fprintf(w, "💀 %s se retiró de la aventura\n", name)
}

func main() {
	// Un multiplexor propio en vez del global por defecto del demo 01: así el enrutamiento
	// es explícito, no depende de una variable global, y se puede pasar a los tests
	// (demo 07) o tener dos servidores distintos en el mismo programa.
	mux := http.NewServeMux()

	// Handle recibe un http.Handler (nuestro struct); HandleFunc recibe una función.
	// Las dos formas conviven porque, por dentro, HandleFunc envuelve la función en un
	// http.HandlerFunc, que es un tipo función que TAMBIÉN implementa ServeHTTP.
	tavern := &TavernHandler{TavernName: "La Taberna del Dragón"}
	mux.Handle("/tavern", tavern)

	// Desde Go 1.22 el patrón puede incluir el VERBO y COMODINES ({name}). Antes había que
	// registrar una sola ruta y hacer dentro un switch r.Method { ... } para separar GET de
	// POST, y partir la URL a mano con strings.Split para sacar el ID. Esto hace exactamente
	// lo mismo, pero declarado en un solo lugar y sin código repetido.
	mux.HandleFunc("GET /heroes/{name}", handleGetHero)
	mux.HandleFunc("POST /heroes", handleCreateHero)
	mux.HandleFunc("DELETE /heroes/{name}", handleDeleteHero)

	fmt.Println("🌐 Servidor escuchando en http://localhost:8080")
	fmt.Println("   Pruébalo desde otra terminal:")
	fmt.Println("     curl http://localhost:8080/tavern")
	fmt.Println("     curl http://localhost:8080/heroes/Arthur")
	fmt.Println("     curl -X POST \"http://localhost:8080/heroes?name=Lancelot\"")
	fmt.Println("     curl -X DELETE http://localhost:8080/heroes/Arthur")
	fmt.Println("     curl -i http://localhost:8080/heroes/Merlin   (404: no existe)")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("❌ El servidor se detuvo:", err)
	}
}

/*
El Reto del Ascenso de Nivel:
Agreguen la ruta "PUT /heroes/{name}" con un handler llamado handleUpdateHero que
reemplace el nivel de un héroe existente. Debe leer el nuevo nivel del parámetro de
consulta ?level= (conviértanlo con strconv.Atoi), responder 404 si el héroe no existe,
y 400 si el nivel enviado no es un número válido.
Pregunta para discutir en grupo: ¿por qué PUT y no POST? Pista: PUT reemplaza un recurso
que ya existe en una URL conocida; POST crea uno nuevo cuya URL todavía no sabemos.
*/
