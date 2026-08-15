package models

// ==================================================
// EVENTOS DE COMBATE (Bloque D, Semana 8)
// ==================================================
// Hasta el Bloque D, CombatLogger vivía en game/combat_log.go como un patrón
// productor/consumidor por canal (Bloque 12 — Concurrencia, Semana 7): StartCombat producía
// eventos sin bloquearse en cómo se procesaban, y una goroutine dedicada los consumía y
// acumulaba. Ese diseño tenía sentido cuando "un combate" era una única llamada de larga vida
// a StartCombat con un productor real corriendo aparte del resto del programa.
//
// Con el motor extraído a AdvanceCombat (Bloque D), cada llamada resuelve, de punta a punta y
// en la misma goroutine, todo lo que ocurre hasta la siguiente decisión humana -- no hay
// ningún productor concurrente del que desacoplarse dentro de una sola llamada. Mantener el
// canal + goroutine ahí solo agregaba un lanzamiento/cierre de goroutine y dos copias del
// slice por llamada sin ninguna concurrencia real detrás; se reemplazó por un simple
// acumulador local. El ejemplo real de concurrencia de esta semana sigue siendo
// resolveWaveLootParallel (WaitGroup + Mutex, ver models/combat_resolve.go), que sí reparte
// trabajo entre goroutines de verdad.

// CombatEvent es un evento puntual de un combate: en qué acción ocurrió, quién lo
// protagonizó y un mensaje corto que lo describe. Damage/Target/DealtByAlly solo se
// completan para eventos de daño (Damage > 0, Bloque 13): alimentan el resumen de combate
// que arma game.buildCombatSummary sin tener que volver a calcular nada del motor de combate.
//
// Las tags json (Bloque E, Semana 8) son las que usa /api/state para mandar state.Log tal
// cual al cliente web -- omitempty en los campos opcionales evita mandar ceros/strings vacíos
// en cada evento que no represente daño.
type CombatEvent struct {
	Turn        int    `json:"turn,omitempty"`
	Actor       string `json:"actor,omitempty"`
	Message     string `json:"message"`
	Damage      int    `json:"damage,omitempty"`      // 0 si el evento no representa daño infligido
	Target      string `json:"target,omitempty"`      // solo relevante cuando Damage > 0
	DealtByAlly bool   `json:"dealtByAlly,omitempty"` // true si Actor es un aliado golpeando; false si un enemigo golpea a Target (aliado)
}
