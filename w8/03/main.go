package main

import (
	"encoding/json"
	"fmt"
)

// Serialización y deserialización con JSON

// Serializar es convertir una estructura que vive en la memoria del programa en una
// secuencia de bytes ([]byte) que se puede mandar por la red o guardar en un archivo.
// Deserializar es el camino de vuelta. JSON es solo UNO de los formatos posibles:
//   - JSON  → estándar de la web, legible por humanos (el que usamos aquí)
//   - XML   → integración empresarial, más verboso
//   - YAML  → archivos de configuración
//   - Protocol Buffers → binario, mucho más rápido y compacto, pero ilegible a ojo

// Hero muestra las cuatro situaciones que hay que conocer de las etiquetas de estructura.
type Hero struct {
	// Etiqueta simple: en Go el campo se llama Name (exportado, PascalCase), pero en el
	// JSON viaja como "name". Sin la etiqueta viajaría como "Name".
	Name  string `json:"name"`
	Level int    `json:"level"`

	// omitempty: si el campo tiene su valor cero (0, "", nil, slice vacío) desaparece del
	// JSON en vez de aparecer como "gold":0. Útil para no mandar ruido.
	Gold   int      `json:"gold,omitempty"`
	Spells []string `json:"spells,omitempty"`

	// json:"-" excluye el campo por completo de la serialización. Es como se evita filtrar
	// datos sensibles que sí necesitamos en memoria.
	SessionToken string `json:"-"`

	// Campo NO exportado (minúscula). encoding/json solo ve campos exportados, así que este
	// es invisible para la serialización aunque no tenga ninguna etiqueta. Este detalle es
	// el que obliga al patrón DTO del proyecto RPG (ver models/savegame.go).
	internalNotes string
}

func main() {
	fmt.Println("--- SERIALIZACIÓN: DE GO A JSON ---")

	hero := Hero{
		Name:          "Arthur",
		Level:         12,
		Gold:          0, // valor cero + omitempty = no aparecerá en el JSON
		Spells:        []string{"Golpe Sagrado", "Escudo de Luz"},
		SessionToken:  "abc123-secreto",
		internalNotes: "esto jamás sale del programa",
	}

	// Marshal devuelve los bytes en una sola línea: es lo que se manda por la red.
	compact, err := json.Marshal(hero)
	if err != nil {
		fmt.Println("❌ Error al serializar:", err)
		return
	}
	fmt.Println("Compacto:", string(compact))

	// MarshalIndent los devuelve con sangría: es lo que se guarda en un archivo que alguien
	// va a abrir y leer. Misma información, distinta presentación.
	pretty, _ := json.MarshalIndent(hero, "", "  ")
	fmt.Println("Con sangría:")
	fmt.Println(string(pretty))
	fmt.Println("👉 Fíjense: no aparecen 'gold' (omitempty), ni 'SessionToken' (json:\"-\"),")
	fmt.Println("   ni 'internalNotes' (no exportado).")

	fmt.Println("\n--- DESERIALIZACIÓN: DE JSON A GO ---")

	// Esto es lo que llegaría desde la red o desde un archivo guardado
	incoming := []byte(`{"name":"Ginebra","level":8,"gold":340,"spells":["Curación"]}`)

	var loaded Hero
	// Unmarshal necesita la DIRECCIÓN de la variable (&loaded), no una copia: solo con el
	// puntero puede modificar los campos del struct que le pasamos.
	if err := json.Unmarshal(incoming, &loaded); err != nil {
		fmt.Println("❌ Error al deserializar:", err)
		return
	}

	fmt.Printf("Héroe reconstruido: %s, nivel %d, %d de oro, hechizos: %v\n",
		loaded.Name, loaded.Level, loaded.Gold, loaded.Spells)

	fmt.Println("\n--- CUANDO LOS CAMPOS SON PRIVADOS ---")

	// El problema que resuelve el patrón DTO: un struct con todos sus campos privados se
	// serializa como un objeto vacío, porque encoding/json no puede verlos.
	type privateHero struct {
		name  string
		level int
	}
	empty, _ := json.Marshal(privateHero{name: "Fantasma", level: 99})
	fmt.Println("Struct con campos privados:", string(empty), "← ¡se perdió todo!")
}

/*
El Reto del Cofre del Tesoro:
Creen un struct llamado Treasure con los campos ItemName (string), Rarity (string),
Value (int) y una marca temporal FoundAt (time.Time). Usen etiquetas para que viajen
como "item", "rarity", "value" y "foundAt", y hagan que Value desaparezca del JSON
cuando sea 0. Serialicen un cofre con MarshalIndent, impriman el resultado, y luego
deserialícenlo de vuelta en un struct nuevo para comprobar que sobrevivió el viaje
completo de ida y vuelta.
*/
