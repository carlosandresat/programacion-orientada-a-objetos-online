package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"rpg-project/game"
	"rpg-project/models"
)

// ==================================================
// SALA DE COMBATE MULTIJUGADOR (Bloque E, Semana 8)
// ==================================================
// Room es la sala de un jefe: hasta 4 asientos, cada uno ocupado por un estudiante que eligió
// un personaje del pool del servidor. Por ahora solo existe una sala global (el servidor no
// soporta varias peleas simultáneas -- eso queda para "A futuro" en el roadmap); todo lo que
// hace falta para la demo de clase cabe en un único *Room.
//
// CONCURRENCIA EJEMPLO: cada petición HTTP corre en su propia goroutine (net/http las lanza
// así), así que dos estudiantes mandando /api/join o /api/action al mismo tiempo son una
// condición de carrera real sobre los mismos asientos y el mismo CombatState. mu protege todo
// el estado mutable de la sala; los métodos exportados de Room son la única forma de tocarlo.
type Room struct {
	mu sync.RWMutex

	pool []*models.Character // candidatos disponibles para tomar asiento (ver defaultPool)

	seats     [models.MaxPartySize]*Seat
	hostToken string // token del primer jugador en unirse: solo él puede llamar a Start

	boss  models.BossEntry
	party *models.Party
	state *models.CombatState // nil mientras la sala está en el lobby (combate no iniciado)

	// version se incrementa en cada mutación (unirse, iniciar, actuar) para que un cliente
	// que hace polling pueda notar de un vistazo si vale la pena volver a dibujar algo.
	version int
}

// Seat es un asiento ocupado: qué jugador humano lo tomó, con qué personaje del pool, y el
// token que lo identifica en las siguientes peticiones (join no requiere login, Semana 8
// decidió "sin login ni subida de archivos por ahora").
type Seat struct {
	Token      string
	PlayerName string
	PoolIndex  int
	Character  *models.Character
}

// NewRoom crea una sala vacía con el pool de personajes dado. El pool es responsabilidad de
// quien llama (ver defaultPool en este archivo): cuando exista el Bloque G, un pool.json
// cargado de disco puede pasarse aquí sin que Room necesite cambiar.
func NewRoom(pool []*models.Character) *Room {
	return &Room{pool: pool}
}

// loadPool lee el saves/pool.json que escribió cmd/seed (Bloque G): personajes de nivel
// 10-12 con talentos, equipo y hechizos ya conseguidos, listos para pelear contra un jefe sin
// que nadie tenga que jugar horas antes de la clase. Usa game.SaveDir() -- la misma variable
// GOQUEST_SAVE_DIR que el seed resuelve al escribir -- así que ambos siempre miran a la misma
// carpeta, tanto en local como dentro del contenedor del Bloque H.
//
// Si el archivo no existe o está corrupto (nadie corrió el seed todavía, por ejemplo en
// `go run ./web` sin preparación previa), cae en defaultPool(): el servidor arranca igual,
// aunque con personajes de nivel bajo poco vistosos contra un jefe.
func loadPool() []*models.Character {
	path := filepath.Join(game.SaveDir(), "pool.json")

	raw, err := os.ReadFile(path)
	if err != nil {
		log.Printf("⚠️  No se encontró %s (¿corriste `go run ./cmd/seed`?): uso el pool por defecto.", path)
		return defaultPool()
	}

	var dtos []models.CharacterDTO
	if err := json.Unmarshal(raw, &dtos); err != nil {
		log.Printf("⚠️  %s no es un JSON válido (%v): uso el pool por defecto.", path, err)
		return defaultPool()
	}
	if len(dtos) == 0 {
		log.Printf("⚠️  %s está vacío: uso el pool por defecto.", path)
		return defaultPool()
	}

	pool := make([]*models.Character, len(dtos))
	for i, dto := range dtos {
		pool[i] = dto.ToCharacter()
	}
	log.Printf("✅ Pool cargado desde %s: %d personaje(s).", path, len(pool))
	return pool
}

// defaultPool arma un personaje de cada una de las 7 clases cuando no hay saves/pool.json
// disponible: los sube unos niveles con GainXP para que no lleguen a nivel 1 a pelear contra
// un jefe. Es un relleno de respaldo, no el pool que se usa en la demo real.
func defaultPool() []*models.Character {
	classes := make([]string, 0, len(models.ClassRegistry))
	for class := range models.ClassRegistry {
		classes = append(classes, class)
	}
	sort.Strings(classes)

	pool := make([]*models.Character, 0, len(classes))
	for _, class := range classes {
		c := models.NewCharacter(class, class)
		c.GainXP(600)
		pool = append(pool, c)
	}
	return pool
}

// PoolCharacter describe, para GET /api/pool, un candidato disponible: su posición en el pool
// (el índice que POST /api/join espera recibir) y si ya lo tomó otro asiento.
type PoolCharacter struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Class string `json:"class"`
	Level int    `json:"level"`
	Taken bool   `json:"taken"`
}

// Pool devuelve el pool completo de la sala, marcando qué personajes ya están sentados.
func (r *Room) Pool() []PoolCharacter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]PoolCharacter, len(r.pool))
	for i, c := range r.pool {
		result[i] = PoolCharacter{
			Index: i, Name: c.Name(), Class: c.Class(), Level: c.Level(),
			Taken: r.seatByPoolIndex(i) != nil,
		}
	}
	return result
}

func (r *Room) seatByPoolIndex(index int) *Seat {
	for _, s := range r.seats {
		if s != nil && s.PoolIndex == index {
			return s
		}
	}
	return nil
}

func (r *Room) seatByToken(token string) *Seat {
	for _, s := range r.seats {
		if s != nil && s.Token == token {
			return s
		}
	}
	return nil
}

func newToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// Join asigna al primer asiento libre el personaje pool[poolIndex] (Bloque E.2/E.3). El
// primer jugador en unirse a la sala queda como anfitrión: isHost solo es true para él, y
// solo su token puede llamar a Start.
func (r *Room) Join(poolIndex int, playerName string) (seat *Seat, isHost bool, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.state != nil {
		return nil, false, errors.New("el combate ya empezó, no se puede unir a la sala")
	}
	if poolIndex < 0 || poolIndex >= len(r.pool) {
		return nil, false, errors.New("personaje de pool inválido")
	}
	if r.seatByPoolIndex(poolIndex) != nil {
		return nil, false, errors.New("ese personaje ya lo tomó otro jugador")
	}

	freeSlot := -1
	for i, s := range r.seats {
		if s == nil {
			freeSlot = i
			break
		}
	}
	if freeSlot == -1 {
		return nil, false, errors.New("la sala ya tiene los 4 asientos ocupados")
	}

	token, err := newToken()
	if err != nil {
		return nil, false, fmt.Errorf("no se pudo generar el token del asiento: %w", err)
	}

	newSeat := &Seat{Token: token, PlayerName: playerName, PoolIndex: poolIndex, Character: r.pool[poolIndex]}
	r.seats[freeSlot] = newSeat
	if r.hostToken == "" {
		r.hostToken = token
	}
	r.version++
	return newSeat, token == r.hostToken, nil
}

// seatedCharacters devuelve, en orden de asiento, los personajes de todos los asientos
// ocupados. Se asume ya bajo r.mu.
func (r *Room) seatedCharacters() []*models.Character {
	chars := make([]*models.Character, 0, len(r.seats))
	for _, s := range r.seats {
		if s != nil {
			chars = append(chars, s.Character)
		}
	}
	return chars
}

// Start arma el party con los personajes ya sentados y comienza el combate contra el jefe
// elegido (Bloque E.2): reproduce exactamente lo que hace game.StartCombat en consola --
// conceder bonos pendientes, resetear usos de disparadores y avanzar hasta el primer turno --
// pero guardando también los eventos que la consola solo imprimía, para que un jugador que
// consulte /api/state después de iniciado el combate vea el historial completo.
func (r *Room) Start(token, bossName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.state != nil {
		return errors.New("el combate ya está en curso")
	}
	if token == "" || token != r.hostToken {
		return errors.New("solo el anfitrión puede iniciar el combate")
	}

	seated := r.seatedCharacters()
	if len(seated) == 0 {
		return errors.New("nadie se ha unido a la sala todavía")
	}

	party := models.NewParty()
	for _, c := range seated {
		if err := party.Add(c); err != nil {
			return fmt.Errorf("no se pudo formar el party: %w", err)
		}
	}

	boss, err := selectBoss(bossName, party.AverageLevel())
	if err != nil {
		return err
	}

	state, introEvents := models.NewCombatState(party, []*models.Enemy{boss.Build()})
	state.Log = append(state.Log, introEvents...)
	state.Log = append(state.Log, models.AdvanceCombat(state, nil)...)

	r.boss = boss
	r.party = party
	r.state = state
	r.version++
	return nil
}

// selectBoss busca en BossRoster el jefe pedido por nombre; si no se pidió ninguno, elige el
// que tenga el RecommendedLevel más cercano al nivel promedio del party, igual que un
// anfitrión razonable elegiría a mano desde el menú de consola.
func selectBoss(name string, avgLevel int) (models.BossEntry, error) {
	if name != "" {
		for _, b := range models.BossRoster {
			if b.Name == name {
				return b, nil
			}
		}
		return models.BossEntry{}, fmt.Errorf("no existe un jefe llamado %q", name)
	}

	best := models.BossRoster[0]
	bestDiff := abs(best.RecommendedLevel - avgLevel)
	for _, b := range models.BossRoster[1:] {
		if diff := abs(b.RecommendedLevel - avgLevel); diff < bestDiff {
			best, bestDiff = b, diff
		}
	}
	return best, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Action valida que el token corresponda al aliado con el turno actual (Bloque E.6) y avanza
// el combate con esa acción ya elegida.
func (r *Room) Action(token string, action models.CombatAction) ([]models.CombatEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.state == nil {
		return nil, errors.New("el combate todavía no ha empezado")
	}
	if r.state.Outcome != models.CombatOngoing {
		return nil, errors.New("el combate ya terminó")
	}

	seat := r.seatByToken(token)
	if seat == nil {
		return nil, errors.New("token inválido")
	}
	if r.state.Turn == nil || r.state.Turn != seat.Character {
		return nil, errors.New("no es tu turno")
	}

	events := models.AdvanceCombat(r.state, &action)
	r.version++
	return events, nil
}

// SeatView describe un asiento ocupado para /api/state: quién lo tomó y con qué personaje.
type SeatView struct {
	Seat       int    `json:"seat"`
	PlayerName string `json:"playerName"`
	Character  string `json:"character"`
	Class      string `json:"class"`
	IsHost     bool   `json:"isHost"`
	IsYou      bool   `json:"isYou"`
}

// EnemyView es la vista de un enemigo tal como la ve un jugador de la sala web (Bloque E.7):
// si el Bestiario del party ya lo conoce, manda su EnemyDTO completo; si no, solo lo mínimo
// que ya se revela hoy en consola (nombre, elemento y la barra de HP -- ver
// game.enemyEncounterLine y la regla 1 del Bloque A de ocultar todo lo demás).
type EnemyView struct {
	Name    string           `json:"name"`
	Element string           `json:"element"`
	HP      int              `json:"hp"`
	MaxHP   int              `json:"maxHP"`
	Alive   bool             `json:"alive"`
	Known   bool             `json:"known"`
	Stats   *models.EnemyDTO `json:"stats,omitempty"`
}

// BagItemView describe un objeto de la mochila compartida del party para /api/state (Bloque
// F): el frontend necesita conocer el contenido de la mochila para construir las acciones
// "usar objeto" / "cambiar arma" / "cambiar armadura" (ItemIndex se refiere a esta misma
// lista), igual que ya puede ver los hechizos de cada aliado a través de CharacterDTO.Spells.
type BagItemView struct {
	Index      int    `json:"index"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	EffectType string `json:"effectType"`
	Element    string `json:"element"`
}

// RoomStateView es la respuesta completa de GET /api/state: "estado completo + número de
// versión" tal como lo pide la tabla de endpoints del roadmap. No hay entrega incremental por
// diseño -- el polling a ~1s de un juego por turnos no lo necesita (ver "Decisiones ya
// cerradas" en ROADMAP-SEMANA8.md).
type RoomStateView struct {
	Version int        `json:"version"`
	Started bool       `json:"started"`
	Seats   []SeatView `json:"seats"`

	Boss            string                `json:"boss,omitempty"`
	ActionCount     int                   `json:"actionCount,omitempty"`
	Outcome         string                `json:"outcome,omitempty"`
	Turn            string                `json:"turn,omitempty"`
	TurnOrder       []string              `json:"turnOrder,omitempty"`
	YourTurn        bool                  `json:"yourTurn"`
	Party           []models.CharacterDTO `json:"party,omitempty"`
	Enemies         []EnemyView           `json:"enemies,omitempty"`
	Bag             []BagItemView         `json:"bag,omitempty"`
	Log             []models.CombatEvent  `json:"log,omitempty"`
	PendingLevelUps []string              `json:"pendingLevelUps,omitempty"`
}

// StateFor arma la vista de la sala para el dueño de token: requiere estar sentado (no hay
// espectadores anónimos), y marca YourTurn/IsYou relativo a ese asiento -- el resto del
// estado (party, enemigos conocidos, log) es el mismo para todos porque el Bestiario es
// compartido por todo el party, no por jugador.
func (r *Room) StateFor(token string) (RoomStateView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	seat := r.seatByToken(token)
	if seat == nil {
		return RoomStateView{}, errors.New("token inválido")
	}

	view := RoomStateView{Version: r.version, Started: r.state != nil}
	for i, s := range r.seats {
		if s == nil {
			continue
		}
		view.Seats = append(view.Seats, SeatView{
			Seat: i, PlayerName: s.PlayerName, Character: s.Character.Name(), Class: s.Character.Class(),
			IsHost: s.Token == r.hostToken, IsYou: s.Token == token,
		})
	}

	if r.state == nil {
		return view, nil
	}

	view.Boss = r.boss.Name
	view.ActionCount = r.state.ActionCount
	view.Outcome = outcomeString(r.state.Outcome)

	members := r.state.Party.Members()
	view.Party = make([]models.CharacterDTO, len(members))
	for i, m := range members {
		view.Party[i] = m.ToDTO()
	}

	bestiary := r.state.Party.Bestiary()
	view.Enemies = make([]EnemyView, len(r.state.Enemies))
	for i, e := range r.state.Enemies {
		ev := EnemyView{Name: e.Name(), Element: e.Element(), HP: e.HP(), MaxHP: e.MaxHP(), Alive: e.IsAlive()}
		if bestiary.IsKnown(e.Name()) {
			ev.Known = true
			dto := e.ToDTO()
			ev.Stats = &dto
		}
		view.Enemies[i] = ev
	}

	if r.state.Turn != nil {
		view.Turn = r.state.Turn.Name()
		view.YourTurn = r.state.Turn == seat.Character
		view.TurnOrder = r.state.PreviewUpcomingTurns(r.state.Turn, 8)
	}

	bag := r.state.Party.Bag()
	view.Bag = make([]BagItemView, len(bag))
	for i, it := range bag {
		view.Bag[i] = BagItemView{Index: i, Name: it.Name(), Category: it.Category(), EffectType: it.EffectType(), Element: it.Element()}
	}

	view.Log = r.state.Log

	for _, m := range r.state.PendingLevelUps {
		if m.PendingTalentPoints() > 0 {
			view.PendingLevelUps = append(view.PendingLevelUps, m.Name())
		}
	}

	return view, nil
}

func outcomeString(o models.CombatOutcome) string {
	switch o {
	case models.CombatOngoing:
		return "ongoing"
	case models.CombatVictory:
		return "victory"
	case models.CombatDefeat:
		return "defeat"
	case models.CombatFled:
		return "fled"
	default:
		return "desconocido"
	}
}
