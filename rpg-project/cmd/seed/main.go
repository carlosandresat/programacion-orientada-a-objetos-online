// Comando cmd/seed (Bloque G, Semana 8): genera partidas pre-hechas con personajes de nivel
// alto para que el pool del servidor web (Bloque E) no tenga que armarse jugando horas antes
// de la clase. Reutiliza el motor normal de progresión del juego -- NewCharacter, GainXP,
// RollTalentOptions, ApplyTalent, SaveToSlot -- así que un personaje generado aquí es
// indistinguible de uno que un jugador subió de nivel a mano.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"

	"rpg-project/game"
	"rpg-project/models"
)

// targetLevelMin/Max acotan el nivel objetivo (10-12) pedido por el roadmap: alto pero sin
// tocar los niveles 10 exactos donde SIEMPRE se fuerza un talento ExtraPlus para todos, para
// que no todas las corridas del generador salgan idénticas en poder.
const (
	targetLevelMin = 10
	targetLevelMax = 12
)

// classStrategy decide, por clase, qué talentos priorizar al subir de nivel y si su
// equipamiento debe buscarse en la rama mágica o física del catálogo de tienda.
type classStrategy struct {
	talentPriority []models.TalentKind
	magic          bool
}

// strategies cubre las 7 clases jugables. El orden de talentPriority es la preferencia: se
// elige la primera opción ofrecida (RollTalentOptions da 3) cuyo Kind aparezca en la lista: si
// ninguna coincide, se toma la primera opción ofrecida sin más criterio.
var strategies = map[string]classStrategy{
	"Warrior":     {[]models.TalentKind{models.TalentPhysicalAttack, models.TalentCounterattack, models.TalentVitality}, false},
	"Rogue":       {[]models.TalentKind{models.TalentSpeed, models.TalentOpportunistStrike, models.TalentPhysicalAttack}, false},
	"Paladín":     {[]models.TalentKind{models.TalentPhysicalDefense, models.TalentVitality, models.TalentPhysicalAttack}, false},
	"Mago Blanco": {[]models.TalentKind{models.TalentMagicAttack, models.TalentManaWell, models.TalentMagicDefense}, true},
	"Mago Negro":  {[]models.TalentKind{models.TalentMagicAttack, models.TalentLingeringFlame, models.TalentManaWell}, true},
	"Nigromante":  {[]models.TalentKind{models.TalentHarvest, models.TalentMagicAttack, models.TalentManaWell}, true},
	"Cazador":     {[]models.TalentKind{models.TalentSpeed, models.TalentPhysicalAttack, models.TalentFleetFooted}, false},
}

// defaultStrategy cubre cualquier clase futura que no tenga entrada explícita en strategies:
// sube Vida sin más criterio, para que el generador no rompa si el registro de clases crece.
var defaultStrategy = classStrategy{talentPriority: []models.TalentKind{models.TalentVitality}}

// namesPerClass da 2 nombres propios distintos por clase (demo del cierre de Semana 8: el
// pool pasó de 1 a 2 personajes por clase para que los estudiantes puedan elegir de verdad
// entre dos con la misma clase). NewCharacter(class, class) usaba la clase como nombre, lo
// que era único con un solo personaje por clase pero colisionaría con dos -- el pool los
// distingue por índice, pero el jugador los distingue por nombre en la pantalla del lobby.
// defaultNames cubre cualquier clase futura sin entrada explícita aquí, igual que
// defaultStrategy hace con los talentos.
var namesPerClass = map[string][2]string{
	"Warrior":     {"Gareth", "Brynn"},
	"Rogue":       {"Silas", "Vex"},
	"Paladín":     {"Cedric", "Elara"},
	"Mago Blanco": {"Seraphina", "Alaric"},
	"Mago Negro":  {"Malachar", "Nyx"},
	"Nigromante":  {"Vorlag", "Morwenna"},
	"Cazador":     {"Kael", "Thessaly"},
}

var defaultNames = [2]string{"Aldric", "Wren"}

func main() {
	classes := make([]string, 0, len(models.ClassRegistry))
	for class := range models.ClassRegistry {
		classes = append(classes, class)
	}
	sort.Strings(classes)

	roster := models.NewRoster()
	for _, class := range classes {
		names, ok := namesPerClass[class]
		if !ok {
			names = defaultNames
		}
		for _, name := range names {
			c := buildCharacter(name, class)
			roster.Add(c)
			fmt.Printf("✅ %s (%s) generado en nivel %d\n", c.Name(), c.Class(), c.Level())
		}
	}

	if err := savePartySlots(roster); err != nil {
		fmt.Println("❌ Error guardando las ranuras de partida:", err)
		os.Exit(1)
	}

	if err := writePoolJSON(roster); err != nil {
		fmt.Println("❌ Error escribiendo pool.json:", err)
		os.Exit(1)
	}

	fmt.Println("🌱 Generación de partidas pre-hechas completa.")
}

// buildCharacter crea un personaje con el nombre y la clase dados, lo sube hasta un nivel
// objetivo aleatorio entre targetLevelMin y targetLevelMax (aplicando un talento por cada
// nivel según la estrategia de su clase) y lo equipa con lo mejor disponible en la tienda.
func buildCharacter(name, class string) *models.Character {
	c := models.NewCharacter(name, class)
	strategy, ok := strategies[class]
	if !ok {
		strategy = defaultStrategy
	}

	targetLevel := targetLevelMin + rand.Intn(targetLevelMax-targetLevelMin+1)
	for c.Level() < targetLevel {
		// Pedir exactamente la XP que falta para el siguiente nivel: GainXP sube de nivel
		// automáticamente al cruzar el umbral, y así se sube de a un nivel por vez para
		// poder aplicar el talento correspondiente antes de seguir subiendo.
		needed := c.XPToNext() - c.XP()
		c.GainXP(needed)

		for c.PendingTalentPoints() > 0 {
			options := models.RollTalentOptions(c.Level(), c.Class())
			choice := pickTalent(options, strategy.talentPriority)
			if err := c.ApplyTalent(choice); err != nil {
				// No debería pasar (siempre hay puntos pendientes aquí), pero un generador
				// no debe colgarse en un bucle infinito si algún día deja de ser cierto.
				break
			}
		}
	}

	equipFromShop(c, strategy)
	return c
}

// pickTalent elige, de las 3 opciones ofrecidas, la primera cuyo Kind figure en priority; si
// ninguna coincide, toma la primera opción ofrecida (ya viene en orden aleatorio de
// RollTalentOptions, así que "la primera" no favorece ningún talento en particular).
func pickTalent(options []models.TalentOption, priority []models.TalentKind) models.TalentOption {
	for _, kind := range priority {
		for _, opt := range options {
			if opt.Kind == kind {
				return opt
			}
		}
	}
	return options[0]
}

// rarityRank ordena las rarezas de peor a mejor para poder comparar dos ítems del catálogo.
func rarityRank(rarity string) int {
	switch rarity {
	case models.RarityLegendary:
		return 3
	case models.RarityEpic:
		return 2
	case models.RarityRare:
		return 1
	default:
		return 0
	}
}

// equipFromShop compra (conceptualmente) la mejor arma, armadura y accesorio disponibles en
// GetShopCatalog para la clase del personaje: rama mágica (BoostMagic/MagicDefense) para las
// clases mágicas de strategy.magic, rama física para el resto, y siempre la mejor rareza en
// caso de empate.
func equipFromShop(c *models.Character, strategy classStrategy) {
	catalog := models.GetShopCatalog()

	weapon := pickBestItem(catalog, func(it models.Item) bool {
		if !it.IsWeapon() {
			return false
		}
		if strategy.magic {
			return it.EffectType() == models.EffectBoostMagic
		}
		return it.EffectType() != models.EffectBoostMagic
	})
	if weapon != nil {
		if _, err := c.EquipWeapon(weapon); err != nil {
			fmt.Printf("⚠️  No se pudo equipar %s en %s: %v\n", weapon.Name(), c.Name(), err)
		}
	}

	armor := pickBestItem(catalog, func(it models.Item) bool {
		if !it.IsArmor() {
			return false
		}
		if strategy.magic {
			return it.EffectType() == models.EffectMagicDefense || it.EffectType() == models.EffectNone
		}
		return it.EffectType() != models.EffectMagicDefense
	})
	if armor != nil {
		if _, err := c.EquipArmor(armor); err != nil {
			fmt.Printf("⚠️  No se pudo equipar %s en %s: %v\n", armor.Name(), c.Name(), err)
		}
	}

	accessory := pickBestItem(catalog, func(it models.Item) bool { return it.IsAccessory() })
	if accessory != nil {
		if _, err := c.EquipAccessory(accessory); err != nil {
			fmt.Printf("⚠️  No se pudo equipar %s en %s: %v\n", accessory.Name(), c.Name(), err)
		}
	}
}

// pickBestItem devuelve, entre los ítems del catálogo que cumplen filter, el de mejor rareza
// (y a igual rareza, mayor ValueInt), o nil si ninguno cumple filter.
func pickBestItem(catalog []models.Item, filter func(models.Item) bool) *models.Item {
	var best *models.Item
	for i := range catalog {
		it := catalog[i]
		if !filter(it) {
			continue
		}
		if best == nil || rarityRank(it.Rarity()) > rarityRank(best.Rarity()) ||
			(rarityRank(it.Rarity()) == rarityRank(best.Rarity()) && it.ValueInt() > best.ValueInt()) {
			itCopy := it
			best = &itCopy
		}
	}
	return best
}

// savePartySlots reparte el PRINCIPIO del roster generado en ranuras de guardado reales,
// hasta llenar game.SaveSlotCount-1 (deja siempre la última libre para una partida real de
// práctica) -- partidos de hasta 4 personajes cada uno, ya que Party.Add topa en
// models.MaxPartySize. Solo hay 3 ranuras en total (game.SaveSlotCount), así que con las 14
// clases x 2 del pool actual, la mayoría de los personajes generados NO caben en una ranura:
// eso no es un problema, porque el pool que consume la demo web sale de pool.json
// (writePoolJSON, abajo), no de las ranuras. Las ranuras solo sirven para poder cargar un
// party pre-hecho jugando en consola.
func savePartySlots(roster *models.Roster) error {
	characters := roster.Characters()
	maxSlotsToFill := game.SaveSlotCount - 1

	slot := 1
	for start := 0; start < len(characters) && slot <= maxSlotsToFill; start += models.MaxPartySize {
		end := start + models.MaxPartySize
		if end > len(characters) {
			end = len(characters)
		}

		party := models.NewParty()
		for _, c := range characters[start:end] {
			if err := party.Add(c); err != nil {
				return fmt.Errorf("no se pudo añadir %s al party de la ranura %d: %w", c.Name(), slot, err)
			}
		}

		if err := game.SaveToSlot(roster, party, slot); err != nil {
			return fmt.Errorf("ranura %d: %w", slot, err)
		}
		fmt.Printf("💾 Ranura %d guardada con %d personaje(s).\n", slot, len(characters[start:end]))
		slot++
	}
	return nil
}

// writePoolJSON vuelca el roster completo como una lista de CharacterDTO en saves/pool.json:
// el formato que consumirá el servidor del Bloque E para poblar su pool sin tener que llamar
// a defaultPool() (ver la nota en web/room.go). Usa el mismo CharacterDTO que ya sirve para
// guardar partidas (models.Character.ToDTO), así que un personaje del pool se reconstruye con
// las mismas conversiones que ya existen para el guardado normal.
func writePoolJSON(roster *models.Roster) error {
	characters := roster.Characters()
	pool := make([]models.CharacterDTO, len(characters))
	for i, c := range characters {
		pool[i] = c.ToDTO()
	}

	// game.SaveDir() en vez de una ruta local: así el servidor web (Bloque H) lee el pool
	// exactamente de donde el seed lo escribió, incluso cuando GOQUEST_SAVE_DIR lo mueve.
	saveDir := game.SaveDir()
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de guardado: %w", err)
	}

	raw, err := json.MarshalIndent(pool, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo convertir el pool a JSON: %w", err)
	}

	path := filepath.Join(saveDir, "pool.json")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", path, err)
	}
	fmt.Printf("💾 %s escrito con %d personaje(s).\n", path, len(pool))
	return nil
}
