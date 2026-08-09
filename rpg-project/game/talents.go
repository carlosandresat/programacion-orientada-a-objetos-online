package game

import (
	"fmt"
	"rpg-project/models"
)

// PromptTalentChoice muestra el menú de selección de talento cuando el jugador
// tiene un punto pendiente (otorgado al subir de nivel — ver Character.levelUp).
func PromptTalentChoice(player *models.Character) {
	fmt.Println("\n=======================================================")
	fmt.Println("🌟 ¡NUEVO TALENTO DISPONIBLE! Elige una mejora permanente:")
	fmt.Println("=======================================================")
	fmt.Println(" 1. 💪 Poder de Ataque    (+6 Ataque)")
	fmt.Println(" 2. 🛡️  Voluntad de Hierro (+5 Defensa)")
	fmt.Println(" 3. ❤️  Vitalidad          (+25 Vida Máxima, +15 Maná Máximo)")
	fmt.Print("Selecciona un talento: ")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil {
		choice = 1 // Por defecto Poder de Ataque si ingresa algo inválido
	}

	var talent string
	switch choice {
	case 2:
		talent = models.TalentIronWill
	case 3:
		talent = models.TalentVitality
	default:
		talent = models.TalentPowerAttack
	}

	if err := player.ApplyTalent(talent); err != nil {
		fmt.Println("❌", err)
		return
	}
	fmt.Println("✨ ¡Talento aplicado con éxito!")
}
