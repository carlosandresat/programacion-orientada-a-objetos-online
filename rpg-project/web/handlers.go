package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"rpg-project/models"
)

// ==================================================
// HANDLERS HTTP DE LA SALA DE COMBATE (Bloque E, Semana 8)
// ==================================================
// Cada handler traduce entre JSON y los métodos de Room (room.go), que son los que de verdad
// tocan el estado compartido bajo su mutex. Los handlers en sí no guardan nada -- son
// stateless, como cualquier handler net/http; toda la sala vive en el *Room que server.go les
// pasa al registrarlos.

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

var errMethodNotAllowed = errors.New("método no permitido")

// handlePool responde GET /api/pool: los personajes disponibles para elegir asiento.
func handlePool(room *Room) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"characters": room.Pool()})
	}
}

type joinRequest struct {
	PoolIndex  int    `json:"poolIndex"`
	PlayerName string `json:"playerName"`
}

type joinResponse struct {
	Token     string `json:"token"`
	IsHost    bool   `json:"isHost"`
	Character string `json:"character"`
	Class     string `json:"class"`
}

// handleJoin responde POST /api/join: toma un asiento con un personaje del pool y devuelve el
// token que identifica ese asiento en el resto de la API.
func handleJoin(room *Room) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}

		var req joinRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if strings.TrimSpace(req.PlayerName) == "" {
			req.PlayerName = fmt.Sprintf("Jugador %d", req.PoolIndex+1)
		}

		seat, isHost, err := room.Join(req.PoolIndex, req.PlayerName)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}

		writeJSON(w, http.StatusOK, joinResponse{
			Token: seat.Token, IsHost: isHost,
			Character: seat.Character.Name(), Class: seat.Character.Class(),
		})
	}
}

type startRequest struct {
	Token string `json:"token"`
	Boss  string `json:"boss"` // opcional: nombre exacto de models.BossRoster; vacío = auto
}

// handleStart responde POST /api/start: el anfitrión arranca el combate contra el jefe
// pedido (o el mejor recomendado para el nivel del party si no se pidió ninguno).
func handleStart(room *Room) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}

		var req startRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		if err := room.Start(req.Token, req.Boss); err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// handleState responde GET /api/state?token=...: el estado completo de la sala tal como lo
// ve ese asiento (Bloque E.7: enemigos no inspeccionados llegan ocultos).
func handleState(room *Room) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}

		token := r.URL.Query().Get("token")
		view, err := room.StateFor(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	}
}

// actionRequest es el CombatAction que arma el cliente web, con el Kind escrito como texto
// legible en vez del entero interno de models.CombatActionKind -- así el JS del Bloque F no
// necesita conocer el orden de la constante iota, solo el nombre de la acción.
type actionRequest struct {
	Token            string `json:"token"`
	Kind             string `json:"kind"`
	EnemyTargetIndex int    `json:"enemyTargetIndex"`
	AllyTargetIndex  int    `json:"allyTargetIndex"`
	SpellIndex       int    `json:"spellIndex"`
	ItemIndex        int    `json:"itemIndex"`
}

func parseActionKind(kind string) (models.CombatActionKind, error) {
	switch kind {
	case "attack":
		return models.ActionPhysicalAttack, nil
	case "spell":
		return models.ActionCastSpell, nil
	case "item":
		return models.ActionUseItem, nil
	case "swapWeapon":
		return models.ActionSwapWeapon, nil
	case "swapArmor":
		return models.ActionSwapArmor, nil
	case "flee":
		return models.ActionFlee, nil
	case "inspect":
		return models.ActionInspect, nil
	default:
		return 0, fmt.Errorf("acción desconocida: %q", kind)
	}
}

// handleAction responde POST /api/action: valida que le toque el turno al asiento del token
// (Bloque E.6) y avanza el combate con la acción recibida.
func handleAction(room *Room) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}

		var req actionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		kind, err := parseActionKind(req.Kind)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}

		action := models.CombatAction{
			Kind:             kind,
			EnemyTargetIndex: req.EnemyTargetIndex, AllyTargetIndex: req.AllyTargetIndex,
			SpellIndex: req.SpellIndex, ItemIndex: req.ItemIndex,
		}

		events, err := room.Action(req.Token, action)
		if err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"events": events})
	}
}
