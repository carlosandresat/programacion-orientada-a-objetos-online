# GoQuest — Semana 8: CTB, Bestiario, Resurrección y Demo Web

> **Para agentes:** este archivo es la fuente de verdad del trabajo de la Semana 8 (cierre
> del curso). Si te pidieron implementar "el BLOQUE X", busca su sección, implementa **solo
> ese bloque**, y al terminar marca su casilla en [Progreso](#progreso).
> Lee también `CLAUDE.md` en la raíz para las convenciones del repositorio.
>
> **No modifiques `ROADMAP.md`** — ese archivo documenta los 13 bloques ya completados y se
> conserva como evidencia. Este es su continuación.

---

## Progreso

- [x] **Bloque A** — Información del enemigo y Bestiario
- [x] **Bloque B** — Muerte, resurrección y consecuencias
- [x] **Bloque C** — Velocidad: CTB con costo de acción ⚠️
- [x] **Bloque D** — Motor de combate sin consola 🔑
- [ ] **Bloque E** — API HTTP y sala de combate
- [ ] **Bloque F** — Frontend web
- [ ] **Bloque G** — Generador de partidas pre-hechas *(independiente, puede ir en paralelo)*
- [ ] **Bloque H** — Despliegue: túnel + nube
- [ ] **Bloque I** — Documentación final

**Orden:** A → B → C → D → E → F → H → I. Los bloques A, B, C y D **tocan todos
`game/combat.go`**, así que van estrictamente en orden y de uno en uno. **G es independiente**
y puede hacerse en cualquier momento. **F** puede empezar en cuanto E fije el contrato de
endpoints.

**Si el tiempo aprieta:** la demo mínima viable es **D → E → F → G → H**. A, B y C son
mejoras de juego valiosas (C hace la demo bastante más vistosa) pero la demo funciona sin
ellas.

---

## Objetivo de la semana

Cerrar el curso con una **demo web donde 4 estudiantes se enfrenten juntos a un jefe**, cada
uno controlando un personaje desde su propio navegador. En el camino se corrigen tres cosas
detectadas jugando: la información del enemigo se regala al inicio del combate (lo que anula
la habilidad *Inspeccionar*), no existe forma de revivir a un aliado caído, y la Velocidad
solo ordena una ronda en vez de dar más turnos a los personajes veloces.

**Decisiones ya cerradas** (no las re-litigues):

| Tema | Decisión |
|---|---|
| Stack web | **HTML/CSS/JS plano servido por Go**, embebido con `go:embed`. Sin React, sin Next.js, sin npm |
| Hosting | **Nube (Render/Fly.io) como plan principal + túnel cloudflared como respaldo en vivo** |
| Personajes en la demo | **Pool en el servidor** (personajes pre-generados). Sin login ni subida de archivos por ahora |
| Sistema de velocidad | **CTB (Charge Time Battle) con costo de acción variable** |
| Sincronización web | **Polling** (`GET /api/state` cada ~1s). Sin WebSockets |

## Reglas permanentes

- **Identificadores en inglés**; **comentarios y salida de consola en español**.
- **Preferible solo stdlib de Go.** Preguntar antes de añadir cualquier dependencia externa.
- Preferir soluciones que luzcan structs, métodos, interfaces, slices y maps — el código se
  proyecta en clase.
- Commits atómicos. Verificar con `go build ./...`, `go vet ./...` y `gofmt -l .` dentro de
  `rpg-project/` antes de cada commit.
- Marcar el código nuevo relevante para la clase con `SERIALIZACIÓN EJEMPLO` o
  `CONCURRENCIA EJEMPLO`, como ya se hizo en bloques anteriores.

---

## 📚 Por qué CTB y cuál es su trampa (leer antes del Bloque C)

Lo que se pide —"personajes tan veloces que atacan varias veces mientras uno lento ataca una
sola"— es exactamente el **Conditional Turn-Based Battle (CTB)** de *Final Fantasy X* y
*Final Fantasy Tactics*. Es un patrón con 25 años de rodaje; no hay que inventar nada.

**La fórmula:** cada combatiente tiene un contador **CT** que empieza en 0. En cada *tick*,
`CT += Velocidad`. Cuando `CT >= 100`, ese combatiente actúa; tras actuar, `CT -= costo` y
**el excedente se conserva**. Resultado: la frecuencia de turnos es directamente proporcional
a la Velocidad — Velocidad 10 actúa exactamente el doble que Velocidad 5.

**⚠️ La trampa documentada:** dar más turnos por Velocidad la convierte en una estadística
desproporcionadamente fuerte si el rango de valores es amplio. En un sistema por rondas,
tener el doble de Velocidad significa "pego primero"; en CTB significa "pego el doble de
veces", que equivale a duplicar *todas* tus demás estadísticas.

**Y el juego hoy está en el peor escenario para ese cambio.** Dos problemas detectados en el
código actual:

| Combatiente | Velocidad efectiva hoy |
|---|---|
| Tortuga Acorazada | 4 |
| Paladín (clase más lenta) | 6 |
| Rogue (clase más rápida) | 16 |
| Coloso de Tormenta (jefe nivel 6) | **40** |
| Gran Dragón Carmesí (jefe nivel 10) | **44** |

1. **Los enemigos escalan Velocidad con el nivel** (`models/enemy.go:63`) **y los personajes
   no** (`Character.levelUp` no toca la Velocidad). Un Goblin a nivel 8 tiene Velocidad 27;
   el Rogue sigue en 16. Desde nivel ~4 el party ya pierde sistemáticamente la iniciativa.
2. El rango va de **4 a 44: proporción 11 a 1**. Con CTB puro, el Dragón actuaría ~2.75 veces
   por cada turno del Rogue y 11 por cada turno de la Tortuga. El party moriría sin jugar.

**Por eso comprimir el rango no es opcional: es parte del Bloque C.**

Fuentes: [Conditional Turn-Based Battle](https://finalfantasywiki.com/wiki/Conditional_Turn-Based_Battle) ·
[CT (Charge Time) Explained — Game8](https://game8.co/games/Final-Fantasy-Tactics/archives/543470) ·
[Designing a balanced turn-based RPG system — GameDev.net](https://gamedev.net/forums/topic/606478-designing-a-balanced-turn-based-rpg-system/)

---

## 🔍 Estado actual del código (hallazgos que sustentan los bloques)

Verificado leyendo el código, no supuesto:

1. **La fuga de información es una sola línea.** `game/combat.go:46` llama a
   `Enemy.StatusString()` (`models/enemy.go:196`), que imprime elemento, HP, los 4
   ataques/defensas y la Velocidad de cada enemigo antes de la primera ronda. De los 8 datos
   que revela *Inspeccionar*, **6 ya se regalaron ahí**; la Velocidad se repite cada ronda en
   `printInitiativeOrder` (`combat.go:198`). Lo único exclusivo de Inspeccionar hoy son las
   **debilidades elementales** y el **moveset con pesos**.
2. **No existe bestiario ni registro de conocimiento del jugador.** `EnemyBestiary`
   (`enemy.go:296`) es solo un mapa de constructores. Hay que crearlo desde cero.
3. **Morir es un agujero de diseño.** No hay mensaje cuando un aliado cae; no hay forma
   diseñada de revivirlo; los muertos **siguen cobrando XP y cuentan como divisores** en
   `reportVictory` (`combat.go:429-476`); el descanso (`exploration.go:231`) solo cura a los
   vivos; y quedan a 0 HP para siempre, incluso al guardar. Hay **dos resurrecciones
   accidentales**: usar una poción fuera de combate (`inventory.go:81` usa `Members()`, que
   incluye muertos, y `Character.Heal` no comprueba `IsAlive()`) y **subir de nivel**
   (`levelUp` hace `hp = maxHP`).
4. **El combate es 100% bloqueante.** No existe ningún struct `Combat`/`Battle`: todo el
   estado vive en variables locales de `StartCombat`. Hay 8 `fmt.Scan` en la ruta crítica
   (incluido `PromptTalentChoice`, `combat.go:473`, que bloquea **dentro** del combate), y
   `models.Enemy` **no tiene DTO** (`savegame.go` no contempla `Enemy`, `EnemyMove` ni
   `BossPhase`).
5. **Reutilizable tal cual para la web:** `SaveToSlot`/`LoadFromSlot`/`SlotSummaries`/
   `ToSaveGame`/`FromSaveGame` no leen stdin, y `CombatLogger` (`game/combat_log.go`) ya es
   el 80% de una capa de eventos.

---

## BLOQUE A — Información del enemigo y Bestiario

**Objetivo:** que Inspeccionar valga la pena, y que lo descubierto quede registrado.

1. **Ocultar lo que hoy se regala:** sustituir la llamada a `Enemy.StatusString()` en
   `combat.go:46` por una presentación mínima (nombre + elemento; el resto como `???`).
   Quitar la Velocidad de `printInitiativeOrder`. **Mantener la barra de HP** de
   `PrintCombatStatus` — ocultarla haría el combate injugable, y es información que se deduce
   peleando de todos modos.
2. **Nuevo `models/bestiary.go`:** un `Bestiary` que guarda, por nombre de enemigo, la ficha
   completa capturada al inspeccionarlo. Vive en el `Party` y **se persiste**: hay que
   añadirlo a `SaveGame` y crear su DTO en `models/savegame.go` (sigue el patrón de los DTOs
   existentes: struct exportado con tags `json`, conversiones dentro de `package models`).
3. **`executeInspect` registra en el bestiario** además de imprimir. Si el enemigo ya estaba
   registrado, avisarlo (sigue funcionando, pero no aporta nada nuevo).
4. **Nueva opción "Bestiario" en el menú principal** (`main.go`): lista los enemigos
   descubiertos y permite ver la ficha completa de cada uno (elemento, debilidades, stats,
   moveset con pesos). Los no descubiertos aparecen como `???` — se ve el hueco, que es lo
   que motiva a completarlo.
5. **Durante el combate, si el enemigo ya está en el bestiario, mostrar sus stats
   automáticamente.** Esa información ya te la ganaste; no hay que re-inspeccionar cada vez.

**Archivos:** `models/bestiary.go` (nuevo), `models/savegame.go`, `models/party.go`,
`game/combat.go`, `main.go`.

---

## BLOQUE B — Muerte, resurrección y consecuencias

**Objetivo:** que caer en combate sea un estado real del juego, con salida y con costo.

1. **Estado de caída visible:** mensaje explícito cuando un aliado llega a 0 HP (hoy
   desaparece en silencio) y marca `[CAÍDO]` en las barras de estado.
2. **`Character.Revive(hpPercent int) error`** en `models/character.go`: revive solo si está
   a 0 HP. Y **blindar `Character.Heal` para que NO resucite** — curar a un caído debe fallar
   con un mensaje claro, en vez de revivirlo por accidente como hoy.
3. **Ítem de resurrección:** *Pluma de Fénix* (`CategoryConsumable`, nuevo `EffectRevive`),
   revive con 30% de HP. En la tienda a precio alto y en el botín de jefes. Usable **dentro y
   fuera** de combate: `executeUseItem` debe permitir elegir entre los caídos cuando el ítem
   es de resurrección (hoy `selectAllyTarget` filtra por vivos).
4. **Hechizo de resurrección:** nuevo `SpellRevive` en `models/spell.go`. *Reliquia de Vida*
   para **Mago Blanco** (nivel medio) y *Juramento de Luz* para **Paladín** (nivel alto),
   ambos con costo de maná muy alto. Refuerza el nicho de las dos clases de soporte.
5. **Consecuencias de morir:** un personaje caído **no recibe XP** del combate y **no cuenta
   como divisor** en el reparto de `reportVictory`. Hoy cobra igual e incluso puede revivir
   por subir de nivel, que es premiar la muerte.
6. **Recuperación fuera de combate:** el evento *Campamento* (`exploration.go:231`) pasa a
   revivir a los caídos con poco HP, para que un party arrasado tenga salida sin gastar una
   Pluma de Fénix.

**Archivos:** `models/character.go`, `models/spell.go`, `models/spellbook.go`,
`models/item.go`, `game/combat.go`, `game/inventory.go`, `game/exploration.go`.

---

## BLOQUE C — Velocidad: CTB con costo de acción ⚠️

**Objetivo:** que la Velocidad decida *cuántas veces* actúas, sin romper el balance.
**Lee la sección "Por qué CTB y cuál es su trampa" antes de empezar.**

### C.1 — Comprimir el rango PRIMERO (obligatorio)

| Clase | Vel. hoy | Vel. nueva |
|---|---|---|
| Paladín | 6 | **8** |
| Warrior | 8 | **10** |
| Nigromante | 8 | **10** |
| Mago Negro | 9 | **11** |
| Mago Blanco | 10 | **12** |
| Cazador | 14 | **16** |
| Rogue | 16 | **18** |

Proporción máxima resultante **18/8 = 2.25**: el Rogue actúa algo más del doble que el
Paladín — notable, no roto. **Enemigos comunes** se recomprimen al rango **6–18**. **Jefes**
al rango **10–16** (hoy llegan a 44 efectivos).

### C.2 — Quitar el escalado de Velocidad por nivel en enemigos

En `models/enemy.go:63`, HP, ataque, defensa y recompensas siguen escalando con el nivel;
**la Velocidad pasa a ser un rasgo fijo** de cada criatura, igual que en los personajes. Las
únicas fuentes de Velocidad extra siguen siendo el talento *Paso Veloz* y el accesorio *Botas
Veloces* — así invertir en Velocidad se vuelve una decisión con recompensa real.

### C.3 — Motor CTB

Añadir un contador `ct` por combatiente (preferible mantenerlo en una tabla dentro del
combate en vez de en el modelo: no necesita serializarse y no ensucia `Character`/`Enemy`).
Reemplazar `buildInitiativeOrder` por un bucle de ticks: cada tick suma `EffectiveSpeed()` a
cada combatiente vivo; el primero que cruza 100 actúa, y se le descuenta el costo de su
acción **conservando el excedente**.

### C.4 — Costos de acción

| Acción | Costo CT |
|---|---|
| Inspeccionar | 50 |
| Usar consumible | 70 |
| Cambiar arma / armadura | 70 |
| Ataque físico con arma | 100 |
| Huir (fallido) | 100 |
| Hechizo de curación / buff | 110 |
| Hechizo de daño / debuff / DoT | 120 |
| Hechizos de riesgo (Risky*, Gamble) | 140 |

*Inspeccionar a 50 es deliberado:* cuesta media acción, así que deja de sentirse como un
turno perdido — se conecta directo con el Bloque A.

### C.5 — Previsualización del orden de turno

Es lo que hace **legible** al CTB (FFX siempre muestra quién viene después). Simular hacia
adelante ~8 acciones **sin mutar el estado** y mostrar la fila. Sin esto el sistema se siente
aleatorio y arbitrario.

### C.6 — Semántica de duraciones

Los efectos de estado se siguen descontando **en el turno propio de cada combatiente**
(modelo FFT): un personaje veloz gasta sus buffs en menos tiempo real, pero le duran los
mismos turnos suyos. **Consecuencia a documentar en `GUIDE.md`: los DoT castigan más a los
personajes veloces**, porque tienen más turnos.

### C.7 — Contador de turnos

Ya no hay rondas. `turn` pasa a contar **acciones ejecutadas**; el resumen de combate dice
"N acciones". `CombatLogger` no cambia de forma.

**Archivos:** `game/combat.go` (reescritura del bucle), `models/class.go`, `models/enemy.go`,
`models/boss.go`, `models/character.go`, `rpg-project/GUIDE.md`.

**Verificación numérica obligatoria** (no basta con "no crashea"):
- Simular 100 ticks con dos combatientes de Velocidad 18 y 9 → el primero debe actuar
  **exactamente el doble** de veces.
- Confirmar que nadie sufre inanición (que nunca le toque) con el rango comprimido.
- Pelear contra los 5 jefes y verificar que el party actúa un número razonable de veces.

---

## BLOQUE D — Motor de combate sin consola 🔑

**Objetivo:** poder ejecutar un combate desde una API web, sin `fmt.Scan` ni `fmt.Printf`.
Es el bloque que habilita toda la demo. El patrón es **separar la resolución de la lógica de
su presentación** — excelente material de clase para Semana 8.

1. **Extraer la resolución de cada acción a funciones que devuelvan un resultado** en vez de
   imprimir: `ResolvePhysicalAttack(...) ActionResult`, `ResolveSpell(...)`,
   `ResolveItem(...)`. `ActionResult` lleva los eventos ocurridos (daño, efectos aplicados,
   mensajes). El `CombatLogger` existente ya es casi esa capa.
2. **Nuevo `CombatState`:** party, enemigos, contadores CT, número de acción, log acumulado y
   de quién es el turno. Requiere crear el **DTO de `Enemy`** (más `EnemyMove` y `BossPhase`),
   que hoy no existe. *(Alcance reajustado: `CombatState` vive en memoria del servidor —
   Bloque E lo guarda como puntero dentro de la sala — no en disco. Serializar un combate en
   curso para pausarlo/reanudarlo entre reinicios queda fuera del alcance de esta semana [ver
   "A futuro", nivel 2 de la escalera]. Los DTO de `Enemy`/`EnemyMove`/`BossPhase` sí se
   necesitan igual: la vista filtrada por bestiario de E.7 los usa para construir la
   respuesta HTTP sin exponer el `*Enemy` real.)*
3. **Invertir el control:** `AdvanceCombat(state, action) (newState, events)` — recibe la
   acción ya elegida en vez de leerla de stdin, y avanza hasta el siguiente punto donde hace
   falta una decisión humana, resolviendo por el camino los turnos de los enemigos.
4. **La consola pasa a ser un cliente más:** `StartCombat` se reescribe como un bucle que lee
   del teclado, llama a `AdvanceCombat` e imprime los eventos.
5. **Sacar `PromptTalentChoice` de dentro del combate** (`combat.go:473`): el resultado del
   combate reporta "subió de nivel, N talentos pendientes" y la elección ocurre después,
   fuera del motor.

**Criterio de aceptación:** el juego de consola debe seguir funcionando **exactamente igual**
que antes del refactor. Partida manual completa: explorar, pelear, subir de nivel, comprar,
guardar y cargar.

**Archivos:** nuevo `models/combat_state.go` (o un paquete `combat/`), `game/combat.go`,
`models/savegame.go`, `game/talents.go`.

---

## BLOQUE E — API HTTP y sala de combate

**Objetivo:** exponer el motor del Bloque D por HTTP, con una sala para 4 jugadores.

1. **Servidor `net/http`** (stdlib) en `web/server.go` (o `cmd/server/main.go`).
2. **Modelo de sala:** una sala de jefe con hasta 4 asientos. Cada estudiante toma un asiento
   eligiendo un personaje del **pool del servidor** (Bloque G) y recibe un **token** que
   identifica su asiento. El anfitrión inicia el combate.
3. **Endpoints:**

   | Método | Ruta | Qué hace |
   |---|---|---|
   | `GET` | `/api/pool` | Personajes disponibles para elegir |
   | `POST` | `/api/join` | Toma un asiento con un personaje → devuelve token |
   | `POST` | `/api/start` | El anfitrión arranca el combate |
   | `GET` | `/api/state?token=` | Estado completo + número de versión |
   | `POST` | `/api/action` | Envía la acción del turno actual |

4. **Sincronización por polling:** el cliente pide `/api/state` cada ~1s. Para un juego por
   turnos sobra, y evita toda la complejidad de WebSockets.
5. **`CONCURRENCIA EJEMPLO`:** proteger la sala con `sync.RWMutex`. Varios estudiantes
   mandando peticiones a la vez es una condición de carrera real, y cada request HTTP corre
   en su propia goroutine — es el cierre natural del hilo de Semana 7.
6. **Validación de turno:** `/api/action` debe rechazar acciones de un token que no
   corresponde al personaje que tiene el turno.
7. **Ocultar información por jugador:** el estado enviado respeta el bestiario del Bloque A —
   no mandar al cliente stats de enemigos que el party no ha inspeccionado. La base ya existe:
   `state.Party.Bestiary().IsKnown(nombre)` decide qué se revela, igual que hace hoy
   `enemyEncounterLine` en la consola; construir la respuesta filtrada es cuestión de mapear
   cada `*Enemy` a su `EnemyDTO` (o a `"???"`) según ese chequeo, no de inventar el mecanismo.

**Archivos:** `web/server.go`, `web/room.go`, `web/handlers.go` (nuevos).

---

## BLOQUE F — Frontend web

**Objetivo:** la interfaz que ven los estudiantes. HTML/CSS/JS plano, **embebido en el
binario con `go:embed`** para que el despliegue sea un único archivo sin dependencias.

Pantallas:
1. **Lobby** — elegir personaje del pool, ver quién se ha unido, botón de inicio del anfitrión.
2. **Combate** — barras de HP/MP del party, estado del jefe, **la fila de orden de turno del
   CTB** (Bloque C.5) y el log de eventos.
3. **Turno propio** — botones de acción (atacar, hechizo, objeto, inspeccionar) y selección de
   objetivo. Cuando no es tu turno: "esperando a X…".
4. **Resultado** — victoria o derrota con el resumen de combate.

**UX crítica para la demo:** marcar visualmente **de quién es el turno** y qué personaje
controla cada estudiante. Con 4 personas mirando la misma pelea, sin eso la demo se vuelve
confusa.

**Archivos:** `web/static/index.html`, `web/static/app.js`, `web/static/style.css` (nuevos).

---

## BLOQUE G — Generador de partidas pre-hechas

*(Independiente: puede hacerse en paralelo con cualquier otro bloque.)*

**Objetivo:** que el pool del servidor tenga personajes de nivel alto listos, sin jugar horas
para prepararlos.

- Programa `cmd/seed/main.go` que genere varios guardados con personajes de las 7 clases,
  subidos a un nivel objetivo (10-12), con talentos aplicados, equipo comprado y hechizos
  aprendidos.
- Reutiliza lo existente: `NewCharacter`, `GainXP`, `ApplyTalent`, `RollTalentOptions`,
  `SaveToSlot`. Automatiza la elección de talentos con una estrategia por clase (Warrior
  prioriza Fuerza Bruta, Mago Blanco prioriza Mente Arcana, etc.).
- Salida: `saves/slotN.json` y/o un `pool.json` que consume el servidor del Bloque E.

**Archivos:** `cmd/seed/main.go` (nuevo).

---

## BLOQUE H — Despliegue: túnel + nube

**Objetivo:** que los estudiantes entren desde sus casas, con un plan B.

- **Plan principal (nube):** `Dockerfile` multi-stage (compila el binario, lo copia a una
  imagen mínima) y despliegue en Render / Fly.io / Railway. Como el frontend va embebido con
  `go:embed`, el contenedor es un único binario sin volúmenes ni assets externos.
- **Plan de respaldo (túnel):** correr el binario local y exponerlo con
  `cloudflared tunnel --url http://localhost:8080` — un comando, sin cuenta. Si el deploy
  falla en plena clase, reinicias local y compartes el link nuevo.
- **Ajuste necesario:** `saveDir` es una ruta relativa al directorio de trabajo
  (`game/savefile.go:20`); en un contenedor hay que hacerla configurable por variable de
  entorno. Lo mismo con el puerto.
- **Ensayo obligatorio antes de la clase:** abrir el enlace público desde **dos navegadores
  distintos** (mejor aún, dos dispositivos), unirse con dos personajes, pelear un jefe
  completo, y comprobar que el turno pasa bien y que nadie puede actuar fuera de su turno.

**Archivos:** `Dockerfile`, `web/server.go`, `DEMO.md` (guion de la demo con comandos exactos
y plan B).

---

## BLOQUE I — Documentación final

- **`GUIDE.md`:** CTB y costos de acción, nueva tabla de Velocidades, muerte y resurrección,
  el Bestiario, y la nota sobre DoT y personajes veloces.
- **`README.md`:** arquitectura web (`web/`, `cmd/`) y mapeo a Semana 8 (serialización,
  servicios web, concurrencia).
- **`DEMO.md`:** guion paso a paso de la demostración en clase.

---

## 🎓 Escalera de la demo (para mencionar a los estudiantes)

| Nivel | Qué implica | Esfuerzo |
|---|---|---|
| **0 — Túnel local** | `go run` + `cloudflared tunnel --url localhost:8080`. Un comando, sin cuenta, sin Docker | Minutos |
| **1 — Nube** *(elegido)* | Dockerfile + Render/Fly.io. Queda vivo tras la clase con URL estable | Horas |
| **2 — Base de datos** | Postgres para roster y partidas en vez de archivos JSON | Días |
| **3 — Cuentas y sesiones** | Login, personajes por usuario, salas múltiples, matchmaking | Semanas |
| **4 — Tiempo real y CI/CD** | WebSockets en vez de polling, tests, pipeline de despliegue, métricas | Meses |

El salto del nivel 0 al 4 es exactamente el recorrido que separa un proyecto de clase de un
producto, y cada escalón es un tema de curso.

---

## 🔮 A futuro (fuera del alcance de esta semana)

Evolución natural del proyecto tras el curso, en orden:

1. **Cuentas y sesiones reales** — cada estudiante con credenciales propias, su roster
   persistido en base de datos y sus personajes ligados a su cuenta en vez de a un archivo
   local. Es el nivel 3 de la escalera.
2. **Salas múltiples y matchmaking** — varias peleas simultáneas, invitaciones por código.
3. **Persistencia en base de datos** — los DTOs de `models/savegame.go` ya son prácticamente
   el esquema; migrar de JSON a Postgres es cambiar la capa de almacenamiento, no el modelo.
4. **Progresión compartida** — que lo ganado en la pelea cooperativa vuelva al personaje del
   jugador.

Nada de la arquitectura de esta semana bloquea eso: el `SaveGame` con DTOs exportados, el
motor de combate desacoplado de la consola y la sala con estado propio son justamente las
piezas sobre las que se apoyaría.

---

## ✅ Protocolo de verificación (todos los bloques)

```bash
go build ./... && go vet ./... && gofmt -l .
```

Más una **partida simulada por stdin** que ejercite lo añadido, con el patrón que ya usa el
repositorio: generar las entradas con un heredoc a un archivo, redirigirlo a la binaria
compilada y hacer `grep` de los mensajes esperados.

```bash
go build -o /tmp/rpg.exe main.go
{ echo "1"; echo "1"; echo "Heroe"; echo "1"; ... ; } > /tmp/in.txt
timeout 15 /tmp/rpg.exe < /tmp/in.txt > /tmp/out.txt 2>&1
grep -c "panic" /tmp/out.txt   # debe dar 0
```

Bloques con verificación adicional específica: **C** (comprobación numérica de frecuencia de
turnos), **D** (el juego de consola debe comportarse igual que antes), **E/F/H** (ensayo con
dos navegadores antes de la clase).
