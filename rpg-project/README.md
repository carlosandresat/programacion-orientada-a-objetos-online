# ⚔️ GoQuest — Juego RPG por Consola en Go

**GoQuest** es un juego de rol (RPG) por consola interactivo desarrollado en **Go
(Golang)**. Es el proyecto integrador del curso universitario de **Programación
Orientada a Objetos (POO)**, construido de forma incremental a lo largo de 13
bloques que van desde la sintaxis básica (Semana 1) hasta concurrencia con
goroutines y canales (Semana 7). Si buscas cómo **jugarlo** — clases, hechizos,
bestiario, jefes, ítems — esa es la otra guía: [`GUIDE.md`](GUIDE.md). Este
archivo es sobre cómo está **construido**.

---

## 📋 Tabla de Contenidos
- [🎯 Objetivo Pedagógico](#-objetivo-pedagógico)
- [🛠️ Cómo Ejecutar el Proyecto](#️-cómo-ejecutar-el-proyecto)
- [📂 Arquitectura del Proyecto](#-arquitectura-del-proyecto)
- [🎓 Mapeo de Conceptos por Semana](#-mapeo-de-conceptos-por-semana)
- [🔮 Semana 7: Concurrencia con Goroutines y Canales](#-semana-7-concurrencia-con-goroutines-y-canales)
- [🌐 Semana 8: Servicios Web, Serialización y Documentación Final](#-semana-8-servicios-web-serialización-y-documentación-final)

---

## 🎯 Objetivo Pedagógico

El código de **GoQuest** está estructurado intencionalmente para mostrar cómo se
aplican los patrones de diseño y las características idiomáticas de Go en un
proyecto real:
- **Código (identificadores, structs, funciones)** en **Inglés**, siguiendo
  convenciones de la industria.
- **Comentarios y Mensajes de Consola** en **Español**, para facilitar la
  comprensión docente y del estudiante.
- Cada bloque del [roadmap del proyecto](../ROADMAP.md) suma un concepto nuevo
  del curso sobre la base de los anteriores, sin reescribir lo ya construido
  más de lo necesario.

---

## 🛠️ Cómo Ejecutar el Proyecto

Requisitos: **Go 1.22+** instalado.

1. Abre la terminal en el directorio del proyecto:
   ```bash
   cd "rpg-project"
   ```

2. Ejecuta el juego directamente:
   ```bash
   go run main.go
   ```

3. O compila el ejecutable:
   ```bash
   go build -o rpg.exe main.go
   ./rpg.exe
   ```

4. Antes de cualquier commit, verifica el proyecto:
   ```bash
   go build ./... && go vet ./... && gofmt -l .
   go test -race ./...   # desde el Bloque 12 (concurrencia)
   ```

5. Para levantar la **demo web multijugador** (Semana 8, Bloques D-H) en vez del
   juego de consola, arranca el servidor de `web/` en su lugar — ver
   [Semana 8](#-semana-8-servicios-web-serialización-y-documentación-final) más
   abajo y [`DEMO.md`](DEMO.md) para el guion completo con despliegue:
   ```bash
   go run ./cmd/seed        # genera saves/pool.json con personajes de nivel 10-12
   GOQUEST_SAVE_DIR=saves PORT=8080 go run ./web
   ```

---

## 📂 Arquitectura del Proyecto

Dos paquetes: `models/` (datos y estado, sin interacción por consola) y
`game/` (lógica interactiva, lee de `stdin` y escribe a `stdout`), unidos desde
`main.go` en la raíz del módulo.

```
rpg-project/
├── go.mod                 # Módulo Go
├── README.md               # Este archivo — arquitectura y mapeo por semana
├── GUIDE.md                 # Guía de referencia del jugador (clases, ítems, jefes, ...)
├── DEMO.md                   # [S8-H] Guion de la demo en clase: despliegue + guion + plan B
├── Dockerfile                 # [S8-H] Build multi-stage del servidor web (hornea saves/pool.json)
├── main.go                     # Punto de entrada de la consola: banner, roster/party inicial, Game Loop
├── models/                  # Modelos de datos y estado — sin I/O de consola
│   ├── interfaces.go        # [S6] Combatant, Usable, Resistant + ApplyDamage/PrintCombatStatus polimórficos
│   ├── elements.go          # [B1] 7 elementos y su matriz de efectividad (map anidado)
│   ├── class.go              # [B1/B2] ClassRegistry: stats base, equipo y hechizos por clase (7 clases)
│   ├── character.go          # Struct Character (héroe): stats efectivos, equipo, talentos, disparadores, misiones, Revive
│   ├── enemy.go               # Struct Enemy: élites, resistencia a estados, tabla de botín, Velocidad fija [S8-C.2]
│   ├── enemy_move.go          # [Pre-S7] EnemyMove: ataques/buffs/debuffs/cura/invocación con selección ponderada
│   ├── boss.go                 # BossRoster: jefes, nivel recomendado, botín, composición sugerida
│   ├── boss_phase.go            # [B9] BossPhase: umbrales de HP, cambio de moveset y buff de fase
│   ├── bestiary.go               # [S8-A] Bestiary: ficha registrada por enemigo inspeccionado, persistida en el Party
│   ├── status_effect.go           # [Pre-S7] Efectos con duración, por estadística (buff/debuff/DoT/Stun/Regen)
│   ├── spell.go                    # Spell + constructores (daño, cura, buff/debuff, drain, riesgo, apuesta, área, resurrección)
│   ├── spellbook.go                 # [B4] Progresión de hechizos por clase y nivel (LearnSpellsForLevel)
│   ├── item.go                       # Struct Item: catálogo, rareza, efectos, grimorios, método Use() (Usable)
│   ├── talent.go                      # [B7] Pool de talentos (tiers Base/Plus/ExtraPlus, restringidos por clase)
│   ├── trigger.go                      # [B6/B7] CombatTrigger: disparadores de combate por evento
│   ├── quest.go                         # Misiones simples (objetivo, progreso, recompensa)
│   ├── roster.go                         # [B3] Roster: todos los personajes creados por el jugador
│   ├── party.go                           # [B3] Party: hasta 4 activos, mochila y oro compartidos, bono de XP
│   ├── zone.go                             # [B11] Zone: biomas explorables con pool de enemigos temático
│   ├── combat_state.go                      # [S8-D] CombatState + AdvanceCombat: motor de combate sin consola
│   ├── combat_resolve.go                     # [S8-D] Funciones Resolve*: lógica de cada acción, sin stdin/stdout
│   ├── combat_log.go                          # [S6/S8-D] CombatEvent + acumulador del historial de combate
│   └── savegame.go                             # [S8] SaveGame + DTOs (incluye EnemyDTO/EnemyMoveDTO/BossPhaseDTO)
├── game/                    # Cliente de consola: lee stdin, escribe stdout
│   ├── combat.go             # [S6/B3/B13/S8-D] Cliente de consola del motor: arma CombatAction, imprime CombatEvent
│   ├── exploration.go          # [B11/B12] 11 eventos de exploración por zona + animación de carga concurrente
│   ├── bossmenu.go               # Selección de jefe desde el menú principal, con pista de composición
│   ├── talents.go                 # Menú de selección de talento al subir de nivel
│   ├── quests.go                   # Diario de misiones y reclamo de recompensas
│   ├── inventory.go                 # [B13/S8-B] Mochila/equipo del party, comparador de equipo, uso de resurrección
│   ├── shop.go                       # Tienda: compra/venta y grimorios (aprendizaje de hechizos)
│   └── savefile.go                    # [S8] Menú de guardado/carga sobre 3 slots en saves/
├── web/                     # [S8-E/F] Servidor HTTP + frontend de la demo multijugador
│   ├── server.go             # net/http: registra rutas, embebe web/static con go:embed, lee PORT
│   ├── room.go                 # Room: hasta 4 asientos, CombatState compartido, protegido con sync.RWMutex
│   ├── handlers.go               # Handlers /api/pool, /api/join, /api/start, /api/state, /api/action
│   └── static/                    # [S8-F] Frontend plano: index.html, app.js (polling), style.css
├── cmd/
│   └── seed/main.go         # [S8-G] Genera saves/pool.json con personajes pre-hechos de nivel 10-12
└── saves/                   # Slots de guardado y pool.json (gitignored, generado en tiempo de ejecución)
```

**Cómo se llega hasta acá (consola):** `main.go` arma el `Roster` y el `Party`
inicial y entra al Game Loop; cada opción del menú principal delega en una
función de `game/` (`Explore`, `ChallengeBoss`, `OpenInventory`, `OpenShop`,
`ShowQuests`), que a su vez opera sobre `*models.Party` y termina, si hay
pelea, invocando `game.StartCombat`. Desde el Bloque D de la Semana 8,
`StartCombat` ya no *es* el motor de combate: arma un `models.CombatAction`
preguntando por stdin y se lo entrega a `models.AdvanceCombat`, que resuelve
esa acción y todos los turnos automáticos que le siguen a través de la
interfaz `models.Combatant` (implementada por `*Character` y `*Enemy` por
igual) hasta la próxima decisión humana; `game/combat.go` solo imprime los
`CombatEvent` que le llegan de vuelta.

**Cómo se llega hasta acá (web):** `web/server.go` expone ese mismo
`AdvanceCombat` por HTTP: `web/room.go` guarda un `*models.CombatState`
compartido por los 4 asientos de la sala y `web/handlers.go` traduce cada
request JSON en una llamada a sus métodos. Es el mismo motor que usa la
consola — la separación del Bloque D es justo lo que hace posible que un
handler HTTP y un bucle de `fmt.Scan` sean, ambos, "solo un cliente más".

---

## 🎓 Mapeo de Conceptos por Semana

### UNIDAD 1 — Programación con Go
- **Semana 1 (Sintaxis, Condicionales, Bucles):** declaración implícita/explícita
  de variables, `if/else`/`switch` para menús y cálculo de daño, `for` para el
  Game Loop y la cola de iniciativa de cada ronda de combate.
- **Semana 2 (Funciones y Módulos):** paquetes (`package models`, `package
  game`), múltiples valores de retorno (`(Item, error)`), funciones como
  valores (`models.EnemyBestiary` y `models.ClassRegistry` son
  `map[string]func(...) *T`).

### UNIDAD 2 — Estructuras de Datos y Objetos
- **Semana 3 (Arrays, Slices, Maps):** slices para inventario/roster/party
  (`[]Item`, `[]*Character`), maps anidados para la matriz elemental
  (`map[string]map[string]float64`) y la progresión de hechizos
  (`map[string][]LevelSpell`), `range` en catálogos, menús y la cola de
  iniciativa.
- **Semana 4 (Structs, Métodos, Constructores):** structs compuestas
  (`Character` referencia `*Item` para equipo, `Party` referencia
  `[]*Character`), receivers por valor (`Spell.Description()`) y por puntero
  (`Character.TakeDamage()`), constructores (`NewCharacter`, `NewEnemy`,
  `NewSpell`, `NewItem`, `NewParty`).

### UNIDAD 3 — POO
- **Semana 5 (Encapsulación y Manejo de Errores):** campos no exportados en
  todos los structs de `models/` con getters explícitos; `error` como retorno
  idiomático en `SpendGold`, `SpendMP`, `EquipWeapon`, `ApplyTalent`,
  `ClaimQuestReward`.
- **Semana 6 (Interfaces y Polimorfismo):** la interfaz `Combatant` (implementada
  implícitamente por `*Character` y `*Enemy`) y `Usable` (por `*Item`), con
  aserciones de tipo en blanco (`var _ Combatant = (*Character)(nil)`) que
  garantizan el contrato en tiempo de compilación. `models.ApplyDamage` y
  `models.PrintCombatStatus` operan sobre `Combatant`, no sobre tipos
  concretos — el mismo código golpea al héroe o a un enemigo.

### Ampliación de Gameplay (entre Semana 6 y Semana 7 — Bloques 1 al 11)

Antes de llegar a concurrencia, el proyecto suma once bloques de sistemas de
juego sobre la base de interfaces de la Semana 6, deliberadamente **sin
goroutines, channels ni `sync`** (esa es la reserva explícita del Bloque 12):

| Bloque | Qué suma | Archivos clave |
|---|---|---|
| 1 | 7 elementos, estadística Velocidad, registro de clases por mapa | `elements.go`, `class.go` |
| 2 | Las 7 clases jugables finales, con nicho y carencia por diseño | `class.go`, `main.go` |
| 3 | Roster, Party (hasta 4), cola de iniciativa por Velocidad — reescritura del motor de combate | `roster.go`, `party.go`, `combat.go` |
| 4 | Hechizos tipados (`SpellType`), catálogo ~20 hechizos, aprendizaje por nivel, grimorios | `spell.go`, `spellbook.go`, `item.go` |
| 5 | Hechizos de riesgo/recompensa, daño en área, habilidad Inspeccionar | `spell.go`, `combat.go` |
| 6 | Sistema de disparadores de combate (`CombatTrigger`, por evento) | `trigger.go` |
| 7 | Talentos por clase y talentos-truco sobre el motor de disparadores | `talent.go`, `trigger.go` |
| 8 | Bestiario ampliado (14 enemigos), élites, resistencia parcial a estados, botín | `enemy.go`, `enemy_move.go` |
| 9 | Jefes multifase (`BossPhase`) y diseño anti-solo con pista de composición | `boss.go`, `boss_phase.go` |
| 10 | Catálogo de ítems ampliado, accesorios (tercer slot), rareza, consumibles tácticos | `item.go`, `character.go` |
| 11 | Bonos persistentes de exploración, 11 eventos, zonas/biomas temáticos | `zone.go`, `exploration.go`, `party.go` |

Ver [`GUIDE.md`](GUIDE.md) para el detalle jugable de cada sistema, y
[`../ROADMAP.md`](../ROADMAP.md) para las decisiones de diseño originales de
cada bloque.

---

## 🔮 Semana 7: Concurrencia con Goroutines y Canales

El **Bloque 12** llevó el proyecto a Semana 7. Todo lo añadido lleva un
comentario `CONCURRENCIA EJEMPLO` en el código para localizarlo rápido al
proyectar en clase. Esto es lo que **realmente se implementó** (no una
propuesta a futuro, como en versiones anteriores de este documento):

### 1. Log de eventos de combate por canal — `game/combat_log.go`

Patrón productor/consumidor clásico: `StartCombat` (el productor) publica un
`CombatEvent` por cada acción relevante del turno a través de un
`chan CombatEvent`; `CombatLogger` arranca su propia goroutine consumidora
(`NewCombatLogger`) que los acumula en orden sin bloquear al motor de combate.
`Close()` cierra el canal y espera (`<-done`) a que la goroutine termine de
vaciar el buffer antes de devolver el control, para que `History()` nunca se
llame mientras el consumidor todavía podría estar escribiendo.

### 2. Generación concurrente de encuentros — `game/exploration.go`

`rollEncounterGroupAsync` arranca `rollEncounterGroup` en su propia goroutine y
devuelve un `<-chan []*models.Enemy`: armar la oleada de un bioma solo lee del
bestiario, así que es seguro calcularla en paralelo mientras el jugador
todavía ve el resto del flujo de exploración en pantalla.

### 3. Resolución paralela del botín de una oleada — `game/combat.go`

`resolveWaveLootParallel` tira el botín de cada enemigo derrotado en su propia
goroutine (`sync.WaitGroup` para esperarlas a todas) y protege el `append` a
la mochila compartida del party con `sync.Mutex` — sin el Mutex, dos
goroutines podrían hacer `append()` sobre el mismo slice subyacente a la vez y
corromper la mochila. Es la lección central del bloque: `math/rand` global (y
las estructuras compartidas en general) no son seguras entre goroutines sin
sincronización explícita. Verificable con `go test -race ./...` (requiere cgo
habilitado en el entorno).

### 4. Animación de carga — `game/exploration.go`, `game/bossmenu.go`

`playLoadingAnimation` combina un `time.Ticker` (el pulso visual de cada punto
suspensivo) con `select` + `time.After` (el corte final) al entrar a una zona
o al invocar a un jefe.

### Reto opcional documentado, no implementado

Un **temporizador de turno** (`select` + `time.After` que fuerce huir si el
jugador no elige a tiempo) queda documentado como comentario en
`runAllyTurn` (`game/combat.go`): el `fmt.Scan` que lee la elección del
jugador bloquea de forma síncrona, así que requeriría moverlo a su propia
goroutine que publique la respuesta por un `chan int`, y decidir qué pasa con
una respuesta que llega tarde (se descarta o se reencola para el turno
siguiente). Se dejó fuera a propósito para no acoplar el temporizador a la
lectura de `stdin` del resto del motor.

---

## 🌐 Semana 8: Servicios Web, Serialización y Documentación Final

La semana de cierre del curso suma **9 bloques (A-I)** sobre la base del
proyecto ya completo, para llegar a una demo web multijugador: 4 estudiantes
enfrentando juntos a un jefe, cada uno desde su propio navegador. El detalle
jugable de cada sistema está en [`GUIDE.md`](GUIDE.md); las decisiones de
diseño de cada bloque en [`ROADMAP-SEMANA8.md`](../ROADMAP-SEMANA8.md).

| Bloque | Qué suma | Archivos clave |
|---|---|---|
| A | Bestiario: la información del enemigo ya no se regala, se descubre inspeccionando y queda registrada | `models/bestiary.go`, `models/savegame.go` |
| B | Muerte y resurrección como estado real del juego: `[CAÍDO]`, Pluma de Fénix, hechizos de resurrección, sin XP para los caídos | `models/character.go`, `models/item.go`, `models/spell.go` |
| C | CTB (Charge Time Battle): la Velocidad decide cuántas veces actúas, con costo de acción variable y rango de valores comprimido | `models/combat_state.go`, `models/class.go`, `models/enemy.go` |
| D 🔑 | Motor de combate sin consola: `CombatState` + `AdvanceCombat`, DTOs de `Enemy`/`EnemyMove`/`BossPhase` — la pieza que habilita E, F y G | `models/combat_state.go`, `models/combat_resolve.go`, `models/savegame.go` |
| E | API HTTP (`net/http`, stdlib) con una sala de hasta 4 asientos protegida por `sync.RWMutex`, sincronizada por polling | `web/server.go`, `web/room.go`, `web/handlers.go` |
| F | Frontend plano (HTML/CSS/JS, sin frameworks) embebido en el binario con `go:embed` | `web/static/index.html`, `web/static/app.js`, `web/static/style.css` |
| G | Generador de partidas pre-hechas (personajes nivel 10-12) para poblar el pool del servidor sin jugar horas antes de la clase | `cmd/seed/main.go` |
| H | Despliegue: `Dockerfile` multi-stage para Render/Fly.io/Railway como plan principal, túnel `cloudflared` como plan B | `Dockerfile`, `render.yaml`, `web/server.go` |
| I | Esta documentación: `GUIDE.md`, `README.md`, `DEMO.md` | — |

**Mapeo a los temas de la Semana 8 del curso** (serialización, servicios web,
testing):

- **Serialización:** el `SaveGame` con DTOs exportados (`models/savegame.go`,
  ya existente desde antes del Bloque A) es lo que hace posible tanto guardar
  una partida de consola como construir el pool de `cmd/seed` — los mismos
  DTOs, sin duplicar el modelo. El Bloque D suma los DTOs que faltaban
  (`EnemyDTO`, `EnemyMoveDTO`, `BossPhaseDTO`) porque hasta entonces no existía
  forma de serializar un `Enemy`; se usan para construir la respuesta HTTP
  filtrada por el Bestiario (Bloque E.7), no para persistir un combate en
  curso — eso queda fuera de alcance esta semana (ver "A futuro" en el
  roadmap).
- **Servicios web:** `web/server.go` es un servidor `net/http` de la librería
  estándar (sin frameworks, tal como fijan las "Decisiones ya cerradas" del
  roadmap) que expone el motor de combate del Bloque D como una API JSON.
  `web/room.go` es el ejemplo de **concurrencia** de esta semana además del
  patrón de la Semana 7: cada request HTTP corre en su propia goroutine, así
  que dos estudiantes mandando `/api/action` a la vez son una condición de
  carrera real, protegida con `sync.RWMutex` (marcado `CONCURRENCIA EJEMPLO`
  en el código).
- **Testing:** el proyecto sigue sin tests automatizados; la verificación de
  cada bloque de esta semana usa el mismo patrón que los 13 bloques
  anteriores — partida simulada por stdin, más el ensayo con dos navegadores
  reales para los bloques E/F/H (ver [`DEMO.md`](DEMO.md)).
