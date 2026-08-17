package main

import (
	"fmt"
)

func main() {
	fmt.Println("--- BASE DE DATOS DE MONSTRUOS (MAPS) ---")

	// Inicializando un map con make() -> Clave: Nombre del Monstruo, Valor: Vida
	monsterBestiary := make(map[string]int)

	// Insertando pares clave-valor
	monsterBestiary["Goblin"] = 30
	monsterBestiary["Orc"] = 80
	monsterBestiary["Dragon"] = 500

	// Verificando si un monstruo existe en la base de datos
	searchTarget := "Orc"
	hp, exists := monsterBestiary[searchTarget]

	if exists {
		fmt.Printf("¡Encontrado! %s tiene %d de Vida base.\n", searchTarget, hp)
	} else {
		fmt.Printf("%s es desconocido en esta región.\n", searchTarget)
	}

	// Eliminando una clave del map
	delete(monsterBestiary, "Goblin")
}

/*
Deben crear un mapa llamado itemShop donde la clave sea el nombre de un ítem (string)
y el valor sea su precio en oro (int). Añade 3 ítems a la tienda. Luego, usando un bucle for range,
recorre la tienda e imprime en la consola un catálogo con el formato:
"Artículo: [Nombre] - Precio: [Valor] monedas de oro".
*/
