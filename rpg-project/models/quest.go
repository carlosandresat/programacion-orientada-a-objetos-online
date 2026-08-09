package models

import "fmt"

// ==================================================
// MISIONES SIMPLES (Ampliación de Gameplay Pre-Semana 7)
// ==================================================

// Quest representa un objetivo simple de tipo "derrota N enemigos" con una
// recompensa de oro y, opcionalmente, un objeto.
type Quest struct {
	name, description, targetEnemy string
	required, progress, rewardGold int
	rewardItem                     *Item
	completed, claimed             bool
}

// NewQuest construye una misión. targetEnemy vacío ("") significa que cualquier
// enemigo derrotado cuenta para el progreso; rewardItem puede ser nil.
func NewQuest(name, description, targetEnemy string, required, rewardGold int, rewardItem *Item) Quest {
	return Quest{
		name:        name,
		description: description,
		targetEnemy: targetEnemy,
		required:    required,
		rewardGold:  rewardGold,
		rewardItem:  rewardItem,
	}
}

func (q Quest) Name() string        { return q.name }
func (q Quest) Description() string { return q.description }
func (q Quest) Progress() int       { return q.progress }
func (q Quest) Required() int       { return q.required }
func (q Quest) RewardGold() int     { return q.rewardGold }
func (q Quest) RewardItem() *Item   { return q.rewardItem }
func (q Quest) IsCompleted() bool   { return q.completed }
func (q Quest) IsClaimed() bool     { return q.claimed }

// recordKill incrementa el progreso si el enemigo derrotado corresponde al
// objetivo de la misión (o si la misión acepta cualquier enemigo). Retorna true
// si esta muerte fue justo la que completó la misión.
func (q *Quest) recordKill(enemyName string) bool {
	if q.completed {
		return false
	}
	if q.targetEnemy != "" && q.targetEnemy != enemyName {
		return false
	}

	q.progress++
	if q.progress >= q.required {
		q.completed = true
		return true
	}
	return false
}

// StatusString describe el estado actual de la misión para el menú de misiones
func (q Quest) StatusString() string {
	status := "🔸 En progreso"
	if q.completed && q.claimed {
		status = "✅ Reclamada"
	} else if q.completed {
		status = "🎉 ¡Completada! (recompensa sin reclamar)"
	}

	reward := fmt.Sprintf("%d Oro", q.rewardGold)
	if q.rewardItem != nil {
		reward += fmt.Sprintf(" + %s", q.rewardItem.Name())
	}

	return fmt.Sprintf("%s\n   %s\n   Progreso: %d/%d | Recompensa: %s | Estado: %s",
		q.name, q.description, q.progress, q.required, reward, status)
}
