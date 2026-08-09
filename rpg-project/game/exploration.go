package game

import (
	"fmt"
	"math/rand"
	"rpg-project/models"
)

// Explore resuelve la opción "Explorar Mazmorra" del menú principal: una tirada
// ponderada entre combate, hallazgos, trampas, un mercader ambulante o nada. Los
// jefes ya no aparecen aquí — se eligen desde el menú "Enfrentar a un Jefe" (ver
// game/bossmenu.go). Opera sobre el party activo completo (Bloque 3). Retorna true si
// el party fue aniquilado (para que main.go dispare el Game Over).
func Explore(party *models.Party) bool {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return false
	}

	roll := rand.Intn(100)
	switch {
	case roll < 55: // 0-54: Combate (55%)
		return exploreCombat(party)
	case roll < 70: // 55-69: Encontrar Oro (15%)
		exploreFindGold(party)
	case roll < 82: // 70-81: Encontrar Objeto (12%)
		exploreFindItem(party)
	case roll < 92: // 82-91: Trampa (10%)
		exploreTrap(party)
	case roll < 97: // 92-96: Mercader Ambulante (5%)
		exploreWanderingMerchant(party)
	default: // 97-99: Nada (3%)
		fmt.Println("\n🌲 El party camina por la mazmorra... el camino está en silencio. No encuentran nada.")
	}

	return false
}

func exploreCombat(party *models.Party) bool {
	enemies := rollEncounterGroup(party.AverageLevel())
	victorious := StartCombat(party, enemies)
	return !victorious && party.IsWiped()
}

// rollEncounterGroup decide si el combate será 1v1 (70%) o una oleada de 2 enemigos
// (30%, con posibles repetidos). Se limita a 2 para no desbalancear ni saturar el menú.
func rollEncounterGroup(level int) []*models.Enemy {
	if rand.Intn(100) < 30 {
		return []*models.Enemy{models.GetRandomEnemy(level), models.GetRandomEnemy(level)}
	}
	return []*models.Enemy{models.GetRandomEnemy(level)}
}

func exploreFindGold(party *models.Party) {
	amount := 10 + rand.Intn(31) + (party.AverageLevel()-1)*5 // base 10-40, + bonus por nivel promedio
	party.AddGold(amount)
	fmt.Printf("\n💰 ¡El party encuentra %d monedas de oro en el suelo!\n", amount)
}

func explorationLootPool() []models.Item {
	return []models.Item{
		models.NewItem("Poción de Vida", models.CategoryConsumable, 30, 20),
		models.NewItem("Elixir de Maná", models.CategoryConsumable, 20, 25),
	}
}

func exploreFindItem(party *models.Party) {
	loot := explorationLootPool()
	found := loot[rand.Intn(len(loot))]
	party.AddToBag(found)
	fmt.Printf("\n🎁 ¡El party encuentra un objeto! Añadieron [%s] a la mochila compartida.\n", found.Name())
}

// exploreTrap hace caer en la trampa a un miembro al azar del party (no a todos), como
// si solo el que iba al frente la hubiera pisado.
func exploreTrap(party *models.Party) {
	alive := party.AliveMembers()
	if len(alive) == 0 {
		return
	}
	victim := alive[rand.Intn(len(alive))]
	damage := 5 + rand.Intn(11) // 5-15
	victim.TakeDamage(damage)
	fmt.Printf("\n⚠️ ¡%s cae en una trampa oculta! Sufre %d puntos de daño.\n", victim.Name(), damage)
}

// exploreWanderingMerchant abre una mini-tienda de 2 objetos aleatorios del catálogo
// general, reutilizando el mismo buyMenu que la tienda principal (game/shop.go).
func exploreWanderingMerchant(party *models.Party) {
	fmt.Println("\n🧙 ¡Un mercader ambulante le ofrece algunos de sus objetos al party!")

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

	buyMenu(party, offer)
}
