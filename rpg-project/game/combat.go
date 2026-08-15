package game

import (
	"fmt"
	"math"
	"math/rand"
	"rpg-project/models"
	"sort"
	"strings"
	"sync"
)

// initiativeActor identifica a un combatiente dentro del motor CTB (Bloque C, Semana 8):
// exactamente uno de los dos punteros es no-nil. Se necesita distinguir aliado de enemigo
// porque solo los aliados muestran un menú de acción — la IA enemiga actúa sola.
type initiativeActor struct {
	ally  *models.Character
	enemy *models.Enemy
}

func (a initiativeActor) combatant() models.Combatant {
	if a.ally != nil {
		return a.ally
	}
	return a.enemy
}

// ==================================================
// MOTOR CTB (Bloque C, Semana 8)
// ==================================================
// Charge Time Battle: cada combatiente tiene un contador CT que empieza en 0 y sube
// Velocidad puntos por tick. En cuanto cruza ctThreshold, actúa; tras actuar se le
// descuenta el costo CT de su acción (tabla actionCost* más abajo) y el excedente se
// conserva -- así la frecuencia de turnos queda directamente proporcional a la Velocidad
// (ver "Por qué CTB y cuál es su trampa" en ROADMAP-SEMANA8.md). El contador vive aquí, no
// en Character/Enemy: es un detalle exclusivo de un combate en curso, no necesita
// serializarse y no ensucia el modelo.
const ctThreshold = 100

// Costos de acción en puntos de CT (Bloque C.4, Semana 8). Cuanto más barata la acción,
// antes vuelve a actuar quien la usa -- Inspeccionar cuesta media acción a propósito, para
// que no se sienta como un turno perdido (se conecta con el Bloque A).
const (
	ctCostInspect        = 50
	ctCostConsumable     = 70
	ctCostSwapEquipment  = 70
	ctCostPhysicalAttack = 100
	ctCostFleeFailed     = 100
	ctCostSupportSpell   = 110 // Curación, Buff, Pacto Oscuro (HPToMP) y Resurrección
	ctCostDamageSpell    = 120 // Daño, Debuff, DoT y Drenaje
	ctCostRiskySpell     = 140 // RiskyPhysical, RiskyMagic y Gamble
)

// ctState guarda el contador CT de cada combatiente durante todo el combate. No se
// reinicia entre "rondas" porque, con CTB, ya no existen rondas (Bloque C.7): es un único
// reloj que corre de punta a punta del combate.
type ctState struct {
	values map[models.Combatant]int
}

func newCTState() *ctState {
	return &ctState{values: make(map[models.Combatant]int)}
}

// clone copia los valores actuales para poder simular el futuro sin mutar el combate real
// (Bloque C.5, previsualización de turnos).
func (s *ctState) clone() *ctState {
	copied := make(map[models.Combatant]int, len(s.values))
	for c, ct := range s.values {
		copied[c] = ct
	}
	return &ctState{values: copied}
}

func (s *ctState) spend(c models.Combatant, cost int) {
	s.values[c] -= cost
}

// combatActors arma la lista de todos los combatientes del encuentro, vivos o caídos:
// enemies puede crecer durante el combate (Invocar, Bloque 8), así que se reconstruye en
// cada llamada en vez de guardarse una sola vez al empezar.
func combatActors(party *models.Party, enemies []*models.Enemy) []initiativeActor {
	actors := make([]initiativeActor, 0, len(party.Members())+len(enemies))
	for _, m := range party.Members() {
		actors = append(actors, initiativeActor{ally: m})
	}
	for _, e := range enemies {
		actors = append(actors, initiativeActor{enemy: e})
	}
	return actors
}

// advanceToNextActor implementa el bucle de ticks del CTB (Bloque C.3): en cada tick, todo
// combatiente vivo suma su Velocidad efectiva a su propio contador CT; en cuanto alguno
// cruza ctThreshold, esa función retorna y es su turno. Si varios lo cruzan en el mismo
// tick (Velocidades iguales, por ejemplo), actúa primero el de mayor CT acumulado,
// desempatando por Velocidad y, si persiste el empate, al azar -- el resto sigue listo y
// actuará en la siguiente llamada sin ticks adicionales.
func advanceToNextActor(ct *ctState, actors []initiativeActor) initiativeActor {
	for {
		for _, a := range actors {
			c := a.combatant()
			if c.IsAlive() {
				ct.values[c] += c.Speed()
			}
		}

		ready := make([]initiativeActor, 0)
		for _, a := range actors {
			c := a.combatant()
			if c.IsAlive() && ct.values[c] >= ctThreshold {
				ready = append(ready, a)
			}
		}
		if len(ready) == 0 {
			continue
		}

		rand.Shuffle(len(ready), func(i, j int) { ready[i], ready[j] = ready[j], ready[i] })
		sort.SliceStable(ready, func(i, j int) bool {
			ci, cj := ready[i].combatant(), ready[j].combatant()
			if ct.values[ci] != ct.values[cj] {
				return ct.values[ci] > ct.values[cj]
			}
			return ci.Speed() > cj.Speed()
		})
		return ready[0]
	}
}

// previewUpcomingTurns simula hacia adelante count acciones sin mutar el estado real del
// combate (Bloque C.5): es lo que hace legible al CTB -- FFX siempre muestra quién actúa
// después, sin esto el sistema se siente arbitrario. La simulación asume que cada
// combatiente gasta el costo de un ataque físico estándar (ctCostPhysicalAttack); es una
// aproximación deliberada, ya que el costo real de la próxima acción de un aliado depende
// de una elección que el jugador todavía no ha hecho.
func previewUpcomingTurns(ct *ctState, actors []initiativeActor, count int) []string {
	snapshot := ct.clone()
	names := make([]string, 0, count)
	for i := 0; i < count; i++ {
		actor := advanceToNextActor(snapshot, actors)
		names = append(names, actor.combatant().Name())
		snapshot.spend(actor.combatant(), ctCostPhysicalAttack)
	}
	return names
}

// printUpcomingTurns muestra la fila de próximos turnos calculada por previewUpcomingTurns.
func printUpcomingTurns(names []string) {
	fmt.Print("🎲 Próximos turnos: ")
	fmt.Println(strings.Join(names, " → "))
}

// maxEncounterSize limita cuántos enemigos puede haber a la vez en una oleada, para que
// un enemigo con el movimiento de Invocar (Bloque 8) no la haga crecer sin límite.
const maxEncounterSize = 5

// StartCombat ejecuta el combate entre el party y uno o varios enemigos (oleada, o un
// único jefe) con el motor CTB (Charge Time Battle, Bloque C, Semana 8). Retorna true si
// el party derrota a todos los enemigos.
func StartCombat(party *models.Party, enemies []*models.Enemy) bool {
	return startCombat(party, enemies, false)
}

// StartAmbushCombat es como StartCombat, pero los enemigos llegan con su contador CT ya
// listo (Bloque C, Semana 8): actúan antes que el party sin esperar ningún tick. Antes de
// CTB, la emboscada se resolvía dándole a cada enemigo un bono de Velocidad enorme (+999,
// 1 turno) para forzar que la cola de iniciativa de esa ronda los ordenara primero -- pero
// con un reloj CT continuo esa duración solo se descuenta en el turno propio de cada
// combatiente (Bloque C.6), así que un enemigo emboscador que todavía no actuó sigue
// sumando +999 de Velocidad en cada tick mientras espera su turno, y su CT se dispara sin
// límite. Adelantar el CT directamente logra el mismo efecto narrativo (golpean antes de
// que el party reaccione) sin dejar ningún modificador de Velocidad rezagado.
func StartAmbushCombat(party *models.Party, enemies []*models.Enemy) bool {
	return startCombat(party, enemies, true)
}

func startCombat(party *models.Party, enemies []*models.Enemy, ambush bool) bool {
	fmt.Println("\n=======================================================")
	if len(enemies) == 1 {
		fmt.Println("⚔️  ¡UN ENEMIGO APARECE!  ⚔️")
	} else {
		fmt.Printf("⚔️  ¡UNA OLEADA DE %d ENEMIGOS APARECE!  ⚔️\n", len(enemies))
	}
	for _, e := range enemies {
		fmt.Printf("¡Se enfrentan a: %s!\n", enemyEncounterLine(e, party.Bestiary()))
	}
	fmt.Println("=======================================================")

	applyPendingBuffs(party)

	fmt.Println("\n--- ESTADO INICIAL ---")
	printPartyGroup(party)
	printEnemyGroup(enemies)
	fmt.Println("-------------------------------------------------------")

	// Los límites de uso de los disparadores de combate son "por combate" (Bloque 6):
	// se reinician aquí para que no se agoten permanentemente tras la primera pelea.
	for _, m := range party.Members() {
		m.ResetTriggerUses()
	}

	// Ya no hay rondas (Bloque C.7): actionCount cuenta acciones ejecutadas (una por cada
	// turno de aliado o enemigo resuelto), no vueltas completas de la cola de iniciativa.
	actionCount := 0
	ct := newCTState()
	if ambush {
		for _, e := range enemies {
			ct.values[e] = ctThreshold
		}
	}

	// CONCURRENCIA EJEMPLO (Bloque 12 / Semana 7): patrón productor/consumidor por canal.
	// StartCombat es el productor -- publica un CombatEvent por cada acción relevante del
	// turno sin bloquearse en cómo se procesa -- y CombatLogger arranca su propia goroutine
	// consumidora que los acumula en orden (ver game/combat_log.go). El defer usa una función
	// literal para que el cierre y el resumen final corran sin importar por cuál de los tres
	// finales de esta función se salga (huida, victoria o derrota).
	logger := NewCombatLogger()
	defer func() {
		logger.Close()
		fmt.Print(buildCombatSummary(actionCount, party.Members(), logger.History()))
	}()

	for !party.IsWiped() && anyAlive(enemies) {
		actors := combatActors(party, enemies)
		actor := advanceToNextActor(ct, actors)
		c := actor.combatant()

		printUpcomingTurns(previewUpcomingTurns(ct, actors, c, 8))

		// El aturdimiento se captura ANTES de reducir la duración, para que un Stun
		// aplicado en un turno anterior sí bloquee esta acción (y quede expirado para el
		// próximo turno propio). La duración de los efectos de estado se sigue
		// descontando en el turno propio de cada combatiente (Bloque C.6): un personaje
		// veloz gasta sus buffs/DoT en menos tiempo real, pero le duran los mismos
		// turnos suyos.
		stunned := c.HasStatus(models.StatusStun)
		for _, msg := range c.TickStatusEffects() {
			fmt.Println(" ", msg)
		}

		// La comprobación de victoria/derrota (más abajo) corre incondicionalmente al
		// final de cada iteración, sin importar por cuál rama se pasó -- antes un
		// combatiente que caía por un efecto de estado hacía `continue` y se saltaba esa
		// comprobación, así que rematar al último enemigo con un DoT terminaba el
		// combate sin victoria, oro, XP ni botín (el `for` de arriba simplemente dejaba
		// de cumplirse).
		switch {
		case !c.IsAlive():
			fmt.Printf(" 💀 ¡%s cae por un efecto de estado antes de poder actuar!\n", c.Name())

		case stunned:
			fmt.Printf("😵 ¡%s está aturdido y no puede actuar este turno!\n", c.Name())
			// Un turno aturdido igual consume un ciclo completo de CT (costo de una
			// acción estándar): si no se descontara nada, el mismo combatiente
			// quedaría listo de inmediato en el siguiente tick y monopolizaría la cola
			// hasta que el Stun expire.
			ct.spend(c, ctCostPhysicalAttack)

		case actor.ally != nil:
			// Estado completo del party y los enemigos justo antes de que el jugador
			// decida (Bloque B, Semana 8: el marcador [CAÍDO] debe ser visible en cuanto
			// alguien cae) -- con CTB ya no hay "ronda" que marque cuándo reimprimirlo,
			// así que se muestra antes de cada turno de aliado, el momento en que de
			// verdad hace falta para elegir objetivo y acción.
			printPartyGroup(party)
			printEnemyGroup(enemies)
			fled, cost := runAllyTurn(actor.ally, party, enemies, actionCount+1, logger)
			if fled {
				logger.Log(actionCount+1, actor.ally.Name(), "Huye del combate junto al resto del party")
				fmt.Println("\n🏃💨 ¡El party logra huir del combate!")
				return false
			}
			ct.spend(c, cost)
			actionCount++

		default:
			target := selectEnemyTarget(party)
			if target != nil {
				summoned, cost := enemyTurn(actor.enemy, target, enemies, actionCount+1, logger)
				if summoned != nil {
					enemies = append(enemies, summoned)
				}
				ct.spend(c, cost)
				actionCount++
			}
		}

		if !anyAlive(enemies) {
			logger.Log(actionCount, "Sistema", "El party derrota a todos los enemigos")
			reportVictory(party, enemies)
			return true
		}
		if party.IsWiped() {
			logger.Log(actionCount, "Sistema", "Todo el party cae en combate")
			fmt.Println("\n💀 ¡TODO EL PARTY HA CAÍDO EN COMBATE!")
			return false
		}
	}

	return false
}

// applyPendingBuffs concede al iniciar el combate los bonos persistentes acumulados durante
// la exploración (Bloque 11: Sigilo por el resultado "Nada", Buen Presagio por comprar en la
// tienda o al mercader) a todos los miembros vivos del party, y vacía la cola de Party — son
// de un solo uso, no se acumulan de combate en combate.
func applyPendingBuffs(party *models.Party) {
	buffs := party.ConsumePendingBuffs()
	for _, buff := range buffs {
		fmt.Printf("\n✨ ¡Bono persistente activo! El party recibe [%s].\n", buff.Name())
		for _, m := range party.AliveMembers() {
			m.AddStatusEffect(buff)
		}
	}
}

// consumeSigilo revisa si el atacante trae el bono "Sigilo" (StatusFirstStrikeBonus, Bloque
// 11): de ser así, lo retira (es de un solo uso) y duplica el poder de ataque ya calculado
// antes de pasarlo a ApplyDamage.
func consumeSigilo(attacker *models.Character, power int) int {
	if !attacker.HasStatus(models.StatusFirstStrikeBonus) {
		return power
	}
	attacker.RemoveStatusEffectsOfKind(models.StatusFirstStrikeBonus)
	fmt.Println(" 🥷 ¡Sigilo! El golpe sorpresa duplica el daño.")
	return power * 2
}

// enemyEncounterLine arma la línea que anuncia a un enemigo al iniciar el combate (Bloque
// A, Semana 8): si el party ya lo tiene registrado en el Bestiario (lo inspeccionó antes),
// se le regala su ficha completa -- ya se la ganó, no hace falta volver a Inspeccionar. Si
// no, solo se revelan nombre y elemento; el resto queda como incógnita hasta Inspeccionar
// (la barra de Vida se sigue mostrando aparte, en printEnemyGroup/PrintCombatStatus).
func enemyEncounterLine(e *models.Enemy, bestiary *models.Bestiary) string {
	if bestiary != nil && bestiary.IsKnown(e.Name()) {
		return e.StatusString()
	}
	return fmt.Sprintf("%s [%s] | ATK Fís: ??? | ATK Mág: ??? | DEF Fís: ??? | DEF Mág: ??? | VEL: ???",
		e.Name(), e.Element())
}

// printPartyGroup muestra el estado de todos los miembros del party, vivos o caídos (Bloque
// B, Semana 8): antes filtraba a solo los vivos, así que un aliado caído desaparecía de la
// barra de estado sin dejar rastro -- PrintCombatStatus ya marca [CAÍDO] a quien esté a 0 HP.
func printPartyGroup(party *models.Party) {
	for _, m := range party.Members() {
		models.PrintCombatStatus(m)
	}
}

// printEnemyGroup muestra el estado de todos los enemigos vivos del encuentro
func printEnemyGroup(enemies []*models.Enemy) {
	for _, e := range enemies {
		if e.IsAlive() {
			models.PrintCombatStatus(e)
		}
	}
}

func aliveEnemies(enemies []*models.Enemy) []*models.Enemy {
	alive := make([]*models.Enemy, 0, len(enemies))
	for _, e := range enemies {
		if e.IsAlive() {
			alive = append(alive, e)
		}
	}
	return alive
}

func anyAlive(enemies []*models.Enemy) bool {
	return len(aliveEnemies(enemies)) > 0
}

// selectTarget elige el objetivo enemigo de un ataque: si solo queda un enemigo vivo lo
// retorna directo; si hay varios, pregunta.
func selectTarget(enemies []*models.Enemy) *models.Enemy {
	alive := aliveEnemies(enemies)
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	fmt.Println("\n--- ELIGE OBJETIVO ---")
	for idx, e := range alive {
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", idx+1, e.Name(), e.HP(), e.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(alive) {
		return nil
	}
	return alive[choice-1]
}

// selectFallenAllyTarget pide elegir a un aliado CAÍDO como objetivo (Bloque B, Semana 8):
// lo opuesto de selectAllyTarget, para un ítem o hechizo de resurrección. Si solo hay uno
// caído, lo retorna directo sin preguntar; si no hay ninguno, retorna nil.
func selectFallenAllyTarget(party *models.Party) *models.Character {
	fallen := make([]*models.Character, 0)
	for _, m := range party.Members() {
		if !m.IsAlive() {
			fallen = append(fallen, m)
		}
	}
	if len(fallen) == 0 {
		return nil
	}
	if len(fallen) == 1 {
		return fallen[0]
	}

	fmt.Println("\n--- ELIGE ALIADO CAÍDO A REVIVIR ---")
	for idx, m := range fallen {
		fmt.Printf(" [%d] %s (%s, Nivel %d)\n", idx+1, m.Name(), m.Class(), m.Level())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(fallen) {
		return nil
	}
	return fallen[choice-1]
}

// checkAllyFall imprime un mensaje explícito la primera vez que un aliado llega a 0 HP en
// combate (Bloque B, Semana 8): antes desaparecía en silencio de la cola de iniciativa sin
// ningún aviso. defender puede ser el aliado o el enemigo que acaba de golpear -- solo un
// *models.Character caído dispara el mensaje.
func checkAllyFall(defender models.Combatant) {
	ally, ok := defender.(*models.Character)
	if !ok || ally.IsAlive() {
		return
	}
	fmt.Printf("\n💀 ¡%s ha caído en combate!\n", ally.Name())
}

// selectAllyTarget pide elegir a un aliado vivo como objetivo (por ejemplo, sobre quién
// usar un consumible). Si solo queda uno con vida, lo retorna directo sin preguntar.
func selectAllyTarget(party *models.Party) *models.Character {
	alive := party.AliveMembers()
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	fmt.Println("\n--- ELIGE ALIADO OBJETIVO ---")
	for idx, m := range alive {
		fmt.Printf(" [%d] %s (HP: %d/%d)\n", idx+1, m.Name(), m.HP(), m.MaxHP())
	}
	fmt.Print("Selecciona el número de objetivo: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(alive) {
		return nil
	}
	return alive[choice-1]
}

// selectEnemyTarget elige a qué miembro del party ataca un enemigo: aleatorio ponderado,
// prefiriendo (sin ser 100% determinista) rematar a quien tenga menos HP porcentual.
func selectEnemyTarget(party *models.Party) *models.Character {
	alive := party.AliveMembers()
	if len(alive) == 0 {
		return nil
	}
	if len(alive) == 1 {
		return alive[0]
	}

	weights := make([]int, len(alive))
	total := 0
	for i, m := range alive {
		hpPercent := (m.HP() * 100) / m.MaxHP()
		weight := 110 - hpPercent // cuanto más bajo el HP%, más peso; mínimo 10
		if weight < 10 {
			weight = 10
		}
		weights[i] = weight
		total += weight
	}

	roll := rand.Intn(total)
	cumulative := 0
	for i, w := range weights {
		cumulative += w
		if roll < cumulative {
			return alive[i]
		}
	}
	return alive[len(alive)-1] // fallback de seguridad, no debería alcanzarse
}

// checkBossPhase revisa si el jefe cruzó el umbral de HP de alguna de sus fases (Bloque 9,
// ver models.Enemy.AdvancePhase) y anuncia cada una que se dispare. Se llama en los mismos
// puntos donde antes vivía la vieja checkBossEnrage de umbral único.
func checkBossPhase(enemy *models.Enemy) {
	if !enemy.IsBoss() || !enemy.IsAlive() {
		return
	}
	for _, msg := range enemy.AdvancePhase() {
		fmt.Printf("\n%s\n", msg)
	}
}

// printTriggerMessages imprime, con la misma sangría que el resto del log de combate, los
// mensajes devueltos por Character.FireTriggers (Bloque 6).
func printTriggerMessages(messages []string) {
	for _, msg := range messages {
		fmt.Println(" ", msg)
	}
}

// buildCombatSummary arma el resumen de combate mostrado al terminar (Bloque 13): turnos
// totales, daño infligido y recibido por cada miembro del party, y el mejor golpe del
// combate. Se alimenta enteramente del historial ya acumulado por el CombatLogger (Bloque
// 12) -- no vuelve a tocar el motor de combate, solo suma los eventos de daño que
// executePhysicalAttack, executeSpellAttack y enemyTurn ya registraron con LogDamage.
// totalActions ya no cuenta rondas (Bloque C.7): con CTB no existen, así que cuenta
// acciones individuales ejecutadas por cualquier combatiente.
func buildCombatSummary(totalActions int, members []*models.Character, history []CombatEvent) string {
	dealt := make(map[string]int, len(members))
	received := make(map[string]int, len(members))
	bestActor, bestTarget, bestDamage := "", "", 0

	for _, evt := range history {
		if evt.Damage <= 0 {
			continue
		}
		if evt.DealtByAlly {
			dealt[evt.Actor] += evt.Damage
		} else {
			received[evt.Target] += evt.Damage
		}
		if evt.Damage > bestDamage {
			bestDamage = evt.Damage
			bestActor = evt.Actor
			bestTarget = evt.Target
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\n📋 --- RESUMEN DE COMBATE (%d acción(es)) ---\n", totalActions)
	for _, m := range members {
		fmt.Fprintf(&b, " - %-12s | 💥 Daño infligido: %-4d | 🩹 Daño recibido: %d\n", m.Name(), dealt[m.Name()], received[m.Name()])
	}
	if bestDamage > 0 {
		fmt.Fprintf(&b, "🏆 Mejor golpe: %s → %s por %d de daño\n", bestActor, bestTarget, bestDamage)
	}
	return b.String()
}

// fireEnemyDefeatedTriggers dispara OnEnemyDefeated sobre el aliado que acaba de rematar a
// target, si en efecto ya no tiene Vida. Se llama justo después de cada checkBossPhase
// (Bloque 6), en los mismos puntos donde el motor ya sabe si el golpe fue letal.
func fireEnemyDefeatedTriggers(attacker *models.Character, target *models.Enemy, turn int) {
	if target.IsAlive() {
		return
	}
	printTriggerMessages(attacker.FireTriggers(models.OnEnemyDefeated, &models.TriggerContext{Owner: attacker, Rival: target, Turn: turn}))
}

// fireDamageTakenTriggers dispara OnDamageTaken y, si el aliado sigue con vida, también
// OnLowHP sobre quien acaba de recibir daño de un enemigo. Los disparadores viven solo en
// Character (Bloque 6): los enemigos aún no tienen su propio kit, así que si el defensor no
// es un aliado del party simplemente no hay nada que disparar. kind (MoveKindPhysical o
// MoveKindMagic) viaja en el contexto para que talentos-truco como "Contraataque" (Bloque 7)
// puedan reaccionar solo a un tipo de golpe.
func fireDamageTakenTriggers(defender models.Combatant, rival models.Combatant, damage int, kind string, turn int) {
	ally, ok := defender.(*models.Character)
	if !ok {
		return
	}
	ctx := &models.TriggerContext{Owner: ally, Rival: rival, Damage: damage, Kind: kind, Turn: turn}
	printTriggerMessages(ally.FireTriggers(models.OnDamageTaken, ctx))
	if ally.IsAlive() {
		printTriggerMessages(ally.FireTriggers(models.OnLowHP, ctx))
	}
}

// reportVictory reparte el oro y la XP de todos los enemigos derrotados en la oleada
// entre el party. El oro va completo al fondo común; la XP se reparte en partes iguales
// entre los miembros y luego se multiplica por el bono de party pequeño (Decisiones de
// diseño, Bloque 3): un party de 4 divide el mismo botín entre más personajes y no recibe
// bono, mientras que ir solo concentra todo el riesgo en un único personaje y lo compensa
// con hasta +50% de esa XP ya repartida.
func reportVictory(party *models.Party, enemies []*models.Enemy) {
	fmt.Println("\n=======================================================")
	fmt.Println("🎉 ¡VICTORIA! El party ha derrotado a todos los enemigos.")

	totalGold, totalXP := 0, 0
	for _, e := range enemies {
		fmt.Printf(" - %s: +%d Oro | +%d XP\n", e.Name(), e.GoldReward(), e.XPReward())
		totalGold += e.GoldReward()
		totalXP += e.XPReward()
	}

	// Botín (Bloque 8): cada enemigo derrotado tira su propia tabla de objetos,
	// independiente del Oro y la XP ya sumados arriba. Los jefes sueltan sus grimorios aquí
	// mismo (ver models.BossRoster). Resuelto en paralelo por enemigo y protegido con Mutex
	// (Bloque 12, ver resolveWaveLootParallel más abajo).
	resolveWaveLootParallel(party, enemies)

	members := party.Members()
	// Un personaje caído no recibe XP y no cuenta como divisor del reparto (Bloque B,
	// Semana 8): antes cobraba igual que quien sí siguió peleando.
	aliveMembers := party.AliveMembers()

	// Talento "Botín Afortunado" (Bloque 7): cada miembro que lo tenga suma su % al bono de
	// Oro crudo de la oleada, antes de sumarlo al fondo común del party.
	goldBonusPercent := 0
	for _, m := range members {
		goldBonusPercent += m.GoldBonusPercent()
	}
	if goldBonusPercent > 0 {
		bonusGold := (totalGold * goldBonusPercent) / 100
		totalGold += bonusGold
		fmt.Printf("🍀 ¡Botín Afortunado! +%d Oro extra (+%d%% acumulado del party)\n", bonusGold, goldBonusPercent)
	}

	bonusMultiplier := party.XPBonusMultiplier()
	xpPerMember := 0
	if len(aliveMembers) > 0 {
		xpPerMember = int(float64(totalXP) / float64(len(aliveMembers)) * bonusMultiplier)
	}

	fmt.Printf("💰 Recompensa total: +%d Oro al fondo del party\n", totalGold)
	fmt.Printf("⭐ +%d XP por miembro (bono x%.2f por tamaño de party)\n", xpPerMember, bonusMultiplier)

	questMessages := make([]string, 0)
	for _, e := range enemies {
		for _, member := range members {
			questMessages = append(questMessages, member.UpdateQuestsOnKill(e.Name())...)
		}
	}
	for _, msg := range questMessages {
		fmt.Println(msg)
	}
	fmt.Println("=======================================================")

	party.AddGold(totalGold)

	for _, member := range aliveMembers {
		leveledUp := member.GainXP(xpPerMember)
		if leveledUp {
			fmt.Printf("🌟 ¡%s alcanzó el NIVEL %d!\n", member.Name(), member.Level())
			fmt.Println("✨ Su Vida y Maná máximos han aumentado.")
		}
		// Una victoria grande puede otorgar varios niveles de una vez (GainXP no se
		// detiene en el primero), así que se piden todos los talentos pendientes.
		for member.PendingTalentPoints() > 0 {
			PromptTalentChoice(member)
		}
	}
}

// resolveWaveLootParallel tira el botín de cada enemigo derrotado de la oleada en su propia
// goroutine y lo añade a la mochila del party (CONCURRENCIA EJEMPLO, Bloque 12 / Semana 7).
// Tirar la tabla de botín de un enemigo (Enemy.RollLoot) solo lee su propio estado, así que
// resolver toda la oleada en paralelo es seguro -- el peligro está al juntar los resultados:
// party.bag es un slice compartido por todas las goroutines de esta función. sync.WaitGroup
// espera a que todas terminen antes de que reportVictory continúe; sync.Mutex protege cada
// llamada a party.AddToBag. Sin el Mutex, dos goroutines podrían hacer append() al mismo
// tiempo sobre el mismo slice subyacente y corromper la mochila del party -- una condición de
// carrera real y reproducible, detectable con `go test -race ./...` o compilando el binario
// con `go build -race`.
func resolveWaveLootParallel(party *models.Party, enemies []*models.Enemy) {
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, e := range enemies {
		wg.Add(1)
		go func(enemy *models.Enemy) {
			defer wg.Done()
			items := enemy.RollLoot()
			if len(items) == 0 {
				return
			}

			mu.Lock()
			defer mu.Unlock()
			for _, item := range items {
				party.AddToBag(item)
				fmt.Printf(" 🎁 ¡%s dejó caer [%s]! Se añadió a la mochila del party.\n", enemy.Name(), item.Name())
			}
		}(e)
	}

	wg.Wait()
}

// runAllyTurn muestra el menú de acción del personaje al que le toca actuar y ejecuta la
// elección. Si el jugador cancela un submenú, se vuelve a mostrar el menú principal del
// mismo personaje — el turno no avanza hasta que se ejecute una acción real. Retorna
// (fled, cost): fled es true si el party logró huir (lo que termina el combate para todos
// de inmediato); cost es el CT (Bloque C.4, Semana 8) que la acción ejecutada le descuenta
// al personaje -- StartCombat lo resta de su contador CT tras el retorno. logger recibe un
// evento por cada acción ejecutada con éxito (Bloque 12, ver game/combat_log.go).
func runAllyTurn(ally *models.Character, party *models.Party, enemies []*models.Enemy, turn int, logger *CombatLogger) (fled bool, cost int) {
	printTriggerMessages(ally.FireTriggers(models.OnTurnStart, &models.TriggerContext{Owner: ally, Turn: turn}))

	for {
		fmt.Printf("\n👤 --- Turno de %s (%s, Nivel %d) ---\n", ally.Name(), ally.Class(), ally.Level())
		models.PrintCombatStatus(ally)
		fmt.Printf("🦵 Maná: %d/%d | 💰 Oro del party: %d\n", ally.MP(), ally.MaxMP(), party.Gold())
		fmt.Printf("1. ⚔️  Atacar con Arma (Costo: %d CT)\n", ctCostPhysicalAttack)
		fmt.Println("2. 🔮 Lanzar Hechizo (Costo: según hechizo)")
		fmt.Printf("3. 🧪 Usar Consumible de la Mochila del Party (Costo: %d CT)\n", ctCostConsumable)
		fmt.Printf("4. 🗡️  Cambiar Arma Equipada (Costo: %d CT)\n", ctCostSwapEquipment)
		fmt.Printf("5. 🛡️  Cambiar Armadura Equipada (Costo: %d CT)\n", ctCostSwapEquipment)
		fmt.Printf("6. 🏃 Huir del Combate, todo el party (Costo si falla: %d CT)\n", ctCostFleeFailed)
		if ally.CanInspect() {
			fmt.Printf("7. 🔍 Inspeccionar Enemigo, exclusivo de tu clase (Costo: %d CT)\n", ctCostInspect)
		}
		fmt.Println("-------------------------------------------------------")
		fmt.Print("¿Qué acción deseas tomar?: ")

		// RETO OPCIONAL (no implementado, Bloque 12 / Semana 7): temporizador de turno que
		// fuerce la huida si el jugador no elige a tiempo. Este fmt.Scan no se puede envolver
		// directo en un select + time.After porque Scan bloquea de forma síncrona; haría
		// falta moverlo a su propia goroutine que publique la respuesta por un chan int, y
		// recién ahí elegir con:
		//
		//   select {
		//   case choice := <-inputCh:
		//       // el jugador respondió a tiempo
		//   case <-time.After(30 * time.Second):
		//       // se acabó el tiempo: forzar la huida (mismo camino que el case 6 de abajo)
		//   }
		//
		// El detalle delicado a resolver: si el jugador finalmente escribe algo tarde, esa
		// entrada de todos modos llega a stdin, y hay que decidir si se descarta o se
		// reencola -- si no, el siguiente fmt.Scan del turno que sigue leería por error la
		// respuesta tardía de este.
		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil {
			choice = 1 // Por defecto atacar si ingresa algo inválido
		}

		var executed bool
		switch choice {
		case 1:
			executed = executePhysicalAttack(ally, enemies, turn, logger)
			if executed {
				logger.Log(turn, ally.Name(), "Ataca cuerpo a cuerpo con su arma equipada")
				cost = ctCostPhysicalAttack
			}
		case 2:
			executed, cost = executeSpellAttack(ally, party, enemies, turn, logger)
			if executed {
				logger.Log(turn, ally.Name(), "Lanza un hechizo")
			}
		case 3:
			used, fledNow := executeUseItem(party)
			if fledNow {
				return true, 0
			}
			executed = used
			if executed {
				logger.Log(turn, ally.Name(), "Usa un consumible de la mochila del party")
				cost = ctCostConsumable
			}
		case 4:
			executed = executeSwapWeapon(ally, party)
			if executed {
				logger.Log(turn, ally.Name(), "Cambia de arma equipada")
				cost = ctCostSwapEquipment
			}
		case 5:
			executed = executeSwapArmor(ally, party)
			if executed {
				logger.Log(turn, ally.Name(), "Cambia de armadura equipada")
				cost = ctCostSwapEquipment
			}
		case 6:
			// Huir — probabilidad base 40%, mejorable con el talento "Pies Ligeros" de
			// quien intenta la fuga.
			fleeChance := math.Min(0.40+float64(ally.FleetFootedPercent())/100.0, 0.95)
			if rand.Float64() < fleeChance {
				fmt.Println("🏃💨 ¡Lograste abrir un camino para huir!")
				return true, 0
			}
			fmt.Println("❌ ¡Intentaste huir pero el enemigo les bloqueó el paso!")
			executed = true
			cost = ctCostFleeFailed
		case 7:
			if ally.CanInspect() {
				executed = executeInspect(enemies, party.Bestiary())
				if executed {
					logger.Log(turn, ally.Name(), "Inspecciona a un enemigo")
					cost = ctCostInspect
				}
			}
			// Clase sin acceso a Inspeccionar: opción inválida, no consume el turno.
		}

		if executed {
			return false, cost
		}
		// Elección inválida o submenú cancelado: se repite el turno del mismo personaje.
	}
}

// executePhysicalAttack ejecuta el ataque físico de un aliado usando ApplyDamage polimórfico
func executePhysicalAttack(attacker *models.Character, enemies []*models.Enemy, turn int, logger *CombatLogger) bool {
	target := selectTarget(enemies)
	if target == nil {
		return false
	}

	weapon := attacker.Weapon()
	weaponElement := models.ElementNone
	if weapon != nil {
		weaponElement = weapon.Element()
	}

	// Factor de variabilidad aleatoria (+- 15%)
	variance := 0.85 + (rand.Float64() * 0.30)
	attackPower := int(float64(attacker.EffectivePhysicalAttack()) * variance)
	attackPower = consumeSigilo(attacker, attackPower)

	// ApplyDamage es una función polimórfica: recibe Combatant, no *Enemy (Semana 6).
	// Un ataque con arma siempre es daño Físico, así que golpea la Defensa Física.
	finalDamage, elemMsg := models.ApplyDamage(weaponElement, attackPower, target, models.MoveKindPhysical)

	fmt.Printf("\n⚔️ %s ataca a %s causando %d puntos de daño físico.\n", attacker.Name(), target.Name(), finalDamage)
	if elemMsg != "" {
		fmt.Println("  ", elemMsg)
	}
	logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Ataque físico")

	printTriggerMessages(attacker.FireTriggers(models.OnPhysicalHit, &models.TriggerContext{Owner: attacker, Rival: target, Damage: finalDamage, Turn: turn}))

	// Efectos Especiales del Arma
	if weapon != nil && weapon.HasEffect() {
		applyWeaponEffect(attacker, target, weapon, finalDamage)
	}

	// Talento "Sed de Sangre": robavida permanente, independiente y acumulable
	// con el Lifesteal de arma.
	if bloodthirst := attacker.BloodthirstPercent(); bloodthirst > 0 {
		healAmount := (finalDamage * bloodthirst) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Sed de Sangre! %s robó %d de vida adicional.\n", attacker.Name(), healAmount)
		}
	}

	checkBossPhase(target)
	fireEnemyDefeatedTriggers(attacker, target, turn)

	return true
}

// applyWeaponEffect aplica debuffs temporales, lifesteal o drain MP según el tipo de arma
func applyWeaponEffect(attacker *models.Character, enemy *models.Enemy, weapon *models.Item, damageDealt int) {
	switch weapon.EffectType() {
	case models.EffectDebuffDefense:
		enemy.AddStatusEffect(models.NewStatusEffect("Fractura", models.StatusDebuffPhysicalDefense, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" 🛡️ ¡Efecto de [%s]! %s sufre [Fractura] (-%d Defensa Física durante 3 turnos).\n",
			weapon.Name(), enemy.Name(), weapon.EffectValue())

	case models.EffectDebuffAttack:
		enemy.AddStatusEffect(models.NewStatusEffect("Debilidad", models.StatusDebuffPhysicalAttack, models.ElementNone, weapon.EffectValue(), 3))
		fmt.Printf(" ⚔️ ¡Efecto de [%s]! %s sufre [Debilidad] (-%d Ataque Físico durante 3 turnos).\n",
			weapon.Name(), enemy.Name(), weapon.EffectValue())

	case models.EffectLifesteal:
		healAmount := (damageDealt * weapon.EffectValue()) / 100
		if healAmount > 0 {
			attacker.Heal(healAmount)
			fmt.Printf(" 🩸 ¡Efecto Vampírico de [%s]! %s robó %d de vida.\n", weapon.Name(), attacker.Name(), healAmount)
		}

	case models.EffectDrainMP:
		attacker.RestoreMP(weapon.EffectValue())
		fmt.Printf(" 🌀 ¡Efecto Drenador de [%s]! %s recuperó %d puntos de Maná.\n", weapon.Name(), attacker.Name(), weapon.EffectValue())
	}
}

// spellActionCost mapea el tipo de un hechizo al costo de CT que le cuesta lanzarlo
// (Bloque C.4, Semana 8): soporte (curación, buff, Pacto Oscuro, Resurrección) cuesta
// menos que ofensivo (daño, debuff, DoT, drenaje), y los hechizos de riesgo (Risky*,
// Gamble) son los más caros de todos -- coherente con que también son los más
// devastadores.
func spellActionCost(spellType models.SpellType) int {
	switch spellType {
	case models.SpellHeal, models.SpellBuff, models.SpellHPToMP, models.SpellRevive:
		return ctCostSupportSpell
	case models.SpellRiskyPhysical, models.SpellRiskyMagic, models.SpellGamble:
		return ctCostRiskySpell
	default: // SpellDamage, SpellDebuff, SpellDoT, SpellDrain
		return ctCostDamageSpell
	}
}

// executeSpellAttack permite seleccionar y lanzar un hechizo. Recibe el party porque los
// hechizos de Curación y de Buff se lanzan sobre un ALIADO elegido, no forzosamente sobre
// quien los lanza: el Mago Blanco existe para curar a sus compañeros, no a sí mismo.
// Retorna (executed, cost): cost es el CT que consume el hechizo lanzado (spellActionCost),
// 0 si el hechizo se canceló o falló antes de resolverse.
func executeSpellAttack(attacker *models.Character, party *models.Party, enemies []*models.Enemy, turn int, logger *CombatLogger) (bool, int) {
	spells := attacker.Spells()
	if len(spells) == 0 {
		fmt.Println("🚫 No conoces ningún hechizo.")
		return false, 0
	}

	fmt.Println("\n--- HECHIZOS CONOCIDOS ---")
	for idx, spell := range spells {
		fmt.Printf(" [%d] %s\n", idx+1, spell.Description())
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Elige el número de hechizo a lanzar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(spells) {
		return false, 0
	}

	selectedSpell := spells[choice-1]

	// Pacto Oscuro (HPToMP) paga con Vida, no con Maná: el resto de hechizos sí validan
	// y cobran su costo de Maná aquí (Manejo de Errores - Semana 5).
	if selectedSpell.SpellType() != models.SpellHPToMP {
		if err := attacker.SpendMP(selectedSpell.MPCost()); err != nil {
			fmt.Printf("❌ %s\n", err)
			return false, 0
		}
	}

	switch selectedSpell.SpellType() {
	case models.SpellDamage:
		targets, multiplier := spellTargets(enemies, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost()) // se cancela el hechizo, se devuelve el maná
			return false, 0
		}
		for _, target := range targets {
			attackPower := int(float64(attacker.EffectiveMagicAttack()+selectedSpell.Power()) * multiplier)
			attackPower = consumeSigilo(attacker, attackPower)

			// ApplyDamage polimórfico: el hechizo ataca al Combatant enemigo (Semana 6).
			// Un hechizo siempre es daño Mágico, así que golpea la Defensa Mágica.
			finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

			fmt.Printf("🔮 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
			if elemMsg != "" {
				fmt.Println("  ", elemMsg)
			}
			logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Hechizo de daño")
			checkBossPhase(target)
			fireEnemyDefeatedTriggers(attacker, target, turn)
		}

	case models.SpellDrain:
		targets, multiplier := spellTargets(enemies, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}
		for _, target := range targets {
			attackPower := int(float64(attacker.EffectiveMagicAttack()+selectedSpell.Power()) * multiplier)
			attackPower = consumeSigilo(attacker, attackPower)
			finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

			fmt.Printf("🩸 ¡%s lanza %s! Infliges %d puntos de daño mágico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
			if elemMsg != "" {
				fmt.Println("  ", elemMsg)
			}
			logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Hechizo de drenaje")

			healAmount := (finalDamage * selectedSpell.DrainPercent()) / 100
			if healAmount > 0 {
				attacker.Heal(healAmount)
				fmt.Printf("   🩸 ¡%s absorbe %d puntos de Vida del golpe!\n", attacker.Name(), healAmount)
			}
			checkBossPhase(target)
			fireEnemyDefeatedTriggers(attacker, target, turn)
		}

	case models.SpellHeal:
		targets, multiplier := spellAllyTargets(party, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost()) // se cancela el hechizo, se devuelve el maná
			return false, 0
		}
		for _, target := range targets {
			healAmount := int(float64(selectedSpell.Power()+attacker.EffectiveMagicAttack()) * multiplier)
			target.Heal(healAmount)
			if target == attacker {
				fmt.Printf("✨ ¡%s lanza %s y restaura %d puntos de su propia Vida!\n", attacker.Name(), selectedSpell.Name(), healAmount)
			} else {
				fmt.Printf("✨ ¡%s lanza %s sobre %s y le restaura %d puntos de Vida!\n", attacker.Name(), selectedSpell.Name(), target.Name(), healAmount)
			}
			logger.Log(turn, attacker.Name(), fmt.Sprintf("Cura a %s con %s (+%d Vida)", target.Name(), selectedSpell.Name(), healAmount))
		}

	case models.SpellBuff:
		targets, multiplier := spellAllyTargets(party, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}
		magnitude := int(float64(selectedSpell.Power()) * multiplier)
		// Talento "Llama Persistente" (Bloque 7): extiende la duración de los efectos que
		// este personaje aplica, tanto sobre sí mismo como sobre sus aliados.
		duration := selectedSpell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), selectedSpell.StatusKind(), selectedSpell.Element(), magnitude, duration))
			if target == attacker {
				fmt.Printf("💪 ¡%s lanza %s! Gana un efecto (+%d) durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), magnitude, duration)
			} else {
				fmt.Printf("💪 ¡%s lanza %s sobre %s! Gana un efecto (+%d) durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), target.Name(), magnitude, duration)
			}
			logger.Log(turn, attacker.Name(), fmt.Sprintf("Refuerza a %s con %s (+%d por %d turnos)", target.Name(), selectedSpell.Name(), magnitude, duration))
		}

	case models.SpellDebuff:
		targets, multiplier := spellTargets(enemies, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}
		magnitude := int(float64(selectedSpell.Power()) * multiplier)
		// Talento "Llama Persistente" (Bloque 7): extiende la duración de los efectos de
		// estado que este personaje inflige, propios o sobre enemigos.
		duration := selectedSpell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), selectedSpell.StatusKind(), selectedSpell.Element(), magnitude, duration))
			fmt.Printf("☠️ ¡%s lanza %s sobre %s! Sufre un efecto (-%d) durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), target.Name(), magnitude, duration)
		}

	case models.SpellDoT:
		targets, multiplier := spellTargets(enemies, selectedSpell)
		if targets == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}
		magnitude := int(float64(selectedSpell.Power()) * multiplier)
		duration := selectedSpell.Duration() + attacker.StatusDurationBonus()
		for _, target := range targets {
			target.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name(), models.StatusDamageOverTime, selectedSpell.Element(), magnitude, duration))
			fmt.Printf("🔥 ¡%s lanza %s sobre %s! Sufrirá %d de daño por turno durante %d turnos.\n", attacker.Name(), selectedSpell.Name(), target.Name(), magnitude, duration)
		}

	case models.SpellRiskyPhysical:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}

		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.EffectivePhysicalAttack()+selectedSpell.Power()) * 2 * variance)

		// ApplyDamage con MoveKindPhysical: a diferencia del resto de hechizos, este
		// golpea con Ataque Físico contra la Defensa Física del objetivo.
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindPhysical)

		fmt.Printf("🗡️ ¡%s canaliza %s! Un golpe brutal inflige %d puntos de daño físico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Hechizo físico arriesgado")

		selfDamage := (attacker.MaxHP() * selectedSpell.SelfHPPercent()) / 100
		attacker.TakeDamage(selfDamage)
		fmt.Printf("🩸 ¡El filo cobra su precio! %s se autoinflige %d de daño (%d%% de su Vida máxima).\n", attacker.Name(), selfDamage, selectedSpell.SelfHPPercent())
		checkAllyFall(attacker)

		checkBossPhase(target)
		fireEnemyDefeatedTriggers(attacker, target, turn)

	case models.SpellRiskyMagic:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}

		attackPower := attacker.EffectiveMagicAttack() + selectedSpell.Power()
		finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindMagic)

		fmt.Printf("🌀 ¡%s canaliza %s! Una descarga devastadora inflige %d puntos de daño mágico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Hechizo mágico arriesgado")

		// La Def. Mágica propia queda en 0 durante selectedSpell.Duration() turnos: la
		// magnitud es grande a propósito para garantizar el piso de 0 sin importar la
		// Defensa Mágica actual (EffectiveMagicDefense ya clampa el total a 0 por abajo).
		attacker.AddStatusEffect(models.NewStatusEffect(selectedSpell.Name()+" (Sobrecarga)", models.StatusDebuffMagicDefense, models.ElementNone, 9999, selectedSpell.Duration()))
		fmt.Printf("⚠️ ¡El poder desatado deja a %s sin Defensa Mágica durante %d turnos!\n", attacker.Name(), selectedSpell.Duration())

		checkBossPhase(target)
		fireEnemyDefeatedTriggers(attacker, target, turn)

	case models.SpellHPToMP:
		hpCost := selectedSpell.HPCost()
		if attacker.HP() <= hpCost {
			fmt.Println("❌ No tienes suficiente Vida para pagar el Pacto Oscuro.")
			return false, 0
		}
		attacker.TakeDamage(hpCost)
		mpGained := hpCost / 2
		attacker.RestoreMP(mpGained)
		fmt.Printf("💀 ¡%s invoca %s! Sacrifica %d de Vida y recupera %d de Maná.\n", attacker.Name(), selectedSpell.Name(), hpCost, mpGained)

	case models.SpellGamble:
		target := selectTarget(enemies)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			return false, 0
		}

		if rand.Intn(100) < 50 {
			attackPower := (attacker.EffectivePhysicalAttack() + selectedSpell.Power()) * 3
			finalDamage, elemMsg := models.ApplyDamage(selectedSpell.Element(), attackPower, target, models.MoveKindPhysical)
			fmt.Printf("🎲 ¡%s apuesta todo con %s... y ACIERTA! Un golpe triple inflige %d puntos de daño físico a %s.\n", attacker.Name(), selectedSpell.Name(), finalDamage, target.Name())
			if elemMsg != "" {
				fmt.Println("  ", elemMsg)
			}
			logger.LogDamage(turn, attacker.Name(), target.Name(), finalDamage, true, "Hechizo de apuesta")
			checkBossPhase(target)
			fireEnemyDefeatedTriggers(attacker, target, turn)
		} else {
			fmt.Printf("🎲 ¡%s apuesta todo con %s... y FALLA POR COMPLETO! No ocurre nada.\n", attacker.Name(), selectedSpell.Name())
		}

	case models.SpellRevive:
		target := selectFallenAllyTarget(party)
		if target == nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			fmt.Println("🚫 No hay ningún aliado caído a quien revivir.")
			return false, 0
		}
		if err := target.Revive(selectedSpell.Power()); err != nil {
			attacker.RestoreMP(selectedSpell.MPCost())
			fmt.Printf("❌ %s\n", err)
			return false, 0
		}
		fmt.Printf("🕊️ ¡%s invoca %s! %s vuelve a levantarse con %d%% de su Vida máxima.\n", attacker.Name(), selectedSpell.Name(), target.Name(), selectedSpell.Power())
		logger.Log(turn, attacker.Name(), fmt.Sprintf("Revive a %s con %s (%d%% Vida)", target.Name(), selectedSpell.Name(), selectedSpell.Power()))
	}

	printTriggerMessages(attacker.FireTriggers(models.OnSpellCast, &models.TriggerContext{Owner: attacker, Turn: turn}))

	return true, spellActionCost(selectedSpell.SpellType())
}

// spellTargets resuelve a quién golpea un hechizo dirigido a enemigos (Bloque 5): si tiene
// el flag de Área golpea a todos los enemigos vivos a ~60% de potencia sin preguntar; si
// no, pide elegir un único objetivo a potencia completa (multiplicador 1.0). Retorna nil
// si no queda ningún objetivo válido (el llamador debe devolver el Maná gastado).
func spellTargets(enemies []*models.Enemy, spell models.Spell) ([]*models.Enemy, float64) {
	if spell.TargetsAll() {
		targets := aliveEnemies(enemies)
		if len(targets) == 0 {
			return nil, 0
		}
		return targets, 0.6
	}

	target := selectTarget(enemies)
	if target == nil {
		return nil, 0
	}
	return []*models.Enemy{target}, 1.0
}

// spellAllyTargets es el equivalente de spellTargets para los hechizos que se lanzan sobre
// el propio party (Curación y Buff): si el hechizo tiene el flag de Área alcanza a todos los
// aliados vivos a ~60% de potencia sin preguntar; si no, pide elegir a un aliado concreto a
// potencia completa. Retorna nil si no queda objetivo válido o si el jugador cancela, y en
// ese caso el llamador debe devolver el Maná gastado.
func spellAllyTargets(party *models.Party, spell models.Spell) ([]*models.Character, float64) {
	if spell.TargetsAll() {
		targets := party.AliveMembers()
		if len(targets) == 0 {
			return nil, 0
		}
		return targets, 0.6
	}

	target := selectAllyTarget(party)
	if target == nil {
		return nil, 0
	}
	return []*models.Character{target}, 1.0
}

// executeInspect es la habilidad exclusiva de Mago Blanco y Paladín (Bloque 5): consume el
// turno y revela toda la información táctica del enemigo elegido -- elemento, debilidades
// elementales, moveset completo y estadísticas -- como recompensa a quien estudia el juego,
// no como castigo a quien no lo hace.
func executeInspect(enemies []*models.Enemy, bestiary *models.Bestiary) bool {
	target := selectTarget(enemies)
	if target == nil {
		return false
	}

	fmt.Printf("\n🔍 --- INSPECCIÓN: %s ---\n", target.Name())
	if bestiary.Record(target) {
		fmt.Println("📖 ¡Nueva ficha añadida al Bestiario!")
	} else {
		fmt.Println("📖 Ya tenías registrada la ficha de este enemigo en el Bestiario -- no hay nada nuevo que aprender.")
	}
	fmt.Printf("Elemento: %s\n", target.Element())

	weaknesses := models.GetWeaknesses(target.Element())
	if len(weaknesses) > 0 {
		fmt.Printf("Débil contra: %v\n", weaknesses)
	} else {
		fmt.Println("Débil contra: ningún elemento detectado")
	}

	fmt.Printf("Vida: %d/%d\n", target.HP(), target.MaxHP())
	fmt.Printf("Ataque Físico: %d | Ataque Mágico: %d\n", target.PhysicalAttack(), target.MagicAttack())
	fmt.Printf("Defensa Física: %d | Defensa Mágica: %d\n", target.PhysicalDefense(), target.MagicDefense())
	fmt.Printf("Velocidad: %d\n", target.Speed())

	fmt.Println("Moveset completo:")
	for _, move := range target.Moves() {
		fmt.Printf(" - %s (%s)", move.Name(), move.Kind())
		if move.Element() != models.ElementNone {
			fmt.Printf(" [%s]", move.Element())
		}
		fmt.Printf(" | Peso: %d\n", move.Weight())
	}

	return true
}

// executeUseItem usa un consumible de la mochila compartida del party, eligiendo sobre
// qué aliado se aplica su efecto. Retorna (executed, fled): fled es true solo cuando el
// consumible usado fue una Piedra de Retirada (EffectGuaranteedFlee, Bloque 10), cuya huida
// garantizada tiene que resolverse aquí porque Item.Use solo puede devolver un mensaje, no
// terminar el combate.
func executeUseItem(party *models.Party) (bool, bool) {
	bag := party.Bag()
	consumables := make([]int, 0) // Guardar índices originales

	fmt.Println("\n--- CONSUMIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsConsumable() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			consumables = append(consumables, idx)
			count++
		}
	}

	if len(consumables) == 0 {
		fmt.Println("🚫 No hay consumibles disponibles en la mochila del party.")
		return false, false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona consumible a usar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(consumables) {
		return false, false
	}

	realIdx := consumables[choice-1]
	selectedItem := bag[realIdx]

	// Un ítem de resurrección se elige entre los caídos, no entre los vivos (Bloque B,
	// Semana 8) -- lo opuesto de cualquier otro consumible.
	var target *models.Character
	if selectedItem.EffectType() == models.EffectRevive {
		target = selectFallenAllyTarget(party)
		if target == nil {
			fmt.Println("🚫 No hay ningún aliado caído a quien revivir.")
			return false, false
		}
	} else {
		target = selectAllyTarget(party)
		if target == nil {
			return false, false
		}
	}

	guaranteedFlee := selectedItem.EffectType() == models.EffectGuaranteedFlee

	item, err := party.RemoveFromBag(realIdx)
	if err == nil {
		fmt.Println(" ", item.Use(target))
		if guaranteedFlee {
			fmt.Println("💨💨 ¡La Piedra de Retirada abre una vía de escape instantánea para todo el party!")
			return true, true
		}
		return true, false
	}

	return false, false
}

// executeSwapWeapon cambia el arma equipada de un aliado, tomándola de la mochila del party
func executeSwapWeapon(attacker *models.Character, party *models.Party) bool {
	bag := party.Bag()
	weapons := make([]int, 0)

	fmt.Println("\n--- ARMAS DISPONIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsWeapon() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			weapons = append(weapons, idx)
			count++
		}
	}

	if len(weapons) == 0 {
		fmt.Println("🚫 No hay otras armas en la mochila del party.")
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona arma a equipar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(weapons) {
		return false
	}

	realIdx := weapons[choice-1]
	printEquipmentComparison(attacker, bag[realIdx])
	item, err := party.RemoveFromBag(realIdx)
	if err != nil {
		return false
	}

	displaced, errEquip := attacker.EquipWeapon(&item)
	if errEquip != nil {
		fmt.Println("❌ Error:", errEquip)
		party.AddToBag(item)
		return false
	}
	if displaced != nil {
		party.AddToBag(*displaced)
	}
	fmt.Printf("🗡️ ¡%s cambia de equipamiento! Ahora blande: %s\n", attacker.Name(), item.Name())
	return true
}

// executeSwapArmor cambia la armadura equipada de un aliado, tomándola de la mochila del party
func executeSwapArmor(attacker *models.Character, party *models.Party) bool {
	bag := party.Bag()
	armors := make([]int, 0)

	fmt.Println("\n--- ARMADURAS DISPONIBLES EN LA MOCHILA DEL PARTY ---")
	count := 1
	for idx, item := range bag {
		if item.IsArmor() {
			fmt.Printf(" [%d] %s\n", count, item.Description())
			armors = append(armors, idx)
			count++
		}
	}

	if len(armors) == 0 {
		fmt.Println("🚫 No hay otras armaduras en la mochila del party.")
		return false
	}
	fmt.Println(" [0] Cancelar")
	fmt.Print("Selecciona armadura a equipar: ")

	var choice int
	fmt.Scan(&choice)

	if choice < 1 || choice > len(armors) {
		return false
	}

	realIdx := armors[choice-1]
	printEquipmentComparison(attacker, bag[realIdx])
	item, err := party.RemoveFromBag(realIdx)
	if err != nil {
		return false
	}

	displaced, errEquip := attacker.EquipArmor(&item)
	if errEquip != nil {
		fmt.Println("❌ Error:", errEquip)
		party.AddToBag(item)
		return false
	}
	if displaced != nil {
		party.AddToBag(*displaced)
	}
	fmt.Printf("🛡️ ¡%s cambia de armadura! Ahora viste: %s\n", attacker.Name(), item.Name())
	return true
}

// enemyMoveCost mapea el tipo de movimiento elegido por la IA enemiga al costo de CT que
// le cuesta usarlo (Bloque C.4, Semana 8): mismo criterio de tarifas que spellActionCost,
// aplicado a EnemyMove.Kind() en vez de a Spell.SpellType() -- un ataque físico cuesta lo
// mismo lo use un aliado o un enemigo.
func enemyMoveCost(kind string) int {
	switch kind {
	case models.MoveKindPhysical:
		return ctCostPhysicalAttack
	case models.MoveKindBuff, models.MoveKindHeal:
		return ctCostSupportSpell
	default: // MoveKindMagic, MoveKindDebuff, MoveKindSummon
		return ctCostDamageSpell
	}
}

// enemyTurn ejecuta el turno de IA de un enemigo: elige uno de sus movimientos (ataque
// físico, ataque mágico elemental, auto-buff, debuff al objetivo, curar a un aliado o
// invocar refuerzos) según su peso relativo. A diferencia del resto del motor de combate,
// aquí se usa *models.Enemy concreto en vez de models.Combatant: elegir un movimiento es
// una capacidad específica de la IA enemiga que no tiene sentido pedirle a un aliado
// (ellos eligen su acción desde el menú). El resto de funciones polimórficas
// (ApplyDamage, PrintCombatStatus) siguen operando sobre Combatant. allies es la oleada
// enemiga completa (Bloque 8): la necesitan Curar e Invocar, que actúan sobre el propio
// bando en vez de atacar al party. logger recibe un evento con el movimiento elegido
// (Bloque 12). Retorna (summoned, cost): summoned es el enemigo invocado si el movimiento
// elegido fue de Invocación (nil en cualquier otro caso), para que StartCombat lo sume a
// la oleada; cost es el CT (Bloque C.4) que el movimiento le descuenta al atacante.
func enemyTurn(attacker *models.Enemy, defender models.Combatant, allies []*models.Enemy, turn int, logger *CombatLogger) (*models.Enemy, int) {
	move := attacker.ChooseMove()
	cost := enemyMoveCost(move.Kind())
	fmt.Printf("\n👾 %s se prepara para usar [%s]...\n", attacker.Name(), move.Name())
	logger.Log(turn, attacker.Name(), fmt.Sprintf("Usa [%s]", move.Name()))

	switch move.Kind() {
	case models.MoveKindPhysical:
		variance := 0.85 + (rand.Float64() * 0.30)
		attackPower := int(float64(attacker.PhysicalAttack()) * variance)
		finalDamage, elemMsg := models.ApplyDamage(attacker.Element(), attackPower, defender, models.MoveKindPhysical)
		fmt.Printf("💥 %s inflige %d puntos de daño físico a %s.\n", attacker.Name(), finalDamage, defender.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		logger.LogDamage(turn, attacker.Name(), defender.Name(), finalDamage, false, "Ataque físico enemigo")
		fireDamageTakenTriggers(defender, attacker, finalDamage, models.MoveKindPhysical, turn)
		checkAllyFall(defender)

	case models.MoveKindMagic:
		attackPower := attacker.MagicAttack() + move.Power()
		finalDamage, elemMsg := models.ApplyDamage(move.Element(), attackPower, defender, models.MoveKindMagic)
		fmt.Printf("💥 %s inflige %d puntos de daño mágico a %s.\n", attacker.Name(), finalDamage, defender.Name())
		if elemMsg != "" {
			fmt.Println("  ", elemMsg)
		}
		logger.LogDamage(turn, attacker.Name(), defender.Name(), finalDamage, false, "Ataque mágico enemigo")
		fireDamageTakenTriggers(defender, attacker, finalDamage, models.MoveKindMagic, turn)
		checkAllyFall(defender)

	case models.MoveKindBuff:
		attacker.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("✨ ¡%s se refuerza con [%s]!\n", attacker.Name(), move.Name())

	case models.MoveKindDebuff:
		defender.AddStatusEffect(models.NewStatusEffect(move.Name(), move.StatusKind(), move.Element(), move.Power(), move.Duration()))
		fmt.Printf("☠️ ¡%s aflige a %s con [%s]!\n", attacker.Name(), defender.Name(), move.Name())

	case models.MoveKindHeal:
		target := lowestHPAliveEnemy(allies)
		if target == nil {
			break
		}
		target.Heal(move.Power())
		fmt.Printf("💚 ¡%s cura a %s con [%s] por %d puntos de Vida!\n", attacker.Name(), target.Name(), move.Name(), move.Power())

	case models.MoveKindSummon:
		if len(aliveEnemies(allies)) >= maxEncounterSize {
			fmt.Printf("🚫 ¡%s intenta usar [%s], pero ya no hay espacio para más refuerzos!\n", attacker.Name(), move.Name())
			break
		}
		summoned := models.SummonEsbirro()
		fmt.Printf("💀 ¡%s invoca a %s para reforzar sus filas!\n", attacker.Name(), summoned.Name())
		return summoned, cost
	}

	return nil, cost
}

// lowestHPAliveEnemy busca, entre los aliados vivos de un enemigo, a quien tenga menor
// porcentaje de Vida — el objetivo natural de un movimiento de Curar (Bloque 8). Puede
// devolver al propio invocador si es quien más lo necesita.
func lowestHPAliveEnemy(allies []*models.Enemy) *models.Enemy {
	alive := aliveEnemies(allies)
	if len(alive) == 0 {
		return nil
	}
	lowest := alive[0]
	for _, e := range alive[1:] {
		if hpPercent(e) < hpPercent(lowest) {
			lowest = e
		}
	}
	return lowest
}

func hpPercent(e *models.Enemy) int {
	if e.MaxHP() == 0 {
		return 0
	}
	return (e.HP() * 100) / e.MaxHP()
}
