package game

import (
	"fmt"
	"rpg-project/models"
)

// OpenShop maneja la compra y venta de objetos
func OpenShop(player *models.Character) {
	catalog := models.GetShopCatalog()

	for {
		fmt.Println("\n=============================================")
		fmt.Println("🏪 TIENDA DE ARMAS, EQUIPO Y OBJETOS")
		fmt.Println("=============================================")
		fmt.Printf("💰 Tu Oro Disponible: %d Monedas de Oro\n", player.Gold())
		fmt.Println("---------------------------------------------")
		fmt.Println(" 1. Comprar Objetos")
		fmt.Println(" 2. Vender Objetos de tu Mochila")
		fmt.Println(" 0. Volver al menú principal")
		fmt.Println("---------------------------------------------")
		fmt.Print("Selecciona una opción: ")

		var option int
		_, err := fmt.Scan(&option)
		if err != nil || option == 0 {
			return
		}

		switch option {
		case 1:
			buyMenu(player, catalog)
		case 2:
			sellMenu(player)
		}
	}
}

func buyMenu(player *models.Character, catalog []models.Item) {
	fmt.Println("\n--- CATÁLOGO DE LA TIENDA ---")
	for idx, item := range catalog {
		fmt.Printf(" [%d] %s\n", idx+1, item.Description())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Println("---------------------------------------------")
	fmt.Print("¿Qué deseas comprar? ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(catalog) {
		return
	}

	selectedItem := catalog[choice-1]

	// Intento de compra con validación de oro (Manejo de Errores - Semana 5)
	err := player.SpendGold(selectedItem.Price())
	if err != nil {
		fmt.Printf("❌ Error al comprar: %s\n", err)
		return
	}

	// Agregar a la mochila
	player.AddToBag(selectedItem)
	fmt.Printf("🎉 ¡Felicidades! Compraste [%s] por %d de oro.\n", selectedItem.Name(), selectedItem.Price())
}

func sellMenu(player *models.Character) {
	bag := player.Bag()
	if len(bag) == 0 {
		fmt.Println("🚫 No tienes objetos en tu mochila para vender.")
		return
	}

	fmt.Println("\n--- TUS OBJETOS EN MOCHILA PARA VENTA ---")
	for idx, item := range bag {
		sellPrice := item.Price() / 2
		fmt.Printf(" [%d] %-20s | Precio de Venta: %d Oro\n", idx+1, item.Name(), sellPrice)
	}
	fmt.Println(" [0] Cancelar")
	fmt.Println("---------------------------------------------")
	fmt.Print("¿Qué deseas vender? ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(bag) {
		return
	}

	itemIdx := choice - 1
	itemToSell, err := player.RemoveFromBag(itemIdx)
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}

	sellPrice := itemToSell.Price() / 2
	player.AddGold(sellPrice)
	fmt.Printf("💰 Vendiste [%s] y recibiste %d monedas de oro.\n", itemToSell.Name(), sellPrice)
}
