# GoQuest — Roadmap de Desarrollo por Bloques

> **Para agentes:** este archivo es la fuente de verdad del trabajo pendiente en
> `rpg-project/`. Si te pidieron implementar "el BLOQUE N", busca su sección más abajo,
> implementa **solo ese bloque**, y al terminar marca su casilla en [Progreso](#progreso).
> Lee también `CLAUDE.md` en la raíz para las convenciones del repositorio.

---

## Progreso

- [x] **Bloque 1** — Fundamentos: Elementos, Velocidad y Registro de Clases
- [x] **Bloque 2** — Las 7 clases
- [x] **Bloque 3** — Roster, Party y Orden por Velocidad ⭐
- [x] **Bloque 4** — Hechizos: tipado, catálogo y aprendizaje
- [x] **Bloque 5** — Hechizos avanzados e Inspeccionar
- [x] **Bloque 6** — Sistema de disparadores de combate
- [x] **Bloque 7** — Talentos por clase y talentos-truco
- [x] **Bloque 8** — Enemigos: bestiario, élites, botín y resistencias
- [x] **Bloque 9** — Jefes multifase y diseño anti-solo
- [x] **Bloque 10** — Ítems: catálogo, rareza, accesorios y tácticos
- [x] **Bloque 11** — Exploración: bonos persistentes, eventos y zonas
- [x] **Bloque 12** — Concurrencia (Semana 7)
- [x] **Bloque 13** — Calidad de vida y documentación final

**Orden de ejecución:** estrictamente 1 → 2 → 3 → … → 13. Cada bloque asume que los
anteriores ya están commiteados en `master`.

## Post-Bloque 13: correcciones y adelanto de Semana 8

Con los 13 bloques cerrados, tras una partida de prueba se hicieron dos añadidos fuera de
la numeración de bloques (útil saberlo si te piden seguir extendiendo el juego):

- **Fix:** los hechizos `SpellHeal`/`SpellBuff` se auto-lanzaban siempre sobre quien los
  lanzaba; ahora `executeSpellAttack` recibe `*models.Party` y usa `selectAllyTarget`/
  `spellAllyTargets` (`game/combat.go`) para poder curar o reforzar a cualquier aliado.
- **Guardado/carga local**, adelanto de la Semana 8 (Serialización): `models/savegame.go`
  (DTOs + conversiones, marcado `SERIALIZACIÓN EJEMPLO`) y `game/savefile.go` (3 ranuras en
  `saves/slot{1,2,3}.json`, menús de guardar/cargar). `main.go` ahora arranca con
  "Nueva Partida / Cargar Partida" y el menú principal tiene las opciones 8 y 9
  correspondientes (Salir pasó a la 10). `Character.appliedTalents` (nuevo campo) registra
  el historial de talentos elegidos para poder reconstruir los `CombatTrigger` al cargar,
  ya que `CombatTrigger.Effect` es una función y no se puede serializar.

---

## Objetivo del proyecto

GoQuest es el proyecto integrador de un curso universitario de POO en Go. La meta final es
un **juego multijugador desplegado**: los estudiantes acceden remotamente con su cuenta,
cada uno aporta un personaje de su roster, y forman un party de 4 para enfrentar a un jefe.

Este roadmap lleva el juego desde su estado actual (un personaje, combate por turnos simple)
hasta esa arquitectura. Las Semanas 7 (concurrencia) y 8 (web/serialización/testing) del
curso se apoyan sobre lo que se construya aquí.

## Reglas permanentes

- **Identificadores en inglés** (structs, funcs, campos); **comentarios y salida de consola
  en español**. Es material didáctico.
- **Preferible, solo stdlib de Go.** Sin dependencias externas, A MENOS que sea algo que sea muy necesario para implementaciones complejas, siempre preguntar antes de usar una externa.
- **Sin goroutines / channels / `sync` hasta el Bloque 12.** Es contenido de Semana 7.
- Preferir soluciones que luzcan structs, métodos, interfaces, slices y maps — el código se
  proyecta en clase.
- Un bloque = Usando **commits atómicos**. Verificar con `go build ./...`, `go vet ./...` y
  `gofmt -l .` dentro de `rpg-project/` antes de cada commit.

---

## Estado actual del código (antes del Bloque 1)

`rpg-project/` tiene dos paquetes: `models/` (datos y estado) y `game/` (lógica interactiva),
unidos desde `main.go`.

| Sistema | Estado |
|---|---|
| Clases | 3: Warrior, Mage, Rogue — definidas en un `switch` dentro de `NewCharacter` |
| Estadísticas | HP, MP, Atq. Físico, Atq. Mágico, Def. Física, Def. Mágica |
| Elementos | 5: Fire, Water, Earth, Wind, Dark (+ `None`) |
| Combate | 1 personaje vs. hasta 2 enemigos. Turno del jugador, luego todos los enemigos |
| Efectos de estado | Con duración, por estadística (buff/debuff físico y mágico, DoT, Stun) |
| Enemigos | 8 comunes con moveset ponderado (`EnemyMove`) |
| Jefes | 5 en `BossRoster`, elegibles desde el menú, con furia al 50% HP |
| Talentos | Pool de 8, tiers Base/Plus/ExtraPlus, 3 opciones por nivel |
| Hechizos | 5 en total, `spellType` como string suelto |
| Misiones | 4, tipo "derrota N enemigos" |
| Exploración | 6 resultados ponderados (combate, oro, ítem, trampa, mercader, nada) |
| Ítems | 15 (armas, armaduras, consumibles) |

**Dos huecos conocidos que este roadmap corrige:**
- `LearnSpell()` solo se llama al crear el personaje → el arsenal mágico **nunca crece**
  en toda la partida (lo resuelve el Bloque 4).
- Ningún ítem otorga **Defensa Mágica** → no hay forma de prepararse con equipo contra
  jefes mágicos (lo resuelve el Bloque 10).

---

## Decisiones de diseño cerradas

Estas tablas son la referencia canónica. No improvises valores distintos.

### Elementos (Bloque 1)

7 elementos de combate: `Fire`, `Water`, `Ice`, `Earth`, `Wind`, `Dark`, `Light` (+ `None`).

**Regla:** ningún elemento puede quedar sin fortaleza ni sin debilidad. (El bug actual es
que `Dark` no tiene ninguna debilidad, así que los enemigos Dark son inmunes de facto a la
estrategia elemental.)

| Atacante | Fuerte x2.0 contra | Débil x0.5 contra |
|---|---|---|
| Fire | Ice, Earth | Water |
| Water | Fire | Ice, Wind |
| Ice | Water, Wind | Fire, Earth |
| Earth | Wind, Ice | Fire |
| Wind | Water, Earth | Ice |
| Light | Dark | Dark |
| Dark | Light | Light |

`Light` y `Dark` son un par mutuamente destructivo y neutros al resto: para castigar a un
enemigo Dark **hace falta magia Light**, lo que obliga a variar la composición del party.

### Clases (Bloque 2)

7 clases. **"Mage" desaparece** y se divide en Mago Blanco y Mago Negro.

| Clase | HP | MP | AtqF | AtqM | DefF | DefM | Vel | Nicho | Carencia deliberada |
|---|---|---|---|---|---|---|---|---|---|
| ⚔️ Warrior | 130 | 25 | 22 | 3 | 11 | 4 | 8 | Daño físico sostenido | Sin curación ni magia útil |
| 🗡️ Rogue | 95 | 45 | 18 | 6 | 6 | 5 | 16 | Actúa primero, debuffs | Frágil, sin curación |
| 🛡️ Paladín | 145 | 50 | 14 | 10 | 14 | 12 | 6 | Tanque-soporte, Light | Mata muy lento |
| ✨ Mago Blanco | 80 | 100 | 3 | 14 | 4 | 12 | 10 | Curación, buffs, Light | Casi no hace daño |
| 🔮 Mago Negro | 70 | 95 | 3 | 24 | 3 | 8 | 9 | Daño mágico puro | De cristal: 2 golpes y cae |
| 💀 Nigromante | 65 | 85 | 5 | 18 | 4 | 9 | 8 | DoT, drenaje, Dark | El HP más bajo del juego |
| 🏹 Cazador | 105 | 40 | 20 | 8 | 7 | 6 | 14 | Físico rápido + utilidad | Sin curación, defensa baja |

Las carencias son **intencionales** (principio de diseño: "lo que una clase NO puede hacer"
es lo que le da identidad). No las suavices al balancear.

**Clases futuras** (no implementar ahora, pero la arquitectura debe admitirlas sin tocar el
constructor): Druida, Caballero de la Muerte, Chamán, Mago Azul (aprende magias de enemigos),
Invocador, Bardo, Monje.

### Party (Bloque 3)

- Hasta **4 personajes**, aplica a **todo el juego** (exploración y jefes).
- El jugador controla **manualmente a cada miembro**.
- El orden de acción lo decide la **Velocidad**, mezclando aliados y enemigos en una sola
  cola de iniciativa.
- **Bono de XP por party pequeño:** 1 miembro → +50%, 2 → +30%, 3 → +15%, 4 → +0%.
- **Mochila y oro compartidos** por el party; **equipo individual** por personaje.

---

## BLOQUE 1 — Fundamentos: Elementos, Velocidad y Registro de Clases

**Depende de:** nada. **Bloquea a:** todo lo demás.

1. **Elementos:** añadir `ElementIce` y `ElementLight` a `models/elements.go`; reescribir
   `ElementTable` con la matriz de 7 elementos de arriba. Migrar el hechizo *Ráfaga de Hielo*
   de `Water` → `Ice`.
2. **Velocidad:** añadir `speed int` a `Character` y `Enemy`, `Speed() int` al contrato
   `Combatant` (`models/interfaces.go`), y `StatusBuffSpeed`/`StatusDebuffSpeed` a
   `models/status_effect.go`. **La Velocidad todavía NO decide el orden de turno** — eso es
   el Bloque 3. Aquí solo existe la estadística y se muestra en `StatusString()`.
3. **Registro de clases:** crear `models/class.go` con un `ClassDefinition` (stats base,
   equipo inicial, hechizos iniciales) y un `map[string]ClassDefinition`. Reemplazar el
   `switch class` de `NewCharacter` por una consulta a ese mapa. **Criterio de éxito:**
   añadir una clase futura debe ser agregar una entrada al mapa, sin tocar el constructor.
   Dejar un ejemplo comentado de cómo se añadiría (ej. Bardo).
4. Asignar Velocidad coherente a los 8 enemigos y 5 jefes existentes (Halcón de Tormenta
   rápido ~18, Gólem de Piedra lento ~5).

**Archivos:** `models/elements.go`, `models/class.go` (nuevo), `models/character.go`,
`models/enemy.go`, `models/boss.go`, `models/status_effect.go`, `models/interfaces.go`.

---

## BLOQUE 2 — Las 7 clases

**Depende de:** Bloque 1.

1. Poblar el registro de `class.go` con las 7 clases y sus stats exactas de la tabla.
2. **Eliminar el `LearnSpell(Curación Menor)` universal.** Cada clase recibe su propio kit
   (equipo + 1-2 hechizos propios). **Solo Mago Blanco y Paladín arrancan con curación.**
   El Warrior puede tener un *Segundo Aliento* de cura fija baja y costo alto; el Rogue
   depende de pociones.
3. Actualizar el menú de creación en `main.go`: 7 opciones, cada una mostrando **nicho y
   carencia** para que el jugador entienda el trade-off antes de elegir.
4. Verificar que nada quedó referenciando la clase `"Mage"` eliminada.

**Archivos:** `models/class.go`, `models/character.go`, `main.go`, `models/spell.go`.

---

## BLOQUE 3 — Roster, Party y Orden por Velocidad ⭐

**Depende de:** Bloques 1 y 2. **Es el bloque más grande: reescribe el motor de combate.**

1. **Roster** (`models/roster.go`): colección de personajes del jugador — crear, listar,
   borrar, seleccionar. Diseñarlo pensando en que en Semana 8 será una cuenta serializada
   a JSON (campos limpios, sin estado de UI).
2. **Party** (`models/party.go`): hasta 4 personajes activos. `Members()`, `AliveMembers()`,
   `IsWiped()`, `Add`, `Remove`. Mochila y oro viven aquí (compartidos); el equipo sigue
   siendo de cada `Character`.
3. **Cola de iniciativa** (`game/combat.go`) — el cambio central. `StartCombat(party *Party,
   enemies []*Enemy) bool`. Al inicio de cada ronda:
   - construir una lista con todos los combatientes vivos (aliados + enemigos),
   - ordenarla por Velocidad descendente (desempate aleatorio),
   - ejecutarla en orden: si el que actúa es un aliado se muestra el menú de acción **de ese
     personaje**; si es un enemigo, actúa su IA.
   - Ya no existe "turno del jugador → turno de los enemigos".
4. Los enemigos eligen a qué miembro del party atacar (aleatorio ponderado; pueden preferir
   al de menos HP).
5. **Bono de XP** por party pequeño según la tabla de Decisiones.
6. Menú principal: gestionar roster, formar party; el resto de opciones operan sobre el
   party activo. Derrota = todo el party caído.

**Archivos:** `models/roster.go` y `models/party.go` (nuevos), `game/combat.go` (reescritura
mayor), `main.go`, `game/exploration.go`, `game/bossmenu.go`, `game/inventory.go`.

---

## BLOQUE 4 — Hechizos: tipado, catálogo y aprendizaje

**Depende de:** Bloque 2.

1. **Tipado:** convertir `spellType string` en un tipo propio `SpellType` con constantes,
   ampliando a `SpellDamage`, `SpellHeal`, `SpellBuff`, `SpellDebuff`, `SpellDoT`,
   `SpellDrain`. Añadir los casos nuevos al `switch` de `executeSpellAttack`.
2. **Catálogo:** ~20 hechizos en un nuevo `models/spellbook.go`, cubriendo los 7 elementos y
   las 7 clases, con escalas de poder (*Chispa* → *Bola de Fuego* → *Infierno*).
3. **Aprendizaje por nivel:** `levelUp()` consulta el spellbook y llama al ya existente
   `Character.LearnSpell()`, anunciándolo por consola. **Esto resuelve el hueco de que hoy
   el arsenal mágico nunca crece.**
4. **Grimorios:** `CategoryTome` en `models/item.go` + sección "Grimorio" en la tienda.
   Comprar y usar un tomo enseña el hechizo permanentemente. Los tomos de clase equivocada
   no se pueden usar.

**Archivos:** `models/spell.go`, `models/spellbook.go` (nuevo), `models/item.go`,
`models/character.go`, `game/shop.go`, `game/combat.go`.

---

## BLOQUE 5 — Hechizos avanzados e Inspeccionar

**Depende de:** Bloques 3 y 4.

1. **Riesgo/recompensa** (habilidades con costo táctico real, no solo maná):
   - *Filo Sangriento* (Warrior): daño físico x2, te auto-inflige 15% de tu HP máximo.
   - *Canalización Arcana* (Mago Negro): daño mágico enorme, tu Def. Mágica baja a 0 por 2 turnos.
   - *Pacto Oscuro* (Nigromante): convierte HP en MP a razón 2:1.
   - *Todo o Nada* (Rogue): 50% daño triple / 50% fallo total.
2. **Área:** flag `targetsAll` en `Spell`; golpea a todos los enemigos vivos al ~60% de
   potencia. Da sentido táctico a las oleadas.
3. **Inspeccionar:** habilidad **exclusiva de Mago Blanco y Paladín**. Consume el turno y
   revela del enemigo: elemento, debilidades, moveset completo, HP/MP y sus estadísticas.
   Es la recompensa a quien estudia el juego, no un castigo a quien no.

**Archivos:** `models/spell.go`, `models/spellbook.go`, `game/combat.go`.

---

## BLOQUE 6 — Sistema de disparadores de combate

**Depende de:** Bloque 3 (la forma del turno debe estar estable).

Base técnica para que los talentos-truco del Bloque 7 sean **datos, no `if`s incrustados en
el motor de combate**.

Crear `models/trigger.go` con:

- `TriggerEvent` (tipo string) y sus constantes: `OnTurnStart`, `OnPhysicalHit` (al golpear),
  `OnDamageTaken` (al ser golpeado), `OnSpellCast`, `OnEnemyDefeated`, `OnLowHP`.
- `TriggerContext` — struct con lo que el disparador necesita: el `*Character` dueño, el
  `Combatant` rival, el daño involucrado y el turno actual.
- `CombatTrigger` — struct con: el evento que lo activa, una probabilidad (0-100), un límite
  de usos por combate, y `Effect func(ctx *TriggerContext) string` que devuelve el mensaje a
  imprimir (cadena vacía = no ocurrió nada).
- `Character.triggers []CombatTrigger` +
  `FireTriggers(event TriggerEvent, ctx *TriggerContext) []string`: recorre los disparadores
  de ese evento, tira la probabilidad, respeta el límite de usos y acumula mensajes.

En `game/combat.go`: insertar las llamadas a `FireTriggers` en los puntos correspondientes
del turno e imprimir lo que devuelvan. Reiniciar los contadores de uso al empezar cada combate.

**Criterio de terminado:** 2-3 disparadores de ejemplo funcionando y verificados. El pool
real lo llena el Bloque 7 — no lo adelantes aquí.

**Archivos:** `models/trigger.go` (nuevo), `models/character.go`, `game/combat.go`.

---

## BLOQUE 7 — Talentos por clase y talentos-truco

**Depende de:** Bloques 2 y 6.

1. **Restricción por clase:** campo `allowedClasses []string` en `talentDefinition` (vacío =
   universal). `RollTalentOptions` recibe la clase del personaje y filtra el pool antes de
   elegir las 3 opciones.
2. **Talentos-truco** sobre el motor del Bloque 6:
   - *Golpe Oportunista* (Rogue): aplica Fractura gratis si el objetivo ya sufre un DoT.
   - *Contraataque* (Warrior): 30% de devolver daño al recibir un ataque físico.
   - *Llama Persistente* (Mago Negro): tus efectos de estado duran +1 turno.
   - *Segundo Impulso* (todas): al bajar de 25% HP recuperas 20%, una vez por combate.
   - *Cosecha* (Nigromante): recuperas MP al derrotar a un enemigo.
   - *Botín Afortunado* (todas): +25% de oro obtenido.
3. **Rebalance:** el pool final debe quedar ~50% numéricos / ~50% trucos. Añadir un talento
   de **Velocidad**. Revisar que los tiers Plus/Extra Plus tengan sentido en los trucos
   (ej. *Contraataque+* → 45%; *Llama Persistente++* → +3 turnos).

**Archivos:** `models/talent.go`, `models/trigger.go`, `game/talents.go`.

---

## BLOQUE 8 — Enemigos: bestiario, élites, botín y resistencias

**Depende de:** Bloques 1 y 4 (los grimorios del botín necesitan el spellbook).

1. **Bestiario:** de 8 a ~14 enemigos, cubriendo huecos de comportamiento actuales — uno que
   se cura, uno que invoca aliados, uno puramente defensivo, un "glass cannon" mágico — y
   los elementos nuevos `Ice` y `Light`.
2. **Resistencia parcial:** `statusResistance map[string]float64` en `Enemy` que multiplica
   la **duración** de los efectos recibidos. Los jefes rondan 0.5-0.7. **Nunca 0.0** — un
   jefe inmune a todo deja obsoletas las builds de control y soporte.
3. **Élites:** ~15% de probabilidad de que un enemigo común aparezca como élite: prefijo en
   el nombre ("Goblin del Bosque **Veterano**"), +50% stats y recompensas, +1 movimiento.
4. **Botín:** `lootTable` por enemigo con probabilidad de caída. **Los jefes sueltan
   grimorios con hechizos raros y potentes** (integra con los tomos del Bloque 4).

**Archivos:** `models/enemy.go`, `game/combat.go`, `game/exploration.go`.

---

## BLOQUE 9 — Jefes multifase y diseño anti-solo

**Depende de:** Bloques 3 y 8.

1. **Multifase:** generalizar la furia única al 50% a una lista de fases con umbral de HP,
   cambio de moveset y mensaje propio. `checkBossEnrage` → `checkBossPhase`. Ejemplo: el
   Dragón pelea físico → al 70% añade Aliento de Fuego → al 35% entra en furia y usa Rugido
   Aterrador con más frecuencia.
2. **Diseño anti-solo:** rediseñar/añadir jefes de forma que ciertas composiciones de party
   **no puedan ganar por diseño**, obligando a variar clases:
   - Def. Física altísima + Def. Mágica baja → un party solo físico no lo rasca.
   - Daño sostenido brutal → sin Mago Blanco o Paladín el party se cae.
   - Jefe Dark de mucho HP → sin magia Light la pelea es inviable.
   - Jefe que llena de debuffs → hace falta limpieza de estados (consumibles del Bloque 10).
3. En el menú de jefes, mostrar una **pista de composición recomendada**, no solo el nivel.

**Archivos:** `models/boss.go`, `game/combat.go`, `game/bossmenu.go`.

---

## BLOQUE 10 — Ítems: catálogo, rareza, accesorios y tácticos

**Depende de:** Bloque 1.

1. **Catálogo:** de 15 a ~30 ítems, rellenando el salto de precios entre el equipo inicial y
   el de 250 de oro. **Incluir equipo que otorgue Defensa Mágica** — hoy ningún ítem lo hace,
   así que contra jefes mágicos el jugador no puede prepararse con equipo.
2. **Accesorios:** tercer slot `accessory *Item` con `CategoryAccessory` — anillos y amuletos
   con efectos pasivos: resistencia elemental, regeneración, +oro, **+Velocidad**.
3. **Rareza:** campo `rarity` (Común / Raro / Épico / Legendario) que afecta precio y prefijo
   mostrado. Los legendarios solo caen de jefes (integra con el botín del Bloque 8).
4. **Consumibles tácticos:** *Antídoto* (limpia DoT), *Elixir de Concentración* (+Atq. Mágico
   3 turnos), *Piedra de Retirada* (huida garantizada), *Tónico de Hierro* (+Def. Física
   3 turnos). Hoy no hay ninguna respuesta táctica a un Aturdimiento o una Quemadura.

**Archivos:** `models/item.go`, `models/character.go`, `game/inventory.go`, `game/shop.go`.

---

## BLOQUE 11 — Exploración: bonos persistentes, eventos y zonas

**Depende de:** Bloques 3 y 8.

1. **Bonos persistentes:** `pendingBuffs []StatusEffect` en el party, aplicados al empezar el
   siguiente combate y vaciados tras aplicarse.
   - El resultado "Nada" (3%) pasa a dar *Sigilo*: el primer ataque del próximo combate hace
     daño doble. Convierte el resultado más decepcionante en el más interesante.
   - Comprar en la tienda o al mercader da *Buen Presagio*: regeneración de maná 3 turnos.
2. **Más eventos:** ampliar de 6 a ~10 resultados, priorizando eventos **con decisión** del
   jugador: santuario elemental (eliges buff), emboscada (los enemigos actúan primero — ya
   posible con la cola de iniciativa), campamento (descanso), cofre cerrado, viajero herido.
3. **Zonas/biomas:** el jugador elige zona antes de explorar (Bosque, Cripta, Volcán,
   Glaciar, Abismo, Santuario), cada una con pool de enemigos temático y nivel recomendado.
   Da sentido a llevar equipo elemental adecuado.

**Archivos:** `game/exploration.go`, `models/zone.go` (nuevo), `models/party.go`,
`game/combat.go`, `main.go`.

---

## BLOQUE 12 — Concurrencia (Semana 7) 🎓

**Depende de:** Bloque 3. **A partir de aquí SÍ se usan goroutines, channels y `sync`.**

Todo lo que se añada en este bloque debe llevar un comentario `CONCURRENCIA EJEMPLO` para
poder localizarlo rápido al proyectar el código en clase.

1. **Log de eventos de combate por canal:** `CombatEvent{Turn, Actor, Message}` enviado por
   un `chan CombatEvent` a una goroutine logger dedicada. Patrón productor/consumidor
   clásico; queda reutilizable en Semana 8 como historial para la API web.
2. **Generación concurrente de encuentros:** `GetRandomEnemy`/`rollEncounterGroup` en una
   goroutine que devuelve por `<-chan []*Enemy` mientras el jugador sigue en el menú previo.
   Bajo riesgo (solo lectura).
3. **Resolución paralela de la oleada enemiga:** `sync.WaitGroup` + `sync.Mutex` protegiendo
   el estado del party. **Es la lección más valiosa del bloque:** `math/rand` global no es
   seguro entre goroutines, así que aquí se ve una condición de carrera real. Verificar con
   `go test -race ./...`.
4. **Animación de carga** con `select` + `time.After` al entrar a una zona o a un jefe.

Dejar además el **timer de turno** (`select` + `time.After` que fuerza huir si el jugador no
elige a tiempo) **documentado como reto opcional** para los estudiantes, sin implementarlo.

**Archivos:** `game/combat_log.go` (nuevo), `game/combat.go`, `game/exploration.go`.

---

## BLOQUE 13 — Calidad de vida y documentación final

**Depende de:** todos los anteriores. **Ejecutar solo cuando 1-12 estén cerrados.**

1. **Resumen de combate** al terminar: turnos totales, daño infligido/recibido por miembro
   del party, mejor golpe. Se alimenta del log del Bloque 12.
2. **Comparar equipo** antes de equipar: "Espada Flamante: Atq. Físico 22 → 32".
3. **Regenerar `rpg-project/GUIDE.md` completo** contra el código real: 7 clases, 7
   elementos, Velocidad, party y bono de XP, catálogo de hechizos, bestiario ampliado, jefes
   multifase con composición recomendada, talentos, ítems, zonas.
4. **Actualizar `rpg-project/README.md`**: diagrama de arquitectura con los archivos nuevos,
   mapeo de conceptos por semana, y la sección de Semana 7 marcando qué se implementó
   realmente.
5. **Actualizar `CLAUDE.md`** en la raíz si la arquitectura cambió lo suficiente.

**Archivos:** `game/combat.go`, `game/inventory.go`, `rpg-project/GUIDE.md`,
`rpg-project/README.md`, `CLAUDE.md`.

---

## Protocolo de verificación (todos los bloques)

Antes de cada commit, dentro de `rpg-project/`:

```bash
go build ./... && go vet ./... && gofmt -l .
```

Además, una **partida simulada por stdin** que ejercite específicamente lo añadido. El patrón
usado en este repositorio es: generar las entradas con un heredoc a un archivo, redirigirlo a
la binaria compilada, y hacer `grep` de los mensajes esperados. Ejemplo:

```bash
go build -o /tmp/rpg.exe main.go
{ echo "Heroe"; echo "1"; for i in $(seq 1 20); do echo "1"; done; echo "7"; } > /tmp/in.txt
timeout 15 /tmp/rpg.exe < /tmp/in.txt > /tmp/out.txt 2>&1
grep -c "panic" /tmp/out.txt   # debe dar 0
```

Desde el Bloque 12, además: `go test -race ./...`.

Al cerrar cada bloque, una partida manual (`go run main.go`) creando un personaje, formando
party, explorando y peleando un jefe.
