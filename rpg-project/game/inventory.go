package game

import (
	"fmt"
	"rpg-project/models"
)

// OpenInventory muestra la interfaz interactiva para manipular la mochila del héroe
func OpenInventory(player *models.Character) {
	for {
		bag := player.Bag()

		fmt.Println("\n=============================================")
		fmt.Printf("🎒 INVENTARIO Y EQUIPAMIENTO DE %s\n", player.Name())
		fmt.Println("=============================================")
		fmt.Printf("🗡️  Arma Equipada:     %s\n", getEquipmentName(player.Weapon()))
		fmt.Printf("🛡️  Armadura Equipada: %s\n", getEquipmentName(player.Armor()))
		fmt.Println("---------------------------------------------")

		if len(bag) == 0 {
			fmt.Println("🚫 Tu mochila está completamente vacía.")
			fmt.Println("=============================================")
			fmt.Println(" Presiona Enter para regresar...")
			var dummy string
			fmt.Scanln(&dummy)
			return
		}

		// Recorrido con range de la lista/slice de ítems (Semana 3)
		for idx, item := range bag {
			fmt.Printf(" [%d] %s\n", idx+1, item.Description())
		}
		fmt.Println(" [0] Volver al menú principal")
		fmt.Println("---------------------------------------------")
		fmt.Print("Selecciona el número de objeto para interactuar (0 para salir): ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil || choice == 0 {
			return
		}

		if choice < 1 || choice > len(bag) {
			fmt.Println("❌ Opción inválida. Intenta nuevamente.")
			continue
		}

		itemIdx := choice - 1
		selectedItem := bag[itemIdx]

		// Sub-menú de acción para el ítem seleccionado
		fmt.Printf("\n--- ¿Qué deseas hacer con [%s]? ---\n", selectedItem.Name())
		if selectedItem.IsConsumable() {
			fmt.Println(" 1. Usar consumible")
		} else {
			fmt.Println(" 1. Equipar objeto")
		}
		fmt.Println(" 2. Descartar de la mochila")
		fmt.Println(" 0. Cancelar")
		fmt.Print("Elige una opción: ")

		var subChoice int
		fmt.Scan(&subChoice)

		switch subChoice {
		case 1:
			if selectedItem.IsConsumable() {
				// Usar consumible
				item, err := player.RemoveFromBag(itemIdx)
				if err == nil {
					// Aplicar restauración según el tipo de valor
					player.Heal(item.ValueInt())
					player.RestoreMP(item.ValueInt() / 2)
					fmt.Printf("✨ ¡Has consumido %s! Restauraste salud y maná.\n", item.Name())
				}
			} else if selectedItem.IsWeapon() {
				// Equipar Arma
				item, err := player.RemoveFromBag(itemIdx)
				if err == nil {
					errEquip := player.EquipWeapon(&item)
					if errEquip != nil {
						fmt.Println("❌ Error:", errEquip)
						player.AddToBag(item) // Devolver a la mochila en caso de falla
					} else {
						fmt.Printf("⚔️ ¡Has equipado %s como tu nueva arma!\n", item.Name())
					}
				}
			} else if selectedItem.IsArmor() {
				// Equipar Armadura
				item, err := player.RemoveFromBag(itemIdx)
				if err == nil {
					errEquip := player.EquipArmor(&item)
					if errEquip != nil {
						fmt.Println("❌ Error:", errEquip)
						player.AddToBag(item)
					} else {
						fmt.Printf("🛡️ ¡Has equipado %s como tu nueva armadura!\n", item.Name())
					}
				}
			}

		case 2:
			// Descartar
			removed, err := player.RemoveFromBag(itemIdx)
			if err == nil {
				fmt.Printf("🗑️ Has descartado [%s] de tu mochila.\n", removed.Name())
			}
		}
	}
}

func getEquipmentName(item *models.Item) string {
	if item == nil {
		return "(Ninguno)"
	}
	return item.Name()
}
