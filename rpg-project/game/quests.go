package game

import (
	"fmt"
	"rpg-project/models"
)

// ShowQuests despliega el diario de misiones: activas, completadas y permite
// reclamar la recompensa de las que ya se cumplieron.
func ShowQuests(player *models.Character) {
	for {
		quests := player.Quests()

		fmt.Println("\n=============================================")
		fmt.Println("📜 DIARIO DE MISIONES")
		fmt.Println("=============================================")
		if len(quests) == 0 {
			fmt.Println("🚫 No tienes misiones registradas.")
		} else {
			for idx, q := range quests {
				fmt.Printf(" [%d] %s\n", idx+1, q.StatusString())
			}
		}
		fmt.Println("---------------------------------------------")
		fmt.Println(" Ingresa el número de una misión completada para reclamar su recompensa.")
		fmt.Println(" [0] Volver al menú principal")
		fmt.Print("Selecciona una opción: ")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil || choice == 0 {
			return
		}

		if choice < 1 || choice > len(quests) {
			fmt.Println("❌ Opción inválida.")
			continue
		}

		if err := player.ClaimQuestReward(choice - 1); err != nil {
			fmt.Println("❌", err)
			continue
		}
		fmt.Println("💰 ¡Recompensa reclamada con éxito!")
	}
}
