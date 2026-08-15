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
// Funciones como valores). Bloque 2: las 7 clases finales, cada una con su propio
// kit de equipo y hechizos iniciales — ya no existe un "Curación Menor" universal
// aprendido por todos (ver NewCharacter en character.go). Solo Mago Blanco y
// Paladín arrancan con un hechizo de curación real; el Warrior tiene un "Segundo
// Aliento" de cura fija baja y costo alto, y el Rogue no tiene ninguno (depende de
// pociones). Las carencias de cada clase son intencionales, no se suavizan aquí.
var ClassRegistry = map[string]ClassDefinition{
	"Warrior": {
		HP: 130, MP: 25,
		PhysicalAttack: 22, MagicAttack: 3,
		PhysicalDefense: 11, MagicDefense: 4,
		Speed: 10, Gold: 50,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewItem("Espada Corta de Hierro", CategoryWeapon, 10, 30)
			armor := NewItem("Armadura de Cuero", CategoryArmor, 5, 40)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{
				NewEffectSpell("Grito de Guerra", ElementNone, SpellBuff, StatusBuffPhysicalAttack, 6, 8, 3),
				// Cura fija baja a costo muy alto (80% del maná total del Warrior):
				// una red de seguridad ocasional, no una fuente de curación real.
				NewSpell("Segundo Aliento", ElementNone, SpellHeal, 20, 15),
			}
		},
	},
	"Rogue": {
		HP: 95, MP: 45,
		PhysicalAttack: 18, MagicAttack: 6,
		PhysicalDefense: 6, MagicDefense: 5,
		Speed: 18, Gold: 60,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Dagas Gemelas", 12, 45, ElementWind, EffectDrainMP, 3)
			armor := NewItem("Chaqueta Reforzada", CategoryArmor, 4, 35)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			// Sin curación propia: el Rogue depende de pociones (carencia deliberada).
			return []Spell{NewSpell("Golpe Sombrío", ElementDark, SpellDamage, 7, 30)}
		},
	},
	"Paladín": {
		HP: 145, MP: 50,
		PhysicalAttack: 14, MagicAttack: 10,
		PhysicalDefense: 14, MagicDefense: 12,
		Speed: 8, Gold: 70,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Espada Sagrada", 12, 50, ElementLight, EffectNone, 0)
			armor := NewItem("Armadura Bendita", CategoryArmor, 12, 60)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{
				NewSpell("Luz Sanadora", ElementLight, SpellHeal, 14, 20),
				NewSpell("Juicio Radiante", ElementLight, SpellDamage, 10, 18),
			}
		},
	},
	"Mago Blanco": {
		HP: 80, MP: 100,
		PhysicalAttack: 3, MagicAttack: 14,
		PhysicalDefense: 4, MagicDefense: 12,
		Speed: 12, Gold: 75,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Cetro Sagrado", 4, 45, ElementLight, EffectBoostMagic, 12)
			armor := NewItem("Túnica Blanca", CategoryArmor, 3, 30)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{
				NewSpell("Luz Purificadora", ElementLight, SpellHeal, 12, 30),
				// Casi no hace daño (carencia deliberada): potencia baja aun con Luz.
				NewSpell("Destello de Luz", ElementLight, SpellDamage, 8, 14),
			}
		},
	},
	"Mago Negro": {
		HP: 70, MP: 95,
		PhysicalAttack: 3, MagicAttack: 24,
		PhysicalDefense: 3, MagicDefense: 8,
		Speed: 11, Gold: 75,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Varita de Aprendiz", 5, 40, ElementNone, EffectBoostMagic, 10)
			armor := NewItem("Túnica Básica", CategoryArmor, 2, 20)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			return []Spell{
				// Nivel 1: la versión más débil de su progresión de Fuego (Bloque 4)
				// — "Chispa de Fuego" → "Bola de Fuego" (Nivel 6) → "Infierno" (Nivel
				// 10), ver models/spellbook.go.
				NewSpell("Chispa de Fuego", ElementFire, SpellDamage, 5, 18),
				NewSpell("Ráfaga de Hielo", ElementIce, SpellDamage, 6, 25),
			}
		},
	},
	"Nigromante": {
		HP: 65, MP: 85,
		PhysicalAttack: 5, MagicAttack: 18,
		PhysicalDefense: 4, MagicDefense: 9,
		Speed: 10, Gold: 65,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Cetro de Huesos", 6, 50, ElementDark, EffectDrainMP, 4)
			armor := NewItem("Manto Fúnebre", CategoryArmor, 3, 30)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			// Drenaje real (Bloque 4): la mitad del daño infligido vuelve como Vida.
			return []Spell{NewDrainSpell("Toque Drenante", ElementDark, 9, 26, 50)}
		},
	},
	"Cazador": {
		HP: 105, MP: 40,
		PhysicalAttack: 20, MagicAttack: 8,
		PhysicalDefense: 7, MagicDefense: 6,
		Speed: 16, Gold: 60,
		BuildEquipment: func() (*Item, *Item) {
			weapon := NewElementalWeapon("Arco de Caza", 16, 45, ElementWind, EffectNone, 0)
			armor := NewItem("Chaleco de Cuero Reforzado", CategoryArmor, 6, 35)
			return &weapon, &armor
		},
		BuildSpells: func() []Spell {
			// Sin curación (carencia deliberada): físico rápido + utilidad de apoyo.
			return []Spell{
				NewEffectSpell("Marca de Caza", ElementNone, SpellBuff, StatusBuffPhysicalAttack, 7, 6, 3),
				NewSpell("Flecha de Viento", ElementWind, SpellDamage, 6, 20),
			}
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
	// 		return []Spell{NewEffectSpell("Canción de Aliento", ElementNone, SpellBuff, StatusBuffPhysicalAttack, 8, 6, 3)}
	// 	},
	// },
}
