package game

import (
	"fmt"
	"rpg-project/models"
)

// ShowQuests despliega el diario de misiones de un miembro del party: activas,
// completadas y permite reclamar la recompensa de las que ya se cumplieron. Las misiones
// siguen siendo personales de cada personaje (Bloque 3 no las toca), así que si el party
// tiene más de un integrante primero se elige de quién ver el diario; la recompensa
// reclamada va al fondo común y a la mochila compartida del party.
func ShowQuests(party *models.Party) {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return
	}

	member := selectPartyMember(party.Members(), "--- ¿DE QUÉ PERSONAJE QUIERES VER LAS MISIONES? ---")
	if member == nil {
		return
	}

	for {
		quests := member.Quests()

		fmt.Println("\n=============================================")
		fmt.Printf("📜 DIARIO DE MISIONES — %s\n", member.Name())
		fmt.Println("=============================================")
		if len(quests) == 0 {
			fmt.Println("🚫 No tiene misiones registradas.")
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

		if err := member.ClaimQuestReward(choice-1, party); err != nil {
			fmt.Println("❌", err)
			continue
		}
		fmt.Println("💰 ¡Recompensa reclamada al fondo del party con éxito!")
	}
}
