// Package main es el servidor HTTP de la sala de combate multijugador (Bloque E, Semana 8).
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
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
// El pool de personajes viene de loadPool() (ver room.go): lee el saves/pool.json que
// escribió cmd/seed (Bloque G) y, si no lo encuentra, cae en defaultPool() para que el
// servidor siga arrancando en una máquina donde nadie corrió el seed todavía.
//
// defaultPort es el puerto cuando nadie fija PORT -- la variable de entorno que Render y
// Fly.io inyectan al desplegar el contenedor (Bloque H). Igual que saveDir en
// game/savefile.go, se resuelve una sola vez al arrancar.
const defaultPort = "8080"

const portEnv = "PORT"

func listenAddr() string {
	port := os.Getenv(portEnv)
	if port == "" {
		port = defaultPort
	}
	return ":" + port
}

func main() {
	addr := listenAddr()
	room := NewRoom(loadPool())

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
