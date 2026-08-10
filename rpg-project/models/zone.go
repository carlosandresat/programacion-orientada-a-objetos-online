package models

import "math/rand"

// ==================================================
// ZONAS / BIOMAS (Bloque 11 — Exploración)
// ==================================================

// Zone representa un bioma explorable: el jugador elige uno antes de entrar a la mazmorra
// (ver game.Explore), y cada zona restringe el pool de enemigos comunes a un subconjunto
// temático del bestiario (models.EnemyBestiary, Bloque 8). Le da sentido a preparar equipo
// elemental adecuado antes de explorar, en vez de que cualquier enemigo pueda aparecer en
// cualquier parte.
type Zone struct {
	name             string
	description      string
	enemyKeys        []string // claves de EnemyBestiary propias de este bioma
	recommendedLevel int
}

func (z Zone) Name() string          { return z.name }
func (z Zone) Description() string   { return z.description }
func (z Zone) RecommendedLevel() int { return z.recommendedLevel }

// RandomEnemy elige un enemigo del pool temático de la zona, escalado al nivel dado — mismo
// criterio que GetRandomEnemy (Bloque 8), incluida la misma probabilidad (~15%) de aparecer
// como variante Élite, pero restringido a las claves de EnemyBestiary propias del bioma.
func (z Zone) RandomEnemy(level int) *Enemy {
	key := z.enemyKeys[rand.Intn(len(z.enemyKeys))]
	enemy := EnemyBestiary[key](level)

	if rand.Intn(100) < 15 {
		enemy.MakeElite()
	}
	return enemy
}

// ZoneOrder fija el orden de presentación del menú de selección de zona (Bloque 11): los
// maps de Go no garantizan orden de iteración, así que el menú recorre este slice en vez de
// ZoneRegistry directamente.
var ZoneOrder = []string{"Bosque", "Cripta", "Volcán", "Glaciar", "Abismo", "Santuario"}

// ZoneRegistry es el registro de biomas explorables (Bloque 11): mismo patrón de mapa que
// ClassRegistry (Bloque 1) — añadir un bioma nuevo es agregar una entrada aquí y en
// ZoneOrder, sin tocar el menú de selección ni game.Explore.
var ZoneRegistry = map[string]Zone{
	"Bosque": {
		name:             "Bosque",
		description:      "Claros verdes patrullados por goblins, orcos y halcones de tormenta.",
		enemyKeys:        []string{"Goblin", "Orco", "HalconViento"},
		recommendedLevel: 1,
	},
	"Cripta": {
		name:             "Cripta",
		description:      "Catacumbas oscuras infestadas de no-muertos y cultistas.",
		enemyKeys:        []string{"Esqueleto", "NigromanteMenor", "SacerdoteCorrupto"},
		recommendedLevel: 3,
	},
	"Volcán": {
		name:             "Volcán",
		description:      "Cavernas de lava dominadas por demonios de fuego y gólems de piedra.",
		enemyKeys:        []string{"ImpFuego", "GolemPiedra"},
		recommendedLevel: 5,
	},
	"Glaciar": {
		name:             "Glaciar",
		description:      "Páramos helados donde acechan espectros y hechiceros de cristal.",
		enemyKeys:        []string{"EspectroHielo", "HechiceroCristal", "ElementalEscarcha"},
		recommendedLevel: 6,
	},
	"Abismo": {
		name:             "Abismo",
		description:      "Un vacío corrupto donde habitan los enemigos más oscuros del bestiario.",
		enemyKeys:        []string{"MagoOscuro", "NigromanteMenor", "TortugaAcorazada"},
		recommendedLevel: 8,
	},
	"Santuario": {
		name:             "Santuario",
		description:      "Ruinas sagradas custodiadas por guardianes de luz.",
		enemyKeys:        []string{"GuardianLuz", "TortugaAcorazada"},
		recommendedLevel: 7,
	},
}
