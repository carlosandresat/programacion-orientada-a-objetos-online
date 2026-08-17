package main

import (
	"fmt"
	"net/http"
)

// Servidor HTTP mínimo

// HTTP funciona con un modelo de solicitud-respuesta SIN ESTADO (stateless): el servidor no
// recuerda nada entre una petición y la siguiente. Cada llamada a esta función empieza de
// cero, sin saber quién preguntó antes ni qué le respondimos.
//
// Un handler recibe siempre los mismos dos argumentos:
//   - w: la respuesta que vamos a CONSTRUIR (dónde escribimos)
//   - r: la petición que YA LLEGÓ (de dónde leemos)
func handleStatus(w http.ResponseWriter, r *http.Request) {
	// 1. Cabeceras: le avisamos al cliente qué tipo de contenido le mandamos
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// 2. Código de estado. OJO: debe ir ANTES de escribir el cuerpo. Si escribes primero,
	//    Go manda un 200 automáticamente y tu WriteHeader posterior ya no tiene efecto.
	w.WriteHeader(http.StatusOK)

	// 3. Cuerpo de la respuesta. w implementa io.Writer, así que Fprintln escribe en él
	//    igual que escribiría en un archivo o en la consola.
	fmt.Fprintln(w, "⚔️ La Taberna del Dragón está abierta")
}

// handleHero lee datos de la petición: el método usado y un parámetro de consulta
// (la parte de la URL después del "?", como en /hero?name=Arthur).
func handleHero(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Aventurero anónimo"
	}

	fmt.Fprintf(w, "🛡️ Bienvenido a la taberna, %s\n", name)
	fmt.Fprintf(w, "   Método HTTP usado: %s\n", r.Method)
	fmt.Fprintf(w, "   Ruta solicitada:   %s\n", r.URL.Path)
}

func main() {
	// HandleFunc asocia una ruta con la función que la atiende
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/hero", handleHero)

	fmt.Println("🌐 Servidor escuchando en http://localhost:8080")
	fmt.Println("   Pruébalo desde otra terminal:")
	fmt.Println("     curl http://localhost:8080/status")
	fmt.Println("     curl \"http://localhost:8080/hero?name=Arthur\"")
	fmt.Println("   Detenlo con Ctrl+C")

	// ListenAndServe bloquea para siempre atendiendo peticiones. El segundo argumento en
	// nil significa "usa el enrutador global por defecto", que es el que rellenó HandleFunc.
	// En el demo 02 creamos el nuestro propio y vemos por qué eso es mejor idea.
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("❌ El servidor se detuvo:", err)
	}
}

/*
El Reto de la Bolsa del Aventurero:
Agreguen un tercer handler llamado handleGold para la ruta /gold que responda con la
cantidad de oro de un héroe. Debe leer el parámetro de consulta ?hero= y responder
"El aventurero X tiene 250 monedas de oro". Si no se envía el parámetro, respondan con
el código de estado http.StatusBadRequest (400) y el mensaje "Falta el parámetro hero".
Pruébenlo con: curl -i "http://localhost:8080/gold?hero=Arthur"
(la opción -i de curl muestra también las cabeceras y el código de estado)
*/
