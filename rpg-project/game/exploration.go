package game

import (
	"fmt"
	"math/rand"
	"rpg-project/models"
	"time"
)

// Explore resuelve la opción "Explorar Mazmorra" del menú principal: una tirada ponderada
// entre once resultados posibles, restringidos al bioma elegido por el jugador (Bloque 11,
// ver models.Zone). Los jefes ya no aparecen aquí — se eligen desde el menú "Enfrentar a un
// Jefe" (ver game/bossmenu.go). Opera sobre el party activo completo (Bloque 3). Retorna
// true si el party fue aniquilado (para que main.go dispare el Game Over).
func Explore(party *models.Party, zone models.Zone) bool {
	if party.Size() == 0 {
		fmt.Println("\n🚫 Tu party no tiene personajes. Ve a 'Gestionar Roster y Party' primero.")
		return false
	}

	fmt.Printf("\n🗺️ El party se adentra en: %s.\n", zone.Name())
	// CONCURRENCIA EJEMPLO (Bloque 12 / Semana 7): animación de carga al entrar a la zona
	// (ver playLoadingAnimation más abajo). El mismo helper se reutiliza al enfrentar a un
	// jefe (game/bossmenu.go).
	playLoadingAnimation("🌀 Cargando la zona", 450*time.Millisecond)

	roll := rand.Intn(100)
	switch {
	case roll < 40: // 0-39: Combate (40%)
		return exploreCombat(zone, party)
	case roll < 48: // 40-47: Emboscada (8%)
		return exploreAmbush(zone, party)
	case roll < 58: // 48-57: Encontrar Oro (10%)
		exploreFindGold(party)
	case roll < 66: // 58-65: Encontrar Objeto (8%)
		exploreFindItem(party)
	case roll < 73: // 66-72: Trampa (7%)
		exploreTrap(party)
	case roll < 78: // 73-77: Mercader Ambulante (5%)
		exploreWanderingMerchant(party)
	case roll < 86: // 78-85: Santuario Elemental (8%)
		exploreShrine(party)
	case roll < 92: // 86-91: Campamento (6%)
		return exploreCamp(zone, party)
	case roll < 97: // 92-96: Cofre Cerrado (5%)
		exploreLockedChest(party)
	case roll < 99: // 97-98: Viajero Herido (2%)
		exploreWoundedTraveler(party)
	default: // 99: Nada (1%)
		fmt.Println("\n🌲 El party camina por la mazmorra... el camino está en silencio. No encuentran nada.")
		stealth := models.NewStatusEffect("Sigilo", models.StatusFirstStrikeBonus, models.ElementNone, 0, 20)
		party.AddPendingBuff(stealth)
		fmt.Println("🥷 ...pero avanzan sin ser detectados. El party gana [Sigilo]: el primer golpe del próximo combate hará el doble de daño.")
	}

	return false
}

func exploreCombat(zone models.Zone, party *models.Party) bool {
	// CONCURRENCIA EJEMPLO (Bloque 12 / Semana 7): la oleada se arma en su propia goroutine
	// (ver rollEncounterGroupAsync) mientras se imprime el resto del flujo de exploración; se
	// recoge del canal justo antes de que StartCombat la necesite.
	enemyCh := rollEncounterGroupAsync(zone, party.AverageLevel())
	fmt.Println("🌫️ Algo se mueve entre la maleza...")
	enemies := <-enemyCh
	victorious := StartCombat(party, enemies)
	return !victorious && party.IsWiped()
}

// rollEncounterGroup decide si el combate será 1v1 (70%) o una oleada de 2 enemigos
// (30%, con posibles repetidos), tomando ambos del pool temático de la zona (Bloque 11).
// Se limita a 2 para no desbalancear ni saturar el menú.
func rollEncounterGroup(zone models.Zone, level int) []*models.Enemy {
	if rand.Intn(100) < 30 {
		return []*models.Enemy{zone.RandomEnemy(level), zone.RandomEnemy(level)}
	}
	return []*models.Enemy{zone.RandomEnemy(level)}
}

// rollEncounterGroupAsync arranca rollEncounterGroup en su propia goroutine y devuelve un
// canal de solo lectura por el que llega el resultado (CONCURRENCIA EJEMPLO, Bloque 12):
// armar la oleada de un bioma solo lee datos de la zona y del bestiario
// (models.EnemyBestiary) sin tocar ningún estado compartido -- bajo riesgo -- así que es
// seguro calcularla en paralelo mientras el jugador todavía ve el resto del flujo de
// exploración en pantalla.
func rollEncounterGroupAsync(zone models.Zone, level int) <-chan []*models.Enemy {
	ch := make(chan []*models.Enemy, 1)
	go func() {
		ch <- rollEncounterGroup(zone, level)
	}()
	return ch
}

// exploreAmbush es un combate normal salvo que los enemigos entran con una Velocidad
// abrumadora durante la primera ronda (Bloque 11): la cola de iniciativa (Bloque 3) ya
// decide el orden por Velocidad descendente, así que basta con darles un empujón temporal
// para garantizar que golpeen primero, sin reescribir el motor de turnos.
func exploreAmbush(zone models.Zone, party *models.Party) bool {
	// CONCURRENCIA EJEMPLO (Bloque 12): mismo patrón que exploreCombat -- la oleada se arma
	// en paralelo mientras se imprime el aviso de la emboscada.
	enemyCh := rollEncounterGroupAsync(zone, party.AverageLevel())
	fmt.Println("\n🗡️ ¡EMBOSCADA! Un grupo de enemigos ataca por sorpresa antes de que el party pueda reaccionar.")
	enemies := <-enemyCh
	for _, e := range enemies {
		e.AddStatusEffect(models.NewStatusEffect("Ventaja de Emboscada", models.StatusBuffSpeed, models.ElementNone, 999, 1))
	}
	victorious := StartCombat(party, enemies)
	return !victorious && party.IsWiped()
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
// general, reutilizando el mismo buyMenu que la tienda principal (game/shop.go): comprar
// aquí también otorga el bono persistente "Buen Presagio" (Bloque 11, ver shop.go).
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

// elementalBlessings mapea cada elemento a la bendición temática que el santuario elemental
// puede ofrecer (Bloque 11): el bono persistente concreto que se encola en Party.pendingBuffs
// si el jugador elige ese altar.
var elementalBlessings = map[string]models.StatusEffect{
	models.ElementFire:  models.NewStatusEffect("Bendición de Fuego", models.StatusBuffPhysicalAttack, models.ElementFire, 6, 3),
	models.ElementWater: models.NewStatusEffect("Bendición de Agua", models.StatusBuffMagicDefense, models.ElementWater, 5, 3),
	models.ElementIce:   models.NewStatusEffect("Bendición de Hielo", models.StatusBuffPhysicalDefense, models.ElementIce, 5, 3),
	models.ElementEarth: models.NewStatusEffect("Bendición de Tierra", models.StatusBuffPhysicalDefense, models.ElementEarth, 6, 3),
	models.ElementWind:  models.NewStatusEffect("Bendición de Viento", models.StatusBuffSpeed, models.ElementWind, 4, 3),
	models.ElementLight: models.NewStatusEffect("Bendición de Luz", models.StatusBuffMagicAttack, models.ElementLight, 6, 3),
	models.ElementDark:  models.NewStatusEffect("Bendición de Oscuridad", models.StatusBuffMagicAttack, models.ElementDark, 6, 3),
}

// exploreShrine es un evento con decisión (Bloque 11): el santuario ofrece tres altares
// elementales al azar y el jugador elige cuál tocar, encolando esa bendición como bono
// persistente para el próximo combate.
func exploreShrine(party *models.Party) {
	fmt.Println("\n🕯️ ¡El party encuentra un santuario elemental! Tres altares brillan, cada uno ofrece una bendición distinta.")

	options := make([]string, 0, 3)
	used := make(map[string]bool)
	for len(options) < 3 && len(options) < len(models.Elements) {
		element := models.Elements[rand.Intn(len(models.Elements))]
		if used[element] {
			continue
		}
		used[element] = true
		options = append(options, element)
	}

	for idx, element := range options {
		blessing := elementalBlessings[element]
		fmt.Printf(" [%d] Altar de %s — %s\n", idx+1, element, blessing.Name())
	}
	fmt.Println(" [0] Ignorar el santuario")
	fmt.Print("¿Qué altar toca el party?: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(options) {
		fmt.Println("El party decide no perturbar el santuario y sigue su camino.")
		return
	}

	blessing := elementalBlessings[options[choice-1]]
	party.AddPendingBuff(blessing)
	fmt.Printf("🕯️ ¡El party recibe la [%s]! Se activará al iniciar el próximo combate.\n", blessing.Name())
}

// exploreCamp es un evento con decisión (Bloque 11): acampar cura a todo el party pero
// arriesga una emboscada nocturna; seguir de largo es seguro pero no cura a nadie.
func exploreCamp(zone models.Zone, party *models.Party) bool {
	fmt.Println("\n🏕️ El party encuentra un campamento abandonado con una fogata todavía tibia.")
	fmt.Println(" [1] Acampar y descansar (cura al party, pero arriesga una emboscada nocturna)")
	fmt.Println(" [2] Seguir de largo sin arriesgarse")
	fmt.Print("¿Qué decide el party?: ")

	var choice int
	fmt.Scan(&choice)

	if choice != 1 {
		fmt.Println("El party sigue de largo, prudente.")
		return false
	}

	for _, m := range party.AliveMembers() {
		m.Heal(m.MaxHP() / 2)
		m.RestoreMP(m.MaxMP() / 2)
	}
	fmt.Println("🔥 El party descansa junto al fuego y recupera la mitad de su Vida y Maná.")

	// Recuperación fuera de combate (Bloque B, Semana 8): un party arrasado tiene salida sin
	// gastar una Pluma de Fénix -- los caídos despiertan, pero con poco HP, no de golpe.
	for _, m := range party.Members() {
		if !m.IsAlive() {
			m.Revive(20)
			fmt.Printf("🕯️ ¡%s despierta débil junto a la fogata, pero con vida!\n", m.Name())
		}
	}

	if rand.Intn(100) < 20 {
		fmt.Println("\n⚠️ ¡Un merodeador los sorprende mientras dormían!")
		return exploreAmbush(zone, party)
	}
	return false
}

func lockedChestLootPool() []models.Item {
	return []models.Item{
		models.NewItem("Super Poción", models.CategoryConsumable, 80, 50).WithRarity(models.RarityCommon),
		models.NewAccessory("Anillo del Mercader", 130, models.ElementNone, models.EffectGoldBonus, 20, models.RarityCommon),
		models.NewTacticalConsumable("Elixir de Concentración", models.EffectTacticalMagicBoost, 6, 45, models.RarityRare),
	}
}

// exploreLockedChest es un evento con decisión (Bloque 11): forzar la cerradura arriesga
// caer en una trampa, dejarlo es siempre seguro pero sin recompensa.
func exploreLockedChest(party *models.Party) {
	fmt.Println("\n🔒 El party encuentra un cofre cerrado con un mecanismo intrincado.")
	fmt.Println(" [1] Forzar la cerradura (65% de éxito; si falla, salta una trampa)")
	fmt.Println(" [2] Dejarlo y seguir explorando")
	fmt.Print("¿Qué decide el party?: ")

	var choice int
	fmt.Scan(&choice)

	if choice != 1 {
		fmt.Println("El party decide no arriesgarse y deja el cofre atrás.")
		return
	}

	if rand.Intn(100) < 65 {
		loot := lockedChestLootPool()
		found := loot[rand.Intn(len(loot))]
		party.AddToBag(found)
		fmt.Printf("🗝️ ¡La cerradura cede! El party encuentra [%s] dentro del cofre.\n", found.Name())
		return
	}

	fmt.Println("💥 ¡La cerradura estaba trampeada!")
	exploreTrap(party)
}

// exploreWoundedTraveler es un evento con decisión (Bloque 11): ayudar cuesta una Poción de
// Vida de la mochila compartida a cambio de una recompensa en oro; ignorar no cuesta nada.
func exploreWoundedTraveler(party *models.Party) {
	fmt.Println("\n🩹 El party encuentra a un viajero herido junto al camino, pidiendo ayuda.")
	fmt.Println(" [1] Ayudarlo, cediéndole una Poción de Vida de la mochila del party")
	fmt.Println(" [2] Ignorarlo y seguir de largo")
	fmt.Print("¿Qué decide el party?: ")

	var choice int
	fmt.Scan(&choice)

	if choice != 1 {
		fmt.Println("El party sigue de largo. El viajero desaparece en el camino.")
		return
	}

	bag := party.Bag()
	potionIdx := -1
	for idx, item := range bag {
		if item.Name() == "Poción de Vida" {
			potionIdx = idx
			break
		}
	}

	if potionIdx == -1 {
		fmt.Println("😔 El party quiere ayudar, pero no lleva ninguna Poción de Vida para ofrecerle.")
		return
	}

	party.RemoveFromBag(potionIdx)
	reward := 30 + rand.Intn(41)
	party.AddGold(reward)
	fmt.Printf("🙏 ¡El viajero se recupera y, agradecido, comparte %d de oro con el party antes de partir!\n", reward)
}

// ==================================================
// ANIMACIÓN DE CARGA (Bloque 12 — Concurrencia, Semana 7)
// ==================================================

// playLoadingAnimation imprime message seguido de puntos suspensivos durante duration,
// combinando un time.Ticker (el pulso visual de cada punto) con select + time.After (el
// corte final) -- CONCURRENCIA EJEMPLO. Se usa al entrar a una zona (Explore, arriba) y al
// enfrentar a un jefe (game.ChallengeBoss, en game/bossmenu.go). Es el mismo par de
// primitivas -- select y time.After -- que necesitaría el temporizador de turno documentado
// como reto opcional en game/combat.go, aquí aplicado a algo de bajo riesgo: solo imprime en
// pantalla, no compite con ninguna otra fuente de entrada.
func playLoadingAnimation(message string, duration time.Duration) {
	fmt.Print(message)
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.After(duration)

	for {
		select {
		case <-ticker.C:
			fmt.Print(".")
		case <-timeout:
			fmt.Println()
			return
		}
	}
}
