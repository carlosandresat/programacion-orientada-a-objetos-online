package models

import "errors"

// ==================================================
// PARTY (Bloque 3 — Roster, Party y Orden por Velocidad)
// ==================================================

// MaxPartySize es el máximo de personajes activos en el party al mismo tiempo (Decisiones
// de diseño, Bloque 3). Aplica a todo el juego: exploración y jefes.
const MaxPartySize = 4

// Party representa hasta 4 personajes del roster activos en la partida: exploran y
// combaten juntos. El oro y la mochila son compartidos por todo el party; el equipo
// (arma/armadura) sigue siendo individual de cada Character.
type Party struct {
	members []*Character
	bag     []Item
	gold    int

	// pendingBuffs son los bonos persistentes ganados durante la exploración (Bloque 11: ej.
	// Sigilo por el resultado "Nada", Buen Presagio por comprar en la tienda o al mercader).
	// Se conceden a todo el party al iniciar el próximo combate (ver game.StartCombat) y la
	// cola se vacía justo después — son de un solo uso, no se acumulan indefinidamente.
	pendingBuffs []StatusEffect

	// bestiary guarda la ficha completa de cada enemigo ya Inspeccionado (Bloque A, Semana
	// 8). Es compartido por todo el party, igual que el oro y la mochila.
	bestiary *Bestiary
}

// NewParty crea un party vacío, sin oro ni objetos.
func NewParty() *Party {
	return &Party{members: make([]*Character, 0, MaxPartySize), bag: make([]Item, 0), bestiary: NewBestiary()}
}

// Bestiary devuelve el bestiario compartido del party.
func (p *Party) Bestiary() *Bestiary { return p.bestiary }

// Members devuelve todos los personajes del party activo, vivos o caídos.
func (p *Party) Members() []*Character { return p.members }

// AliveMembers devuelve solo los miembros con HP > 0. La cola de iniciativa de combate
// (game/combat.go) solo puede actuar sobre estos.
func (p *Party) AliveMembers() []*Character {
	alive := make([]*Character, 0, len(p.members))
	for _, m := range p.members {
		if m.IsAlive() {
			alive = append(alive, m)
		}
	}
	return alive
}

// IsWiped indica derrota: el party tiene al menos un miembro y ninguno sigue con vida.
// Un party recién formado (0 miembros) no cuenta como "caído".
func (p *Party) IsWiped() bool {
	return len(p.members) > 0 && len(p.AliveMembers()) == 0
}

// Size devuelve cuántos personajes hay actualmente en el party activo.
func (p *Party) Size() int { return len(p.members) }

// IsFull indica si el party ya alcanzó el máximo de 4 miembros.
func (p *Party) IsFull() bool { return len(p.members) >= MaxPartySize }

// Add incorpora un personaje del roster al party activo (Manejo de Errores - Semana 5).
// La primera vez que un personaje se une a un party recibe su kit inicial (oro y pociones
// de clase, ver StarterKit en character.go): antes ese kit se asignaba directo en
// NewCharacter, pero ahora el oro y la mochila son del party, no del héroe individual.
func (p *Party) Add(c *Character) error {
	if p.IsFull() {
		return errors.New("el party ya tiene el máximo de 4 miembros")
	}
	if p.contains(c) {
		return errors.New("ese personaje ya está en el party")
	}

	p.members = append(p.members, c)

	if !c.starterKitGranted {
		gold, items := StarterKit(c.class)
		p.gold += gold
		p.bag = append(p.bag, items...)
		c.starterKitGranted = true
	}
	return nil
}

// Remove saca del party activo al personaje en ese índice. El roster lo conserva: solo
// deja de participar en exploración y combate hasta que se lo vuelva a añadir.
func (p *Party) Remove(index int) (*Character, error) {
	if index < 0 || index >= len(p.members) {
		return nil, errors.New("índice de miembro fuera de rango")
	}
	removed := p.members[index]
	p.members = append(p.members[:index], p.members[index+1:]...)
	return removed, nil
}

// RemoveCharacter saca del party activo a un personaje específico, si está presente. Se
// usa cuando el roster borra permanentemente a un personaje que además estaba en el party.
func (p *Party) RemoveCharacter(c *Character) {
	for i, m := range p.members {
		if m == c {
			p.members = append(p.members[:i], p.members[i+1:]...)
			return
		}
	}
}

func (p *Party) contains(c *Character) bool {
	for _, m := range p.members {
		if m == c {
			return true
		}
	}
	return false
}

// XPBonusMultiplier aplica el bono de XP por party pequeño (Decisiones de diseño, Bloque
// 3): cuanto menos personajes activos, mayor el bono, para no penalizar jugar con un party
// reducido — 1 miembro → +50%, 2 → +30%, 3 → +15%, 4 → +0%.
func (p *Party) XPBonusMultiplier() float64 {
	switch len(p.members) {
	case 1:
		return 1.50
	case 2:
		return 1.30
	case 3:
		return 1.15
	default:
		return 1.0
	}
}

// AverageLevel es el nivel promedio del party, usado para escalar encuentros de
// exploración y advertir en el menú de jefes ahora que el party puede mezclar personajes
// de niveles distintos.
func (p *Party) AverageLevel() int {
	if len(p.members) == 0 {
		return 1
	}
	total := 0
	for _, m := range p.members {
		total += m.Level()
	}
	return total / len(p.members)
}

// Oro y mochila compartidos (antes vivían en Character — ver StarterKit y Add más arriba).

func (p *Party) Gold() int { return p.gold }

func (p *Party) AddGold(amount int) { p.gold += amount }

func (p *Party) SpendGold(amount int) error {
	if p.gold < amount {
		return errors.New("¡oro insuficiente en el fondo común del party!")
	}
	p.gold -= amount
	return nil
}

func (p *Party) Bag() []Item { return p.bag }

func (p *Party) AddToBag(item Item) {
	p.bag = append(p.bag, item)
}

func (p *Party) RemoveFromBag(index int) (Item, error) {
	if index < 0 || index >= len(p.bag) {
		return Item{}, errors.New("índice de inventario fuera de rango")
	}
	item := p.bag[index]
	p.bag = append(p.bag[:index], p.bag[index+1:]...)
	return item, nil
}

// Bonos persistentes de exploración (Bloque 11) — ver pendingBuffs arriba.

// AddPendingBuff encola un bono persistente que se concederá a todo el party al iniciar el
// próximo combate.
func (p *Party) AddPendingBuff(se StatusEffect) {
	p.pendingBuffs = append(p.pendingBuffs, se)
}

// ConsumePendingBuffs devuelve todos los bonos persistentes acumulados y vacía la cola. La
// llama game.StartCombat exactamente una vez al iniciar cada combate.
func (p *Party) ConsumePendingBuffs() []StatusEffect {
	buffs := p.pendingBuffs
	p.pendingBuffs = nil
	return buffs
}
