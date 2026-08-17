package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Cliente HTTP: consumir un servicio ajeno

// Hasta ahora escribimos servidores. Del otro lado del cable está el CLIENTE, que es lo que
// hace nuestro programa cuando consume una API externa (el clima, un mapa, un servicio de
// pagos... o nuestra propia API del demo 04).

// Monster tiene que coincidir con las etiquetas que usa el servidor. Es el contrato: si el
// servidor manda "name" y nosotros esperamos "nombre", el campo llega vacío sin error.
type Monster struct {
	Name    string `json:"name"`
	Element string `json:"element"`
	HP      int    `json:"hp"`
}

// startTestServer levanta un servidor de mentira en una goroutine (Semana 7) para que este
// demo sea autocontenido y no dependa de tener el demo 04 corriendo aparte.
func startTestServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /monsters/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Monster{Name: r.PathValue("name"), Element: "Fire", HP: 120})
	})
	// Ruta que tarda a propósito, para demostrar el tiempo de expiración
	mux.HandleFunc("GET /lento", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		fmt.Fprintln(w, "por fin")
	})

	go http.ListenAndServe(":8099", mux)
	time.Sleep(200 * time.Millisecond) // darle un instante para que arranque
}

func main() {
	startTestServer()
	fmt.Println("--- CLIENTE HTTP ---")

	// NUNCA usen http.Get o http.DefaultClient en código de verdad: no tienen tiempo de
	// expiración, así que una conexión colgada deja al programa esperando PARA SIEMPRE y
	// va agotando recursos. Un cliente propio con Timeout es la versión correcta.
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	// --- Petición que funciona ---
	// NewRequestWithContext es preferible a NewRequest: el contexto permite cancelar la
	// petición desde fuera (por ejemplo, si el usuario cierra la ventana). NewRequest sigue
	// existiendo y hace lo mismo sin esa posibilidad de cancelación.
	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet, "http://localhost:8099/monsters/Dragón", nil)
	if err != nil {
		fmt.Println("❌ No se pudo armar la petición:", err)
		return
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("❌ La petición falló:", err)
		return
	}
	// OBLIGATORIO: cerrar el cuerpo siempre, o la conexión queda abierta y se filtra.
	// El defer garantiza que ocurra aunque salgamos por un return de más abajo.
	defer resp.Body.Close()

	fmt.Println("Código de estado:", resp.StatusCode, http.StatusText(resp.StatusCode))

	// Revisar el código ANTES de intentar leer el cuerpo: un 404 también trae cuerpo, pero
	// no será el JSON que esperamos.
	if resp.StatusCode != http.StatusOK {
		fmt.Println("❌ El servidor respondió algo inesperado")
		return
	}

	var monster Monster
	if err := json.NewDecoder(resp.Body).Decode(&monster); err != nil {
		fmt.Println("❌ La respuesta no era el JSON esperado:", err)
		return
	}
	fmt.Printf("🐉 Recibido: %s (%s) con %d de vida\n", monster.Name, monster.Element, monster.HP)

	// --- Petición que expira ---
	fmt.Println("\n--- QUÉ PASA CUANDO EL SERVIDOR NO RESPONDE ---")
	fmt.Println("Pidiendo /lento, que tarda 3s, con un cliente que espera 2s...")

	slowReq, _ := http.NewRequestWithContext(
		context.Background(), http.MethodGet, "http://localhost:8099/lento", nil)

	if _, err := client.Do(slowReq); err != nil {
		fmt.Println("⏰ Como esperábamos, la petición se cortó sola:")
		fmt.Println("  ", err)
		fmt.Println("👉 Sin Timeout, este programa se habría quedado esperando indefinidamente.")
	}
}

/*
El Reto del Explorador de Mazmorras:
Escriban una función fetchMonster(client *http.Client, name string) (Monster, error) que
encapsule todo el flujo: armar la petición, ejecutarla, cerrar el cuerpo con defer,
comprobar que el código sea 200 (y devolver un error con fmt.Errorf si no lo es) y
deserializar la respuesta. Después llámenla en un bucle para tres monstruos distintos,
manejando el error de cada llamada por separado.
Reto extra: lancen las tres peticiones en goroutines con un sync.WaitGroup (Semana 7)
para que ocurran en paralelo en vez de una tras otra.
*/
