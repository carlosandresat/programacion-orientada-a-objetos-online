package game

import (
	"fmt"
	"rpg-project/models"
	"time"
)

// ChallengeBoss muestra el roster de jefes disponibles (opción "Enfrentar a un
// Jefe" del menú principal), deja al jugador elegir contra cuál pelear y arranca
// el combate del party completo contra él — el jefe siempre pelea en solitario, pero
// ahora se enfrenta a hasta 4 aliados a la vez (Bloque 3). Retorna true si el party fue
// aniquilado, mismo contrato que Explore, para que main.go dispare el Game Over.
func ChallengeBoss(party *models.Party) bool {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return false
	}

	fmt.Println("\n=============================================")
	fmt.Println("👑 SALÓN DE JEFES")
	fmt.Println("=============================================")
	for idx, entry := range models.BossRoster {
		warning := ""
		if party.AverageLevel() < entry.RecommendedLevel {
			warning = "  ⚠️ El party está por debajo del nivel recomendado"
		}
		fmt.Printf(" [%d] %s [%s] — Nivel recomendado: %d — %s%s\n",
			idx+1, entry.Name, entry.Element, entry.RecommendedLevel, entry.Profile, warning)
		// Pista de composición recomendada (Bloque 9): varios jefes están diseñados para
		// que ciertas composiciones de party no puedan ganar, así que esto es información
		// necesaria, no solo un consejo.
		fmt.Printf("      🧭 %s\n", entry.RecommendedComposition)
	}
	fmt.Println(" [0] Volver al menú principal")
	fmt.Println("---------------------------------------------")
	fmt.Printf("Nivel promedio del party: %d\n", party.AverageLevel())
	fmt.Print("¿A qué jefe quieren enfrentarse?: ")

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
	// CONCURRENCIA EJEMPLO (Bloque 12 / Semana 7): mismo helper de animación de carga que
	// game.Explore al entrar a una zona (ver playLoadingAnimation en game/exploration.go).
	playLoadingAnimation(fmt.Sprintf("🌀 Invocando a %s", boss.Name()), 450*time.Millisecond)
	fmt.Printf("\n👑 ¡El party se enfrenta a %s por voluntad propia!\n", boss.Name())
	victorious := StartCombat(party, []*models.Enemy{boss})
	return !victorious && party.IsWiped()
}
