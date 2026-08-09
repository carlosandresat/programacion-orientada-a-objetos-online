package game

import (
	"fmt"
	"rpg-project/models"
)

// ChallengeBoss muestra el roster de jefes disponibles (opción "Enfrentar a un
// Jefe" del menú principal), deja al jugador elegir contra cuál pelear y arranca
// el combate — siempre en solitario. Retorna true si el jugador murió, mismo
// contrato que Explore, para que main.go dispare el Game Over.
func ChallengeBoss(player *models.Character) bool {
	fmt.Println("\n=============================================")
	fmt.Println("👑 SALÓN DE JEFES")
	fmt.Println("=============================================")
	for idx, entry := range models.BossRoster {
		warning := ""
		if player.Level() < entry.RecommendedLevel {
			warning = "  ⚠️ Estás por debajo del nivel recomendado"
		}
		fmt.Printf(" [%d] %s [%s] — Nivel recomendado: %d — %s%s\n",
			idx+1, entry.Name, entry.Element, entry.RecommendedLevel, entry.Profile, warning)
	}
	fmt.Println(" [0] Volver al menú principal")
	fmt.Println("---------------------------------------------")
	fmt.Printf("Tu nivel actual: %d\n", player.Level())
	fmt.Print("¿A qué jefe quieres enfrentarte?: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil || choice == 0 {
		return false
	}
	if choice < 1 || choice > len(models.BossRoster) {
		fmt.Println("❌ Opción inválida.")
		return false
	}

	boss := models.BossRoster[choice-1].Build()
	fmt.Printf("\n👑 ¡Te enfrentas a %s por voluntad propia!\n", boss.Name())
	victorious := StartCombat(player, []*models.Enemy{boss})
	return !victorious && !player.IsAlive()
}
