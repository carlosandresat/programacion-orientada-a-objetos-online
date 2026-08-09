package models

// ==================================================
// REGISTRO DE CLASES (Bloque 1 — Fundamentos)
// ==================================================
// ClassDefinition agrupa toda la configuración inicial de una clase jugable: sus
// estadísticas base, el equipo con el que arranca y los hechizos que ya conoce.
// NewCharacter ya no decide esto con un switch — consulta ClassRegistry por nombre
// de clase. Añadir una clase nueva es agregar una entrada al mapa: el constructor
// no se toca.
type ClassDefinition struct {
	HP              int
	MP              int
	PhysicalAttack  int
	MagicAttack     int
	PhysicalDefense int
	MagicDefense    int
	Speed           int
	Gold            int

	// BuildEquipment crea el arma y la armadura iniciales de la clase. Puede
	// devolver (nil, nil) para una clase sin equipo de partida.
	BuildEquipment func() (weapon, armor *Item)

	// BuildSpells crea la lista de hechizos que el personaje ya conoce al crearse.
	BuildSpells func() []Spell
}

// defaultClassDefinition es el respaldo para un nombre de clase no registrado
// (mismo comportamiento que el antiguo caso "default" del switch): estadísticas
// genéricas, sin equipo ni hechizos iniciales.
var defaultClassDefinition = ClassDefinition{
	HP: 100, MP: 50,
	PhysicalAttack: 12, MagicAttack: 8,
	PhysicalDefense: 5, MagicDefense: 5,
	Speed: 10, Gold: 50,
	BuildEquipment: func() (*Item, *Item) { return nil, nil },
	BuildSpells:    func() []Spell { return nil },
}

// ClassRegistry — mapa de clases jugables disponibles (Semana 3 Maps + Semana 2
// Funciones como valores). Bloque 2 lo reemplazará con las 7 clases finales; por
// ahora conserva las 3 clases ya existentes (Warrior, Mage, Rogue) con sus mismos
// valores de siempre, solo que leídos desde el mapa en vez de un switch.
var ClassRegistry = map[string]ClassDefinition{
	"Warrior": {
		HP: 120, MP: 30,
		PhysicalAttack: 22, MagicAttack: 4,
		PhysicalDefense: 10, MagicDefense: 4,
		Speed: 8, Gold: 50,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewItem("Espada Corta de Hierro", CategoryWeapon, 10, 30)
			armor := NewItem("Armadura de Cuero", CategoryArmor, 5, 40)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{NewSpell("Grito de Guerra", ElementNone, "Buff", 6, 8)}
		},
	},
	"Mage": {
		HP: 75, MP: 90,
		PhysicalAttack: 4, MagicAttack: 20,
		PhysicalDefense: 3, MagicDefense: 8,
		Speed: 10, Gold: 75,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Varita de Aprendiz", 5, 40, ElementNone, EffectBoostMagic, 10)
			armor := NewItem("Túnica Básica", CategoryArmor, 2, 20)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{
				NewSpell("Bola de Fuego", ElementFire, "Damage", 8, 35),
				// Migrado de Water -> Ice (Bloque 1): con la matriz de 7 elementos ya
				// existe un elemento Hielo propio, y "Ráfaga de Hielo" debe golpear
				// como tal en vez de compartir el elemento Agua.
				NewSpell("Ráfaga de Hielo", ElementIce, "Damage", 6, 25),
			}
		},
	},
	"Rogue": {
		HP: 95, MP: 55,
		PhysicalAttack: 16, MagicAttack: 8,
		PhysicalDefense: 5, MagicDefense: 6,
		Speed: 16, Gold: 60,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Dagas Gemelas", 12, 45, ElementWind, EffectDrainMP, 3)
			armor := NewItem("Chaqueta Reforzada", CategoryArmor, 4, 35)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{NewSpell("Golpe Sombrío", ElementDark, "Damage", 7, 30)}
		},
	},

	// Ejemplo de cómo se añadiría una clase futura (Bloque 2 en adelante) sin tocar
	// NewCharacter: basta con agregar una entrada más a este mapa.
	//
	// "Bardo": {
	// 	HP: 90, MP: 70,
	// 	PhysicalAttack: 10, MagicAttack: 12,
	// 	PhysicalDefense: 6, MagicDefense: 7,
	// 	Speed: 11, Gold: 65,
	// 	BuildEquipment: func() (*Item, *Item) {
	// 		weapon := NewItem("Laúd de Combate", CategoryWeapon, 8, 50)
	// 		armor := NewItem("Capa de Viajero", CategoryArmor, 4, 30)
	// 		return &weapon, &armor
	// 	},
	// 	BuildSpells: func() []Spell {
	// 		return []Spell{NewSpell("Canción de Aliento", ElementNone, "Buff", 8, 6)}
	// 	},
	// },
}
