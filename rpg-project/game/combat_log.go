package game

// ==================================================
// LOG DE EVENTOS DE COMBATE POR CANAL (Bloque 12 — Concurrencia, Semana 7)
// ==================================================
// CONCURRENCIA EJEMPLO: patrón productor/consumidor clásico. StartCombat (el productor)
// envía un CombatEvent por cada acción relevante del turno; una goroutine dedicada (el
// consumidor, arrancada por NewCombatLogger) los recibe por el canal y los acumula en orden
// en `history`, sin que el resto del motor de combate tenga que esperar a que se procesen.
// El historial estructurado que resulta queda reutilizable en la Semana 8 como fuente de
// datos para un endpoint de la API web (ej. un "replay" del combate).

// CombatEvent es un evento puntual de un combate: en qué turno ocurrió, quién lo
// protagonizó y un mensaje corto que lo describe. Damage/Target/DealtByAlly solo se
// completan para eventos de daño (Damage > 0, Bloque 13): alimentan el resumen de combate
// que arma buildCombatSummary sin tener que volver a calcular nada del motor de combate.
type CombatEvent struct {
	Turn        int
	Actor       string
	Message     string
	Damage      int    // 0 si el evento no representa daño infligido
	Target      string // solo relevante cuando Damage > 0
	DealtByAlly bool   // true si Actor es un aliado golpeando; false si un enemigo golpea a Target (aliado)
}

// CombatLogger recibe CombatEvent por su canal interno y los acumula, en orden, en su
// propia goroutine. Se crea uno nuevo por combate (ver StartCombat) y se cierra con
// Close() al terminar, sin importar cómo haya terminado (huida, victoria o derrota).
type CombatLogger struct {
	events  chan CombatEvent
	done    chan struct{}
	history []CombatEvent
}

// NewCombatLogger arranca la goroutine consumidora y devuelve el logger listo para recibir
// eventos por Log(). El canal va con buffer para que el productor (el bucle de combate) no
// tenga que esperar al consumidor en cada evento individual.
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

// Log envía un evento al canal (lado productor). Lo llama StartCombat, y las funciones de
// turno que recibe como parámetro, según va ocurriendo cada acción.
func (cl *CombatLogger) Log(turn int, actor, message string) {
	cl.events <- CombatEvent{Turn: turn, Actor: actor, Message: message}
}

// LogDamage envía un evento de daño (Bloque 13): además del mensaje, registra cuánto daño
// se infligió, quién lo recibió y si quien lo infligió fue un aliado (dealtByAlly), para que
// buildCombatSummary pueda sumar daño infligido/recibido por miembro del party y detectar el
// mejor golpe del combate sin volver a tocar el motor de combate.
func (cl *CombatLogger) LogDamage(turn int, actor, target string, damage int, dealtByAlly bool, message string) {
	cl.events <- CombatEvent{Turn: turn, Actor: actor, Target: target, Damage: damage, DealtByAlly: dealtByAlly, Message: message}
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
