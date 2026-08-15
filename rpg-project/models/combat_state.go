package models

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// ==================================================
// MOTOR DE COMBATE SIN CONSOLA (Bloque D, Semana 8)
// ==================================================
// Hasta este bloque, todo el estado de un combate vivía en variables locales de
// game.startCombat, y las decisiones del jugador se leían con fmt.Scan en pleno medio de la
// resolución de cada acción -- no había forma de ejecutar un combate salvo pegado a una
// terminal. CombatState reúne ese estado en un struct que cualquier cliente puede avanzar
// (AdvanceCombat) sin tocar stdin/stdout; game/combat.go pasa a ser un cliente más -- el
// primero, el de consola -- que arma un CombatAction interactivamente y llama a
// AdvanceCombat, exactamente lo mismo que hará más adelante un handler HTTP del Bloque E.
//
// El patrón que hace esto posible es separar la resolución de cada acción de su
// presentación: las funciones Resolve* (models/combat_resolve.go) devuelven un ActionResult
// con los eventos ocurridos en vez de imprimir nada, y AdvanceCombat encadena esos
// resultados hasta el siguiente punto donde hace falta una decisión humana.

// ctThreshold es el umbral de CT (Charge Time) que un combatiente debe cruzar para actuar
// (Bloque C.3): cada tick suma su Velocidad efectiva a su propio contador; al cruzarlo,
// actúa y se le descuenta el costo de su acción, conservando el excedente.
const ctThreshold = 100

// Costos de acción en puntos de CT (Bloque C.4). Cuanto más barata la acción, antes vuelve a
// actuar quien la usa -- Inspeccionar cuesta media acción a propósito, para que no se sienta
// como un turno perdido (se conecta con el Bloque A).
const (
	CTCostInspect        = 50
	CTCostConsumable     = 70
	CTCostSwapEquipment  = 70
	CTCostPhysicalAttack = 100
	CTCostFleeFailed     = 100
	CTCostSupportSpell   = 110 // Curación, Buff, Pacto Oscuro (HPToMP) y Resurrección
	CTCostDamageSpell    = 120 // Daño, Debuff, DoT y Drenaje
	CTCostRiskySpell     = 140 // RiskyPhysical, RiskyMagic y Gamble
)

// maxEncounterSize limita cuántos enemigos puede haber a la vez en una oleada, para que un
// enemigo con el movimiento de Invocar (Bloque 8) no la haga crecer sin límite.
const maxEncounterSize = 5

// CombatOutcome identifica en qué estado quedó un combate.
type CombatOutcome int

const (
	CombatOngoing CombatOutcome = iota
	CombatVictory
	CombatDefeat
	CombatFled
)

// CombatActionKind identifica qué decidió hacer un aliado en su turno.
type CombatActionKind int

const (
	ActionPhysicalAttack CombatActionKind = iota
	ActionCastSpell
	ActionUseItem
	ActionSwapWeapon
	ActionSwapArmor
	ActionFlee
	ActionInspect
)

// CombatAction es la acción ya elegida por un aliado, lista para que AdvanceCombat la
// resuelva sin leer ninguna entrada (Bloque D.3): el cliente (consola hoy, la API web del
// Bloque E mañana) la arma completa -- objetivo incluido -- antes de invocar AdvanceCombat.
// Los índices se refieren siempre a las mismas listas que expone CombatState (Enemies,
// Party.Members(), el hechizo/objeto elegido) y valen -1 cuando no aplican a ese Kind.
type CombatAction struct {
	Kind CombatActionKind

	EnemyTargetIndex int // índice en CombatState.Enemies
	AllyTargetIndex  int // índice en CombatState.Party.Members()
	SpellIndex       int // índice en Character.Spells(), para ActionCastSpell
	ItemIndex        int // índice en Party.Bag(), para ActionUseItem/SwapWeapon/SwapArmor
}

// ActionResult es lo que devuelve cada función Resolve* (Bloque D.1): en vez de imprimir,
// reporta si la acción pudo ejecutarse, cuánto CT cuesta, si terminó el combate por huida, y
// la lista ordenada de eventos ocurridos. Success=false deja el turno del mismo aliado
// pendiente -- AdvanceCombat no gasta CT ni avanza si la acción no pudo resolverse (objetivo
// inválido, maná insuficiente, etc.), así que el cliente puede volver a intentar.
type ActionResult struct {
	Success  bool
	Cost     int
	Fled     bool
	Summoned *Enemy // no-nil solo cuando un enemigo invoca un refuerzo (Bloque 8)
	Events   []CombatEvent
}

// initiativeActor identifica a un combatiente dentro del motor CTB: exactamente uno de los
// dos punteros es no-nil. Se necesita distinguir aliado de enemigo porque solo los aliados
// generan una decisión humana -- la IA enemiga actúa sola.
type initiativeActor struct {
	ally  *Character
	enemy *Enemy
}

func (a initiativeActor) combatant() Combatant {
	if a.ally != nil {
		return a.ally
	}
	return a.enemy
}

// CombatState es el estado completo de un combate en curso (Bloque D.2): antes vivía entero
// en variables locales de game.startCombat. Party/Enemies exponen el estado real -- cualquier
// cliente puede leerlos para mostrar HP, MP, equipo, etc. sin pasar por ningún evento.
type CombatState struct {
	Party   *Party
	Enemies []*Enemy

	// ActionCount cuenta acciones ejecutadas, no rondas (Bloque C.7): con CTB no existen.
	ActionCount int

	// Log acumula, en orden, todo evento ocurrido en el combate -- el reemplazo serializable
	// del historial que antes de D acumulaba el CombatLogger atado a la consola.
	Log []CombatEvent

	// Turn es el aliado cuya decisión hace falta para seguir avanzando el combate; nil
	// mientras no haga falta ninguna (combate recién creado, terminado, o resolviendo turnos
	// automáticos). Solo apunta a un aliado vivo y sin Aturdimiento -- los turnos de enemigo,
	// de aliado caído o aturdido se resuelven solos dentro de AdvanceCombat.
	Turn *Character

	Outcome CombatOutcome

	// PendingLevelUps recoge, en victoria, a cada aliado que subió de nivel y todavía tiene
	// talentos por elegir (Bloque D.5): la elección ocurre después, fuera del motor -- ya no
	// bloquea dentro de AdvanceCombat como antes con PromptTalentChoice.
	PendingLevelUps []*Character

	// TurnStartEvents son los mensajes de disparadores OnTurnStart del aliado que acaba de
	// recibir el turno (Turn ya apunta a él). Se quedan fuera del lote que devuelve
	// AdvanceCombat a propósito: antes de D, ese mensaje se imprimía DESPUÉS del estado del
	// party/enemigos y justo ANTES del menú de acción -- si viajara en el mismo lote que el
	// resto de eventos automáticos, el cliente de consola lo imprimiría antes de ese estado,
	// invirtiendo el orden. El cliente drena este campo (y lo vacía) cuando va a mostrar el
	// turno del aliado, después de imprimir su estado.
	TurnStartEvents []CombatEvent

	ct map[Combatant]int // contador CT por combatiente (Bloque C.3); no se serializa
}

// NewCombatState arma un combate nuevo entre party y enemies: concede los bonos
// persistentes de exploración pendientes (Bloque 11) y reinicia los usos de los
// disparadores de combate del party (Bloque 6) -- exactamente lo que hacía startCombat antes
// de entrar a su bucle principal. Devuelve, además del estado, los eventos de esa concesión
// de bonos -- el cliente los muestra antes del primer AdvanceCombat, en el mismo punto en que
// antes se imprimían (justo antes del "--- ESTADO INICIAL ---" de la consola).
func NewCombatState(party *Party, enemies []*Enemy) (*CombatState, []CombatEvent) {
	state := &CombatState{
		Party:   party,
		Enemies: enemies,
		ct:      make(map[Combatant]int),
	}
	introEvents := applyPendingBuffs(party)
	for _, m := range party.Members() {
		m.ResetTriggerUses()
	}
	return state, introEvents
}

// NewAmbushCombatState es como NewCombatState, pero los enemigos llegan con su contador CT
// ya en el umbral (Bloque C, Semana 8): actúan antes que el party sin esperar ningún tick,
// el equivalente narrativo de una emboscada bajo un reloj CT continuo.
func NewAmbushCombatState(party *Party, enemies []*Enemy) (*CombatState, []CombatEvent) {
	state, introEvents := NewCombatState(party, enemies)
	for _, e := range enemies {
		state.ct[e] = ctThreshold
	}
	return state, introEvents
}

func (s *CombatState) actors() []initiativeActor {
	members := s.Party.Members()
	actors := make([]initiativeActor, 0, len(members)+len(s.Enemies))
	for _, m := range members {
		actors = append(actors, initiativeActor{ally: m})
	}
	for _, e := range s.Enemies {
		actors = append(actors, initiativeActor{enemy: e})
	}
	return actors
}

func cloneCT(ct map[Combatant]int) map[Combatant]int {
	copied := make(map[Combatant]int, len(ct))
	for c, v := range ct {
		copied[c] = v
	}
	return copied
}

// advanceToNextActor implementa el bucle de ticks del CTB (Bloque C.3): en cada tick, todo
// combatiente vivo suma su Velocidad efectiva a su propio contador CT; en cuanto alguno
// cruza ctThreshold, esa función retorna y es su turno. Si varios lo cruzan en el mismo
// tick (Velocidades iguales, por ejemplo), actúa primero el de mayor CT acumulado,
// desempatando por Velocidad y, si persiste el empate, al azar -- el resto sigue listo y
// actuará en la siguiente llamada sin ticks adicionales.
func advanceToNextActor(ct map[Combatant]int, actors []initiativeActor) initiativeActor {
	for {
		for _, a := range actors {
			c := a.combatant()
			if c.IsAlive() {
				ct[c] += c.Speed()
			}
		}

		ready := make([]initiativeActor, 0)
		for _, a := range actors {
			c := a.combatant()
			if c.IsAlive() && ct[c] >= ctThreshold {
				ready = append(ready, a)
			}
		}
		if len(ready) == 0 {
			continue
		}

		rand.Shuffle(len(ready), func(i, j int) { ready[i], ready[j] = ready[j], ready[i] })
		sort.SliceStable(ready, func(i, j int) bool {
			ci, cj := ready[i].combatant(), ready[j].combatant()
			if ct[ci] != ct[cj] {
				return ct[ci] > ct[cj]
			}
			return ci.Speed() > cj.Speed()
		})
		return ready[0]
	}
}

// PreviewUpcomingTurns simula hacia adelante count acciones sin mutar el estado real del
// combate (Bloque C.5): es lo que hace legible al CTB -- FFX siempre muestra quién actúa
// después, sin esto el sistema se siente arbitrario. La simulación asume que cada
// combatiente gasta el costo de un ataque físico estándar; es una aproximación deliberada,
// ya que el costo real de la próxima acción de un aliado depende de una elección que el
// jugador todavía no ha hecho.
//
// current es el combatiente cuyo turno se está resolviendo ahora mismo: advanceToNextActor
// ya subió su CT real por encima del umbral para seleccionarlo (ver el bucle de
// AdvanceCombat), así que el snapshot clonado de s.ct lo hereda todavía "listo". Sin
// descontarle aquí el costo de su turno actual, la simulación lo devuelve de inmediato como
// su propio próximo turno -- descontárselo primero reproduce el mismo efecto que tendrá
// gastar su CT real en cuanto termine de actuar.
func (s *CombatState) PreviewUpcomingTurns(current Combatant, count int) []string {
	snapshot := cloneCT(s.ct)
	snapshot[current] -= CTCostPhysicalAttack
	actors := s.actors()
	names := make([]string, 0, count)
	for i := 0; i < count; i++ {
		actor := advanceToNextActor(snapshot, actors)
		names = append(names, actor.combatant().Name())
		snapshot[actor.combatant()] -= CTCostPhysicalAttack
	}
	return names
}

func aliveEnemies(enemies []*Enemy) []*Enemy {
	alive := make([]*Enemy, 0, len(enemies))
	for _, e := range enemies {
		if e.IsAlive() {
			alive = append(alive, e)
		}
	}
	return alive
}

func anyAlive(enemies []*Enemy) bool {
	return len(aliveEnemies(enemies)) > 0
}

// AdvanceCombat es el corazón del Bloque D: recibe la acción ya elegida por el aliado
// pendiente (state.Turn) -- nil en la primera llamada, o cuando no hace falta ninguna
// decisión nueva todavía -- y avanza el combate hasta el siguiente punto donde vuelve a
// hacer falta una decisión humana, resolviendo por el camino los turnos automáticos:
// enemigos vía IA, y aliados aturdidos o caídos que simplemente pierden el turno. Devuelve,
// en orden, todos los eventos ocurridos durante esta llamada (también acumulados en
// CombatState.Log).
func AdvanceCombat(state *CombatState, action *CombatAction) []CombatEvent {
	// batch acumula, en orden, todo lo ocurrido en esta llamada -- de punta a punta y en la
	// misma goroutine, sin ningún productor concurrente del que desacoplarse (ver el
	// comentario de cabecera en models/combat_log.go sobre por qué esto ya no necesita un
	// canal ni una goroutine propia).
	var batch []CombatEvent

	if state.Outcome == CombatOngoing && action != nil && state.Turn != nil {
		ally := state.Turn
		result := resolveAllyAction(state, ally, *action)
		batch = append(batch, result.Events...)
		if result.Success {
			state.Turn = nil
			state.ct[ally] -= result.Cost
			if result.Fled {
				// La huida exitosa no cuenta como acción del resumen final (igual que
				// antes de D): actionCount se queda como estaba, aunque el evento se
				// etiqueta con el número que le habría tocado de haber continuado.
				state.Outcome = CombatFled
				batch = append(batch, CombatEvent{Turn: state.ActionCount + 1, Actor: ally.Name(), Message: "🏃💨 ¡El party logra huir del combate!"})
			} else {
				state.ActionCount++
				batch = append(batch, finishTurn(state)...)
			}
		}
	}

	for state.Outcome == CombatOngoing && state.Turn == nil {
		actors := state.actors()
		actor := advanceToNextActor(state.ct, actors)
		c := actor.combatant()

		batch = append(batch, CombatEvent{Message: "🎲 Próximos turnos: " + strings.Join(state.PreviewUpcomingTurns(c, 8), " → ")})

		stunned := c.HasStatus(StatusStun)
		for _, msg := range c.TickStatusEffects() {
			batch = append(batch, CombatEvent{Message: "  " + msg})
		}

		switch {
		case !c.IsAlive():
			batch = append(batch, CombatEvent{Message: fmt.Sprintf(" 💀 ¡%s cae por un efecto de estado antes de poder actuar!", c.Name())})

		case stunned:
			batch = append(batch, CombatEvent{Message: fmt.Sprintf("😵 ¡%s está aturdido y no puede actuar este turno!", c.Name())})
			state.ct[c] -= CTCostPhysicalAttack

		case actor.ally != nil:
			// Se guardan en TurnStartEvents, no en batch: el cliente los imprime después
			// del estado del party/enemigos, justo antes del menú, igual que antes de D
			// (ver el comentario de TurnStartEvents más arriba).
			state.TurnStartEvents = triggerEvents(actor.ally.FireTriggers(OnTurnStart, &TriggerContext{Owner: actor.ally, Turn: state.ActionCount + 1}))
			state.Turn = actor.ally

		default:
			target := selectEnemyTarget(state.Party)
			if target != nil {
				result := resolveEnemyTurn(actor.enemy, target, state.Enemies, state.ActionCount+1)
				batch = append(batch, result.Events...)
				if result.Summoned != nil {
					state.Enemies = append(state.Enemies, result.Summoned)
				}
				state.ct[c] -= result.Cost
				state.ActionCount++
			}
		}

		if state.Turn == nil {
			batch = append(batch, finishTurn(state)...)
		}
	}

	state.Log = append(state.Log, batch...)
	return batch
}

// finishTurn revisa el fin de combate tras cada turno resuelto (aliado, enemigo, aturdido o
// caído) -- exactamente los mismos dos chequeos que antes corrían incondicionalmente al
// final de cada vuelta del for de startCombat. Devuelve los eventos que produjo, si los hubo.
func finishTurn(state *CombatState) []CombatEvent {
	if !anyAlive(state.Enemies) {
		events := resolveVictory(state)
		state.Outcome = CombatVictory
		return events
	}
	if state.Party.IsWiped() {
		state.Outcome = CombatDefeat
		return []CombatEvent{{Message: "💀 ¡TODO EL PARTY HA CAÍDO EN COMBATE!"}}
	}
	return nil
}

// triggerEvents envuelve los mensajes ya armados por Character.FireTriggers en CombatEvent,
// listos para devolverse como parte del ActionResult/batch de AdvanceCombat (Bloque 6/D).
func triggerEvents(messages []string) []CombatEvent {
	events := make([]CombatEvent, len(messages))
	for i, msg := range messages {
		events[i] = CombatEvent{Message: "  " + msg}
	}
	return events
}

// resolveAllyAction despacha la acción ya elegida de un aliado a la función Resolve*
// correspondiente (Bloque D.1, ver models/combat_resolve.go).
func resolveAllyAction(state *CombatState, ally *Character, action CombatAction) ActionResult {
	switch action.Kind {
	case ActionPhysicalAttack:
		return ResolvePhysicalAttack(state, ally, action)
	case ActionCastSpell:
		return ResolveSpell(state, ally, action)
	case ActionUseItem:
		return ResolveItem(state, action)
	case ActionSwapWeapon:
		return ResolveSwapWeapon(state, ally, action)
	case ActionSwapArmor:
		return ResolveSwapArmor(state, ally, action)
	case ActionFlee:
		return ResolveFlee(state, ally)
	case ActionInspect:
		return ResolveInspect(state, ally, action)
	default:
		return ActionResult{Events: []CombatEvent{{Message: "❌ Acción desconocida."}}}
	}
}
