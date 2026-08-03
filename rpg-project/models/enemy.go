package models

import (
	"fmt"
	"math/rand"
)

// Enemy representa a un oponente en combate (Semana 4 Structs)
type Enemy struct {
	name       string // Campos privados/no exportados (Semana 5 Encapsulación)
	element    string
	hp         int
	maxHP      int
	attack     int
	defense    int
	goldReward int
	xpReward   int
}

// Constructor de Enemigo
func NewEnemy(name, element string, level, baseHP, baseAttack, baseDefense, gold, xp int) *Enemy {
	// Escalamiento por nivel (Semana 1 Condicionales / Cálculos)
	multiplier := 1.0 + (float64(level-1) * 0.3)
	scaledHP := int(float64(baseHP) * multiplier)

	return &Enemy{
		name:       name,
		element:    element,
		hp:         scaledHP,
		maxHP:      scaledHP,
		attack:     int(float64(baseAttack) * multiplier),
		defense:    int(float64(baseDefense) * multiplier),
		goldReward: int(float64(gold) * multiplier),
		xpReward:   int(float64(xp) * multiplier),
	}
}

// Getters (Semana 5 Encapsulación)
func (e *Enemy) Name() string       { return e.name }
func (e *Enemy) Element() string    { return e.element }
func (e *Enemy) HP() int            { return e.hp }
func (e *Enemy) MaxHP() int         { return e.maxHP }
func (e *Enemy) Attack() int        { return e.attack }
func (e *Enemy) Defense() int       { return e.defense }
func (e *Enemy) GoldReward() int    { return e.goldReward }
func (e *Enemy) XPReward() int      { return e.xpReward }
func (e *Enemy) IsAlive() bool      { return e.hp > 0 }

// Métodos de Modificación / Mutación (Receptor por puntero - Semana 4)
func (e *Enemy) TakeDamage(amount int) {
	e.hp -= amount
	if e.hp < 0 {
		e.hp = 0
	}
}

func (e *Enemy) ReduceDefense(amount int) {
	e.defense -= amount
	if e.defense < 0 {
		e.defense = 0
	}
}

func (e *Enemy) ReduceAttack(amount int) {
	e.attack -= amount
	if e.attack < 1 {
		e.attack = 1
	}
}

// StatusString muestra información básica del enemigo
func (e *Enemy) StatusString() string {
	return fmt.Sprintf("👾 %s [%s] | HP: %d/%d | ATK: %d | DEF: %d",
		e.name, e.element, e.hp, e.maxHP, e.attack, e.defense)
}

// Map de Constructores de Enemigos (Demostración de Funciones como Valores - Semana 2 y Maps - Semana 3)
var EnemyBestiary = map[string]func(int) *Enemy{
	"Goblin": func(lvl int) *Enemy {
		return NewEnemy("Goblin del Bosque", ElementEarth, lvl, 45, 12, 3, 20, 35)
	},
	"Esqueleto": func(lvl int) *Enemy {
		return NewEnemy("Esqueleto Guerrero", ElementDark, lvl, 55, 15, 5, 25, 45)
	},
	"Orco": func(lvl int) *Enemy {
		return NewEnemy("Orco Brutal", ElementNone, lvl, 85, 20, 8, 40, 65)
	},
	"ImpFuego": func(lvl int) *Enemy {
		return NewEnemy("Demonio de Fuego", ElementFire, lvl, 50, 18, 2, 30, 50)
	},
	"EspectroHielo": func(lvl int) *Enemy {
		return NewEnemy("Espectro de Hielo", ElementWater, lvl, 60, 16, 6, 35, 55)
	},
	"GolemPiedra": func(lvl int) *Enemy {
		return NewEnemy("Gólem de Piedra", ElementEarth, lvl, 110, 14, 15, 50, 80)
	},
	"HalconViento": func(lvl int) *Enemy {
		return NewEnemy("Halcón de Tormenta", ElementWind, lvl, 40, 22, 4, 30, 50)
	},
	"MagoOscuro": func(lvl int) *Enemy {
		return NewEnemy("Mago Arcano Oscuro", ElementDark, lvl, 70, 25, 4, 60, 90)
	},
	"Dragón": func(lvl int) *Enemy {
		return NewEnemy("Gran Dragón Carmesí", ElementFire, lvl, 180, 35, 18, 150, 200)
	},
}

// GetRandomEnemy selecciona un enemigo aleatorio según el nivel dado
func GetRandomEnemy(playerLevel int) *Enemy {
	keys := []string{"Goblin", "Esqueleto", "Orco", "ImpFuego", "EspectroHielo", "GolemPiedra", "HalconViento", "MagoOscuro"}
	if playerLevel >= 3 {
		keys = append(keys, "Dragón")
	}

	selectedKey := keys[rand.Intn(len(keys))]
	return EnemyBestiary[selectedKey](playerLevel)
}
