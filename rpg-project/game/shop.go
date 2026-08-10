package game

import (
	"fmt"
	"rpg-project/models"
)

// OpenShop maneja la compra y venta de objetos contra el fondo común y la mochila
// compartida del party (Bloque 3).
func OpenShop(party *models.Party) {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return
	}

	catalog := models.GetShopCatalog()
	tomes := models.GetTomeCatalog()

	for {
		fmt.Println("\n=============================================")
		fmt.Println("🏪 TIENDA DE ARMAS, EQUIPO Y OBJETOS")
		fmt.Println("=============================================")
		fmt.Printf("💰 Oro Disponible del Party: %d Monedas de Oro\n", party.Gold())
		fmt.Println("---------------------------------------------")
		fmt.Println(" 1. Comprar Objetos")
		fmt.Println(" 2. Vender Objetos de la Mochila del Party")
		fmt.Println(" 3. Grimorios (Aprender Hechizos)")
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
			buyMenu(party, catalog)
		case 2:
			sellMenu(party)
		case 3:
			tomeMenu(party, tomes)
		}
	}
}

// tomeMenu vende Grimorios: comprarlos solo los pone en la mochila del party, hay que
// usarlos desde el inventario sobre un personaje de la clase correcta para aprender el
// hechizo (Bloque 4).
func tomeMenu(party *models.Party, tomes []models.Item) {
	fmt.Println("\n--- GRIMORIOS DISPONIBLES ---")
	for idx, tome := range tomes {
		fmt.Printf(" [%d] %s\n", idx+1, tome.Description())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Println("---------------------------------------------")
	fmt.Print("¿Qué grimorio desea comprar el party? ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(tomes) {
		return
	}

	selectedTome := tomes[choice-1]

	err := party.SpendGold(selectedTome.Price())
	if err != nil {
		fmt.Printf("❌ Error al comprar: %s\n", err)
		return
	}

	party.AddToBag(selectedTome)
	fmt.Printf("📖 ¡El party compró [%s] por %d de oro! Úsalo desde el inventario para aprenderlo.\n", selectedTome.Name(), selectedTome.Price())
	grantGoodOmen(party)
}

// grantGoodOmen encola el bono persistente "Buen Presagio" (Bloque 11): comprar en la
// tienda o al mercader ambulante (que reutiliza buyMenu, ver game/exploration.go) regenera
// Maná al party durante los primeros 3 turnos de su próximo combate.
func grantGoodOmen(party *models.Party) {
	party.AddPendingBuff(models.NewStatusEffect("Buen Presagio", models.StatusManaRegen, models.ElementNone, 8, 3))
	fmt.Println("🔮 ¡Buen Presagio! El party sentirá su maná fluir con más fuerza en su próximo combate.")
}

func buyMenu(party *models.Party, catalog []models.Item) {
	fmt.Println("\n--- CATÁLOGO DE LA TIENDA ---")
	for idx, item := range catalog {
		fmt.Printf(" [%d] %s\n", idx+1, item.Description())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Println("---------------------------------------------")
	fmt.Print("¿Qué desea comprar el party? ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(catalog) {
		return
	}

	selectedItem := catalog[choice-1]

	// Intento de compra con validación de oro (Manejo de Errores - Semana 5)
	err := party.SpendGold(selectedItem.Price())
	if err != nil {
		fmt.Printf("❌ Error al comprar: %s\n", err)
		return
	}

	// Agregar a la mochila compartida
	party.AddToBag(selectedItem)
	fmt.Printf("🎉 ¡El party compró [%s] por %d de oro!\n", selectedItem.Name(), selectedItem.Price())
	grantGoodOmen(party)
}

func sellMenu(party *models.Party) {
	bag := party.Bag()
	if len(bag) == 0 {
		fmt.Println("🚫 No hay objetos en la mochila del party para vender.")
		return
	}

	fmt.Println("\n--- OBJETOS EN LA MOCHILA DEL PARTY PARA VENTA ---")
	for idx, item := range bag {
		sellPrice := item.Price() / 2
		fmt.Printf(" [%d] %-20s | Precio de Venta: %d Oro\n", idx+1, item.Name(), sellPrice)
	}
	fmt.Println(" [0] Cancelar")
	fmt.Println("---------------------------------------------")
	fmt.Print("¿Qué desea vender el party? ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(bag) {
		return
	}

	itemIdx := choice - 1
	itemToSell, err := party.RemoveFromBag(itemIdx)
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}

	sellPrice := itemToSell.Price() / 2
	party.AddGold(sellPrice)
	fmt.Printf("💰 El party vendió [%s] y recibió %d monedas de oro.\n", itemToSell.Name(), sellPrice)
}
