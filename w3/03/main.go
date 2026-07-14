package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- MONSTER DATABASE (MAPS) ---")

	// Initializing a map using make() -> Key: Monster Name, Value: HP
	monsterBestiary := make(map[string]int)

	// Inserting key-value pairs
	monsterBestiary["Goblin"] = 30
	monsterBestiary["Orc"] = 80
	monsterBestiary["Dragon"] = 500

	// Checking if a monster exists in the database
	searchTarget := "Orc"
	hp, exists := monsterBestiary[searchTarget]

	if exists {
		fmt.Printf("Found! %s has %d HP base.\n", searchTarget, hp)
	} else {
		fmt.Printf("%s is unknown in this region.\n", searchTarget)
	}

	// Deleting a key from the map
	delete(monsterBestiary, "Goblin")
}

/*
Deben crear un mapa llamado itemShop donde la clave sea el nombre de un ítem (string)
y el valor sea su precio en oro (int). Añade 3 ítems a la tienda. Luego, usando un bucle for range,
recorre la tienda e imprime en la consola un catálogo con el formato:
"Artículo: [Nombre] - Precio: [Valor] monedas de oro".
*/
