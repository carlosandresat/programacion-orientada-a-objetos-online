package models

// ==================================================
// LOG DE EVENTOS DE COMBATE POR CANAL (Bloque 12 — Concurrencia, Semana 7)
// ==================================================
// CONCURRENCIA EJEMPLO: patrón productor/consumidor clásico. AdvanceCombat (el productor,
// ver models/combat_state.go) envía un CombatEvent por cada acción relevante que resuelve en
// una sola llamada; una goroutine dedicada (el consumidor, arrancada por NewCombatLogger) los
// recibe por el canal y los acumula en orden en `history`, sin que el resto del motor de
// combate tenga que esperar a que se procesen. Hasta el Bloque D este logger vivía en
// game/combat_log.go y lo llenaba game.StartCombat directamente; ahora vive en models porque
// el motor de combate (AdvanceCombat) no puede depender del paquete game (sería el sentido
// contrario de la dependencia), y cada llamada a AdvanceCombat abre y cierra su propio logger
// -- el equivalente, en este nuevo diseño, a lo que antes era "un combate completo".

// CombatEvent es un evento puntual de un combate: en qué acción ocurrió, quién lo
// protagonizó y un mensaje corto que lo describe. Damage/Target/DealtByAlly solo se
// completan para eventos de daño (Damage > 0, Bloque 13): alimentan el resumen de combate
// que arma game.buildCombatSummary sin tener que volver a calcular nada del motor de combate.
type CombatEvent struct {
	Turn        int
	Actor       string
	Message     string
	Damage      int    // 0 si el evento no representa daño infligido
	Target      string // solo relevante cuando Damage > 0
	DealtByAlly bool   // true si Actor es un aliado golpeando; false si un enemigo golpea a Target (aliado)
}

// CombatLogger recibe CombatEvent por su canal interno y los acumula, en orden, en su
// propia goroutine. AdvanceCombat crea uno nuevo en cada llamada y lo cierra con Close()
// antes de devolver el control, sin importar en qué punto se detuvo (turno resuelto,
// combate terminado o a la espera de la próxima decisión humana).
type CombatLogger struct {
	events  chan CombatEvent
	done    chan struct{}
	history []CombatEvent
}

// NewCombatLogger arranca la goroutine consumidora y devuelve el logger listo para recibir
// eventos por Send(). El canal va con buffer para que el productor (AdvanceCombat) no tenga
// que esperar al consumidor en cada evento individual.
func NewCombatLogger() *CombatLogger {
	cl := &CombatLogger{
		events: make(chan CombatEvent, 16),
		done:   make(chan struct{}),
	}
	go cl.consume()
	return cl
}

// consume es la goroutine consumidora: recibe del canal hasta que Close() lo cierra, y
// avisa por `done` en cuanto terminó de procesar todo lo que quedaba pendiente en el
// buffer -- así Close() puede esperarla antes de devolver el control.
func (cl *CombatLogger) consume() {
	for evt := range cl.events {
		cl.history = append(cl.history, evt)
	}
	close(cl.done)
}

// Send envía un evento ya armado al canal (lado productor). Lo llama AdvanceCombat y las
// funciones Resolve* que invoca, según va ocurriendo cada acción.
func (cl *CombatLogger) Send(evt CombatEvent) {
	cl.events <- evt
}

// Close cierra el canal de eventos y espera a que la goroutine consumidora termine de
// vaciar el buffer antes de devolver el control -- así History() nunca se llama mientras el
// consumidor todavía podría estar escribiendo sobre `history`.
func (cl *CombatLogger) Close() {
	close(cl.events)
	<-cl.done
}

// History devuelve una copia del historial acumulado: el llamador no puede mutar el slice
// interno del logger a través del valor devuelto.
func (cl *CombatLogger) History() []CombatEvent {
	historyCopy := make([]CombatEvent, len(cl.history))
	copy(historyCopy, cl.history)
	return historyCopy
}
