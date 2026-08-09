package game

import (
	"fmt"
	"math/rand"
	"rpg-project/models"
)

// Explore resuelve la opción "Explorar Mazmorra" del menú principal. Primero
// comprueba si corresponde un encuentro de jefe garantizado; si no, hace una
// tirada ponderada entre combate, hallazgos, trampas, un mercader ambulante o
// nada. Retorna true si el jugador murió (para que main.go dispare el Game Over).
func Explore(player *models.Character) bool {
	if models.ShouldTriggerBoss(player) {
		return exploreBossEncounter(player)
	}

	roll := rand.Intn(100)
	switch {
	case roll < 55: // 0-54: Combate (55%)
		return exploreCombat(player)
	case roll < 70: // 55-69: Encontrar Oro (15%)
		exploreFindGold(player)
	case roll < 82: // 70-81: Encontrar Objeto (12%)
		exploreFindItem(player)
	case roll < 92: // 82-91: Trampa (10%)
		exploreTrap(player)
	case roll < 97: // 92-96: Mercader Ambulante (5%)
		exploreWanderingMerchant(player)
	default: // 97-99: Nada (3%)
		fmt.Println("\n🌲 Caminas por la mazmorra... el camino está en silencio. No encuentras nada.")
	}

	return false
}

func exploreBossEncounter(player *models.Character) bool {
	boss := models.GetBossEncounter(player.Level())
	fmt.Println("\n👑 ¡Un poderoso enemigo bloquea tu camino!")
	victorious := StartCombat(player, []*models.Enemy{boss})
	player.ResetBossCounter()
	return !victorious && !player.IsAlive()
}

func exploreCombat(player *models.Character) bool {
	enemies := rollEncounterGroup(player.Level())
	victorious := StartCombat(player, enemies)
	player.RecordEncounter()
	return !victorious && !player.IsAlive()
}

// rollEncounterGroup decide si el combate será 1v1 (70%) o una oleada de 2 enemigos
// (30%, con posibles repetidos). Se limita a 2 para no desbalancear ni saturar el menú.
func rollEncounterGroup(level int) []*models.Enemy {
	if rand.Intn(100) < 30 {
		return []*models.Enemy{models.GetRandomEnemy(level), models.GetRandomEnemy(level)}
	}
	return []*models.Enemy{models.GetRandomEnemy(level)}
}

func exploreFindGold(player *models.Character) {
	amount := 10 + rand.Intn(31) + (player.Level()-1)*5 // base 10-40, + bonus por nivel
	player.AddGold(amount)
	fmt.Printf("\n💰 ¡Encontraste %d monedas de oro en el suelo!\n", amount)
}

func explorationLootPool() []models.Item {
	return []models.Item{
		models.NewItem("Poción de Vida", models.CategoryConsumable, 30, 20),
		models.NewItem("Elixir de Maná", models.CategoryConsumable, 20, 25),
	}
}

func exploreFindItem(player *models.Character) {
	loot := explorationLootPool()
	found := loot[rand.Intn(len(loot))]
	player.AddToBag(found)
	fmt.Printf("\n🎁 ¡Encontraste un objeto! Añadiste [%s] a tu mochila.\n", found.Name())
}

func exploreTrap(player *models.Character) {
	damage := 5 + rand.Intn(11) // 5-15
	player.TakeDamage(damage)
	fmt.Printf("\n⚠️ ¡Caíste en una trampa oculta! Sufres %d puntos de daño.\n", damage)
}

// exploreWanderingMerchant abre una mini-tienda de 2 objetos aleatorios del catálogo
// general, reutilizando el mismo buyMenu que la tienda principal (game/shop.go).
func exploreWanderingMerchant(player *models.Character) {
	fmt.Println("\n🧙 ¡Un mercader ambulante te ofrece algunos de sus objetos!")

	catalog := models.GetShopCatalog()
	offer := make([]models.Item, 0, 2)
	usedIdx := make(map[int]bool)
	for len(offer) < 2 && len(offer) < len(catalog) {
		idx := rand.Intn(len(catalog))
		if usedIdx[idx] {
			continue
		}
		usedIdx[idx] = true
		offer = append(offer, catalog[idx])
	}

	buyMenu(player, offer)
}
