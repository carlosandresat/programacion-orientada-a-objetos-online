package game

import (
	"fmt"
	"rpg-project/models"
)

// OpenInventory muestra la interfaz interactiva para manipular la mochila compartida del
// party y el equipo individual de cada uno de sus miembros (Bloque 3): el oro y los
// objetos son de todo el party, pero equipar un arma o armadura sigue siendo una decisión
// sobre un personaje concreto.
func OpenInventory(party *models.Party) {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return
	}

	for {
		bag := party.Bag()

		fmt.Println("\n=============================================")
		fmt.Println("🎒 INVENTARIO Y EQUIPAMIENTO DEL PARTY")
		fmt.Println("=============================================")
		fmt.Printf("💰 Oro del party: %d\n", party.Gold())
		fmt.Println("---------------------------------------------")
		for _, m := range party.Members() {
			fmt.Printf(" %-12s (Nivel %2d) | 🗡️ %s | 🛡️ %s | 🧿 %s\n",
				m.Name(), m.Level(), getEquipmentName(m.Weapon()), getEquipmentName(m.Armor()), getEquipmentName(m.Accessory()))
		}
		fmt.Println("---------------------------------------------")

		if len(bag) == 0 {
			fmt.Println("🚫 La mochila del party está completamente vacía.")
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
		fmt.Printf("\n--- ¿Qué desean hacer con [%s]? ---\n", selectedItem.Name())
		if selectedItem.IsConsumable() {
			fmt.Println(" 1. Usar consumible sobre un miembro del party")
		} else if selectedItem.IsTome() {
			fmt.Println(" 1. Estudiar el grimorio con un miembro del party")
		} else {
			fmt.Println(" 1. Equipar en un miembro del party")
		}
		fmt.Println(" 2. Descartar de la mochila")
		fmt.Println(" 0. Cancelar")
		fmt.Print("Elige una opción: ")

		var subChoice int
		fmt.Scan(&subChoice)

		switch subChoice {
		case 1:
			member := selectPartyMember(party.Members(), "--- ¿SOBRE QUIÉN? ---")
			if member == nil {
				continue
			}

			if selectedItem.IsConsumable() {
				// Usar consumible (Usable — Semana 6 Polimorfismo)
				item, err := party.RemoveFromBag(itemIdx)
				if err == nil {
					fmt.Println(" ", item.Use(member))
				}
			} else if selectedItem.IsTome() {
				// Grimorio (Bloque 4): se valida ANTES de sacarlo de la mochila para no
				// consumirlo en un intento de clase equivocada.
				if !selectedItem.CanTeach(member) {
					fmt.Printf("❌ [%s] es un grimorio de %s. %s no puede aprovecharlo.\n", selectedItem.Name(), selectedItem.TomeClass(), member.Name())
				} else {
					item, err := party.RemoveFromBag(itemIdx)
					if err == nil {
						fmt.Println(" ", item.Use(member))
					}
				}
			} else if selectedItem.IsWeapon() {
				// Equipar Arma
				item, err := party.RemoveFromBag(itemIdx)
				if err == nil {
					displaced, errEquip := member.EquipWeapon(&item)
					if errEquip != nil {
						fmt.Println("❌ Error:", errEquip)
						party.AddToBag(item) // Devolver a la mochila en caso de falla
					} else {
						if displaced != nil {
							party.AddToBag(*displaced)
						}
						fmt.Printf("⚔️ ¡%s equipó %s como su nueva arma!\n", member.Name(), item.Name())
					}
				}
			} else if selectedItem.IsArmor() {
				// Equipar Armadura
				item, err := party.RemoveFromBag(itemIdx)
				if err == nil {
					displaced, errEquip := member.EquipArmor(&item)
					if errEquip != nil {
						fmt.Println("❌ Error:", errEquip)
						party.AddToBag(item)
					} else {
						if displaced != nil {
							party.AddToBag(*displaced)
						}
						fmt.Printf("🛡️ ¡%s equipó %s como su nueva armadura!\n", member.Name(), item.Name())
					}
				}
			} else if selectedItem.IsAccessory() {
				// Equipar Accesorio (Bloque 10 — tercer slot de equipo)
				item, err := party.RemoveFromBag(itemIdx)
				if err == nil {
					displaced, errEquip := member.EquipAccessory(&item)
					if errEquip != nil {
						fmt.Println("❌ Error:", errEquip)
						party.AddToBag(item)
					} else {
						if displaced != nil {
							party.AddToBag(*displaced)
						}
						fmt.Printf("🧿 ¡%s equipó %s como su nuevo accesorio!\n", member.Name(), item.Name())
					}
				}
			}

		case 2:
			// Descartar
			removed, err := party.RemoveFromBag(itemIdx)
			if err == nil {
				fmt.Printf("🗑️ El party descartó [%s] de la mochila.\n", removed.Name())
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

// selectPartyMember pide elegir un miembro del party de una lista dada (equipar un
// objeto, usar un consumible, ver el diario de misiones de quién, etc.). Si solo hay un
// candidato, lo retorna directo sin preguntar.
func selectPartyMember(members []*models.Character, prompt string) *models.Character {
	if len(members) == 0 {
		return nil
	}
	if len(members) == 1 {
		return members[0]
	}

	fmt.Println("\n" + prompt)
	for idx, m := range members {
		fmt.Printf(" [%d] %s (%s) — Nivel %d — HP: %d/%d\n", idx+1, m.Name(), m.Class(), m.Level(), m.HP(), m.MaxHP())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice < 1 || choice > len(members) {
		return nil
	}
	return members[choice-1]
}
