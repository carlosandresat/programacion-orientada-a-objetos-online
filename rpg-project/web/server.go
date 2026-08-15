// Package main es el servidor HTTP de la sala de combate multijugador (Bloque E, Semana 8).
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

// staticFiles embebe el frontend del Bloque F (web/static/*) directamente en el binario del
// servidor: go:embed es la razón por la que "Stack web" cierra con un único ejecutable sin
// dependencias, tal como fijan las "Decisiones ya cerradas" de ROADMAP-SEMANA8.md.
//
//go:embed static
var staticFiles embed.FS

// ==================================================
// SERVIDOR HTTP DE LA SALA DE COMBATE (Bloque E, Semana 8)
// ==================================================
// Expone por HTTP el motor de combate sin consola del Bloque D: una única sala de jefe para
// hasta 4 estudiantes, sincronizada por polling (GET /api/state cada ~1s, ver las
// "Decisiones ya cerradas" de ROADMAP-SEMANA8.md). El frontend del Bloque F es el primer
// cliente real de esta API; hasta entonces se puede probar con curl.
//
// El pool de personajes es, por ahora, uno de cada clase generado en defaultPool() (ver
// room.go): el generador real de partidas pre-hechas (Bloque G) reemplazará esa función por
// personajes cargados de un pool.json sin que el resto de este paquete necesite cambiar.
//
// El puerto queda fijo a propósito -- hacerlo configurable por variable de entorno es un
// ajuste de despliegue que le toca al Bloque H, junto con volver configurable saveDir.
const addr = ":8080"

func main() {
	room := NewRoom(defaultPool())

	staticRoot, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(staticRoot)))
	mux.HandleFunc("/api/pool", handlePool(room))
	mux.HandleFunc("/api/join", handleJoin(room))
	mux.HandleFunc("/api/start", handleStart(room))
	mux.HandleFunc("/api/state", handleState(room))
	mux.HandleFunc("/api/action", handleAction(room))

	fmt.Printf("🌐 Servidor de GoQuest escuchando en http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
