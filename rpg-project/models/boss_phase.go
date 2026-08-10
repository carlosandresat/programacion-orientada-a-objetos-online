package models

// ==================================================
// JEFES MULTIFASE (Bloque 9)
// ==================================================
// Generaliza la vieja furia única al 50% de HP a una lista de fases ordenada por umbral:
// cada jefe puede definir tantos cambios de comportamiento como quiera, cada uno con su
// propio mensaje, un moveset nuevo opcional (reemplaza al anterior por completo) y un
// efecto de estado opcional que se aplica una sola vez sobre el propio jefe al entrar a
// esa fase (el equivalente reutilizable de la vieja "Furia Dracónica").

// BossPhase describe un cambio de fase: se dispara la primera vez que el HP del jefe cae
// a threshold% de su máximo o menos.
type BossPhase struct {
	threshold int           // % de HP máximo (0-100)
	message   string        // anunciado en combate al activarse la fase
	moves     []EnemyMove   // nil = conserva el moveset actual; si no, lo reemplaza entero
	buff      *StatusEffect // nil = ningún efecto; si no, se aplica una vez sobre el jefe
}

// NewBossPhase construye una fase que reemplaza el moveset del jefe (o ninguno, si no se
// pasa ningún movimiento) al cruzar threshold% de HP.
func NewBossPhase(threshold int, message string, moves ...EnemyMove) BossPhase {
	phase := BossPhase{threshold: threshold, message: message}
	if len(moves) > 0 {
		phase.moves = moves
	}
	return phase
}

// WithPhaseBuff encadena un efecto de estado que la fase aplica una única vez sobre el
// propio jefe al activarse (el "furia" clásico: por ejemplo +Ataque Físico el resto del
// combate, con una duración larga).
func (p BossPhase) WithPhaseBuff(name, kind, element string, magnitude, duration int) BossPhase {
	effect := NewStatusEffect(name, kind, element, magnitude, duration)
	p.buff = &effect
	return p
}

// WithPhases encadena la lista de fases (Bloque 9) sobre un jefe recién construido. Deben
// venir ordenadas de mayor a menor threshold para que el log de combate las anuncie en el
// orden en que el jugador las vive.
func (e *Enemy) WithPhases(phases ...BossPhase) *Enemy {
	e.phases = phases
	e.phasesTriggered = make([]bool, len(phases))
	return e
}

// AdvancePhase revisa si el HP actual del jefe cruzó el umbral de alguna fase todavía no
// disparada y, de ser así, la activa: reemplaza el moveset si la fase trae uno nuevo,
// aplica su efecto de estado si lo tiene, y devuelve su mensaje. Puede activar más de una
// fase de una sola vez si un golpe grande salta varios umbrales seguidos. La llama
// game.checkBossPhase después de cada golpe recibido.
func (e *Enemy) AdvancePhase() []string {
	if len(e.phases) == 0 || e.maxHP == 0 {
		return nil
	}

	hpPercent := (e.hp * 100) / e.maxHP
	messages := make([]string, 0)

	for i, phase := range e.phases {
		if e.phasesTriggered[i] || hpPercent > phase.threshold {
			continue
		}
		e.phasesTriggered[i] = true

		if phase.moves != nil {
			e.moves = phase.moves
		}
		if phase.buff != nil {
			e.AddStatusEffect(*phase.buff)
		}
		messages = append(messages, phase.message)
	}

	return messages
}
