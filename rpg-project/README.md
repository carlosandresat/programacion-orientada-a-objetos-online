# ⚔️ GoQuest — Juego RPG por Consola en Go

**GoQuest** es un juego de rol (RPG) por consola interactivo desarrollado en el lenguaje **Go (Golang)**. Está diseñado como un proyecto integrador para el curso universitario de **Programación Orientada a Objetos (POO)**, sirviendo como demostración práctica de los conceptos vistos desde la **Semana 1 hasta la Semana 6**.

---

## 📋 Tabla de Contenidos
- [🎯 Objetivo Pedagógico](#-objetivo-pedagógico)
- [🎮 Guía del Juego](#-guía-del-juego)
  - [Creación de Personaje](#creación-de-personaje)
  - [Mecánica de Combate (6 Acciones)](#mecánica-de-combate-6-acciones)
  - [🔮 Sistema Elemental](#-sistema-elemental)
  - [🗡️ Efectos Especiales de Armas](#️-efectos-especiales-de-armas)
  - [🎒 Inventario y 🏪 Tienda](#-inventario-y--tienda)
- [🛠️ Cómo Ejecutar el Proyecto](#️-cómo-ejecutar-el-proyecto)
- [📂 Arquitectura del Proyecto](#-arquitectura-del-proyecto)
- [🎓 Mapeo de Conceptos por Semana (S1 - S6)](#-mapeo-de-conceptos-por-semana-s1---s6)
- [✅ Semana 6 Implementada: Interfaces y Polimorfismo](#-semana-6-implementada-interfaces-y-polimorfismo)
- [🆕 Ampliación de Gameplay (Pre-Semana 7)](#-ampliación-de-gameplay-pre-semana-7)
- [🔮 Notas para la Semana 7: Concurrencia con Goroutines y Canales](#-notas-para-la-semana-7-concurrencia-con-goroutines-y-canales)

---

## 🎯 Objetivo Pedagógico

El código de **GoQuest** está estructurado intencionalmente para mostrar cómo se aplican los patrones de diseño y las características idiomáticas de Go en un proyecto real:
- **Código (identificadores, structs, funciones)** en **Inglés** siguiendo estándares de la industria.
- **Comentarios y Mensajes de Consola** en **Español** para facilitar la comprensión docente y del estudiante.

---

## 🎮 Guía del Juego

### Creación de Personaje
Al iniciar, el jugador ingresa su nombre y elige una de las 3 clases iniciales:
1. 🛡️ **Warrior (Guerrero)**: Alta salud y defensa. Empieza con Espada de Hierro y el hechizo *Grito de Guerra*.
2. 🔮 **Mage (Mago)**: Alto maná y poder mágico. Empieza con Varita Arcana (+Bonus Mágico) y los hechizos *Bola de Fuego* y *Ráfaga de Hielo*.
3. 🗡️ **Rogue (Pícaro)**: Rápido y versátil. Empieza con Dagas Gemelas (efecto Drenar Maná) y el hechizo *Golpe Sombrío*.

### Mecánica de Combate (6 Acciones)
Los combates son por turnos. En tu turno puedes elegir:
1. ⚔️ **Atacar con Arma**: Daño físico basado en tu ataque efectivo, elemento del arma y efectos especiales.
2. 🔮 **Lanzar Hechizo**: Consume MP para lanzar hechizos de daño elemental, curación o buffs.
3. 🧪 **Usar Consumible**: Restaura Vida/Maná con ítems de la mochila.
4. 🗡️ **Cambiar Arma Equipada**: Intercambia de arma en pleno combate para aprovechar las debilidades enemigas.
5. 🛡️ **Cambiar Armadura Equipada**: Adapta tu defensa según el tipo de daño enemigo.
6. 🏃 **Huir**: 40% de probabilidad de escapar sin sufrir más daño.

---

### 🔮 Sistema Elemental

Existen **5 Elementos**: `Fire`, `Water`, `Earth`, `Wind` y `Dark`.

```
                  Ataque →
Defensor ↓    Fire    Water   Earth   Wind    Dark
─────────────────────────────────────────────────────
Fire          1.0     2.0     0.5     1.0     1.0
Water         0.5     1.0     1.0     2.0     1.0
Earth         2.0     1.0     1.0     0.5     1.0
Wind          1.0     0.5     2.0     1.0     1.0
Dark          1.0     1.0     1.0     1.0     0.0  ← Inmunidad
```

- **💥 Daño x2.0 (Súper Efectivo)**: Atacar con el elemento débil del enemigo.
- **🛡️ Daño x0.5 (Resistencia)**: Atacar a un elemento resistente.
- **⛔ Daño x0.0 (Inmunidad)**: Ataques de `Dark` contra enemigos de `Dark` no causan daño.

---

### 🗡️ Efectos Especiales de Armas

| Efecto | Descripción | Ejemplo de Arma |
|--------|-------------|-----------------|
| `BoostMagic` | Aumenta el poder de los hechizos lanzados. | Báculo Arcano (+15 Poder Mágico) |
| `DebuffDefense` | Reduce la defensa del enemigo en cada golpe. | Daga Ácida (-3 DEF Enemiga) |
| `DebuffAttack` | Reduce el ataque enemigo al impactar. | Martillo de Escarcha (-4 ATK Enemigo) |
| `Lifesteal` | Roba vida al enemigo proporcional al daño infligido. | Hoja Sangrienta (20% Robavida) |
| `DrainMP` | Restaura Maná al héroe en cada ataque. | Arco Tormenta (+5 MP) |

---

### 🎒 Inventario y 🏪 Tienda

- **Mochila**: Puedes guardar armas, armaduras y pociones. Los ítems pueden equiparse, usarse o descartarse.
- **Tienda**: Permite comprar nuevas armas elementales, armaduras y pociones usando el oro obtenido en combates, así como vender ítems no deseados por el 50% de su valor.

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

---

## 📂 Arquitectura del Proyecto

```
rpg-project/
├── go.mod               # Módulo Go
├── README.md            # Guía completa del proyecto
├── main.go              # Punto de entrada, creación de personaje y Game Loop
├── models/              # Modelos de datos y estado
│   ├── interfaces.go    # [Semana 6] Interfaces Combatant y Usable + funciones polimórficas
│   ├── elements.go      # Sistema y matriz de efectividad elemental
│   ├── spell.go         # Struct Spell y constructores
│   ├── item.go          # Struct Item, catálogo, efectos y método Use() (Usable)
│   ├── enemy.go         # Struct Enemy (Ataque/Defensa Física y Mágica), catálogo/bestiario y moveset
│   ├── enemy_move.go    # [Ampliación] EnemyMove: poderes especiales y selección ponderada
│   ├── boss.go          # [Ampliación] Jefes: NewBossEnemy, fase de furia, BossRoster
│   ├── status_effect.go # [Ampliación] Efectos de estado con duración (buffs/debuffs/DoT/Stun, por stat)
│   ├── talent.go        # [Ampliación] Pool de talentos con tiers Base/Plus/ExtraPlus
│   ├── quest.go         # [Ampliación] Misiones simples (objetivo, progreso, recompensa)
│   └── character.go     # Struct Character (héroe), getters/setters, inventario, talentos y misiones
└── game/                # Lógica de juego
    ├── combat.go        # [Semana 6] Sistema de combate polimórfico con Combatant (multienemigo, Físico/Mágico)
    ├── exploration.go   # [Ampliación] Eventos aleatorios de exploración
    ├── bossmenu.go      # [Ampliación] Selección de jefe desde el menú principal
    ├── talents.go       # [Ampliación] Menú de selección de talento al subir de nivel
    ├── quests.go        # [Ampliación] Diario de misiones y reclamo de recompensas
    ├── inventory.go     # Interfaz interactiva de la mochila
    └── shop.go          # Sistema de compra y venta en tienda
```

---

## 🎓 Mapeo de Conceptos por Semana (S1 - S6)

### **UNIDAD 1: Programación con Go**
- **Semana 1 (Sintaxis, Condicionales, Bucles)**:
  - Declaración implícita/explícita de variables (`player := ...`, `var choice int`).
  - Evaluaciones condicionales `if/else` y `switch` para navegación en menús y cálculo de daños.
  - Bucles `for` infinitos para el Game Loop y combate por turnos (`for player.IsAlive() && enemy.IsAlive()`).
- **Semana 2 (Funciones y Módulos)**:
  - Organización en paquetes (`package models`, `package game`).
  - Múltiples valores de retorno `(Item, error)`.
  - Funciones como valores: El bestiario de enemigos en `enemy.go` utiliza un `map[string]func(int) *Enemy`.

### **UNIDAD 2: Estructuras de Datos y Objetos**
- **Semana 3 (Arrays, Slices, Maps)**:
  - **Slices**: Uso de `[]Item` para el inventario y `[]Spell` para los hechizos. Operaciones de `append` y eliminación mediante sub-slicing (`bag = append(bag[:i], bag[i+1:]...)`).
  - **Maps Anidados**: `map[string]map[string]float64` en `elements.go` para la matriz elemental.
  - **Range**: Recorrido de inventarios y catálogos con `for idx, item := range bag`.
- **Semana 4 (Structs, Métodos, Constructores)**:
  - Structs compuestas: `Character` contiene referencias a `*Item` (equipamiento).
  - Receivers por valor (`func (s Spell) Description()`) y por puntero (`func (c *Character) TakeDamage()`).
  - Constructores (Factory functions): `NewCharacter()`, `NewEnemy()`, `NewSpell()`, `NewItem()`.

### **UNIDAD 3: POO**
- **Semana 5 (Encapsulación y Manejo de Errores)**:
  - Encapsulación: Atributos privados no exportados (`hp`, `mp`, `gold`, `attack`).
  - Métodos Getters (`Name()`, `HP()`, `Gold()`).
  - Manejo de errores idomático retornando `error` en `SpendGold()`, `SpendMP()` y `EquipWeapon()`.
- **Semana 6 (Interfaces y Polimorfismo)** — ver sección siguiente.

---

---

## ✅ Semana 6 Implementada: Interfaces y Polimorfismo

La actualización de la Semana 6 introdujo los siguientes cambios concretos en GoQuest:

### 1. Interfaz `Combatant` — `models/interfaces.go`
`Character` y `Enemy` implementan la misma interfaz de forma implícita (duck typing):

```go
type Combatant interface {
    Name() string
    Element() string
    HP() int
    MaxHP() int
    Attack() int
    Defense() int
    IsAlive() bool
    TakeDamage(amount int)
    StatusString() string
}
```

**Verificación en tiempo de compilación**: El código incluye aserciones de tipo en blanco que garantizan que ambas structs implementen el contrato:
```go
var _ Combatant = (*Character)(nil)
var _ Combatant = (*Enemy)(nil)
```

> **Nota:** esta es la interfaz tal como se introdujo en la Semana 6. La Ampliación
> de Gameplay descrita más abajo reemplazó `Attack()`/`Defense()` por cuatro
> estadísticas (`PhysicalAttack`, `MagicAttack`, `PhysicalDefense`, `MagicDefense`)
> y `ApplyDamage` ganó un parámetro de tipo de daño — ver la sección
> "Estadísticas Física y Mágica" para el contrato vigente.

### 2. Interfaz `Usable` — `models/interfaces.go`
Cualquier objeto que pueda usarse sobre un personaje implementa `Usable`:
```go
type Usable interface {
    Name() string
    Use(target *Character) string
}
```
`Item` implementa `Usable` a través del método `Use()` añadido en `models/item.go`.

### 3. Funciones Polimórficas — `models/interfaces.go`
- **`ApplyDamage(attackerElement string, attackPower int, defender Combatant)`**: Calcula y aplica daño a cualquier `Combatant`, sin importar si es el héroe o un enemigo.
- **`PrintCombatStatus(c Combatant)`**: Muestra una barra visual de vida para cualquier `Combatant`.

### 4. Motor de Combate Refactorizado — `game/combat.go`
- `enemyTurn(attacker, defender Combatant)` ahora recibe interfaces, no tipos concretos.
- `executePhysicalAttack` y `executeSpellAttack` delegan el cálculo a `models.ApplyDamage`.
- Las barras de HP se muestran con `models.PrintCombatStatus` tanto para el héroe como para el enemigo.

---

## 🆕 Ampliación de Gameplay (Pre-Semana 7)

Antes de llegar a Concurrencia, GoQuest suma varios sistemas de juego nuevos sobre
la base de interfaces de la Semana 6 — todavía **sin goroutines, channels ni `sync`**
(esa es la reserva explícita de la sección siguiente).

### 1. Estadísticas Física y Mágica — `models/character.go`, `models/enemy.go`, `models/interfaces.go`

Un único "Ataque"/"Defensa" se separó en **cuatro** estadísticas: Ataque Físico,
Ataque Mágico, Defensa Física y Defensa Mágica. Un ataque con arma (o un
movimiento `Physical` de enemigo) siempre golpea la Defensa Física del objetivo;
un hechizo (o un movimiento `Magic`) siempre golpea la Defensa Mágica.
`Combatant` expone `PhysicalAttack()`, `MagicAttack()`, `PhysicalDefense()` y
`MagicDefense()` en vez de `Attack()`/`Defense()`, y `ApplyDamage` recibe un
parámetro extra (`MoveKindPhysical`/`MoveKindMagic`) para saber cuál usar.

| Clase | Atq. Físico | Atq. Mágico | Def. Física | Def. Mágica |
|---|---|---|---|---|
| Warrior | 22 | 4 | 10 | 4 |
| Mage | 4 | 20 | 3 | 8 |
| Rogue | 16 | 8 | 5 | 6 |

El antiguo `MagicPowerBonus()` (bonus de ítems con efecto `BoostMagic`)
desapareció: ese bonus ahora es parte directa de `EffectiveMagicAttack()`, junto
con el Ataque Mágico base del personaje — por eso los hechizos (daño y curación)
ahora escalan con la clase, no solo con el equipo.

### 2. Efectos de Estado — `models/status_effect.go`

Buffs, debuffs y daño-por-turno con duración limitada, en vez de las mutaciones
permanentes que tenía el proyecto antes. `Combatant` se extendió con
`AddStatusEffect`, `StatusEffects`, `TickStatusEffects` y `HasStatus`, implementados
tanto por `Character` como por `Enemy`. Los tipos de buff/debuff están separados
por estadística (`BuffPhysicalAttack`, `BuffMagicAttack`, `BuffPhysicalDefense`,
`BuffMagicDefense` y sus 4 equivalentes `Debuff*`).

| Efecto | Tipo | Magnitud | Duración | Dónde aparece |
|---|---|---|---|---|
| Furia de Batalla | BuffPhysicalAttack | +8 | 3 turnos | Hechizo "Grito de Guerra" (Warrior) |
| Escudo de Piedra / Piel Pétrea | BuffPhysicalDefense | +6 | 3 turnos | Auto-buff del Gólem de Piedra / Dragón |
| Debilidad | DebuffPhysicalAttack | -4 | 3 turnos | Efecto de arma `DebuffAttack` + Esqueleto Guerrero |
| Fractura | DebuffPhysicalDefense | -3 | 3 turnos | Efecto de arma `DebuffDefense` + Espectro de Hielo |
| Maldición Debilitante | DebuffMagicAttack | -4 | 3 turnos | Movimiento del Mago Arcano Oscuro |
| Quemadura | DamageOverTime | 5 dmg/turno | 3 turnos | Movimiento de fuego (Demonio de Fuego) |
| Aturdimiento | Stun | — | 1 turno | Movimiento especial de jefe (Dragón) |

### 3. Enemigos con Poderes Especiales — `models/enemy_move.go`

Cada enemigo ya no repite un único ataque físico genérico: tiene un **moveset**
(`EnemyMove`) de 2-3 movimientos elegidos al azar según un peso relativo —
combinando ataque físico, daño mágico elemental, auto-buffs y debuffs al jugador.

| Enemigo | Movimientos (nombre — tipo/elemento — peso) |
|---|---|
| Goblin del Bosque | Mordisco — Físico — 70 · Lanza Piedras — Mágico/Earth — 30 |
| Esqueleto Guerrero | Tajo Óseo — Físico — 65 · Toque Espectral — Debuff (Debilidad) — 35 |
| Orco Brutal | Golpe Brutal — Físico — 75 · Grito de Guerra Orco — Buff (Furia de Batalla) — 25 |
| Demonio de Fuego | Garra Ardiente — Físico — 55 · Bola de Fuego — Mágico/Fire — 30 · Quemadura — Debuff (DoT) — 15 |
| Espectro de Hielo | Golpe Fantasmal — Físico — 60 · Ráfaga Helada — Mágico/Water — 30 · Escarcha Debilitante — Debuff (Fractura) — 10 |
| Gólem de Piedra | Puño de Piedra — Físico — 60 · Piel Pétrea — Buff (Defensa Física) — 40 |
| Halcón de Tormenta | Picotazo — Físico — 55 · Ráfaga Cortante — Mágico/Wind — 45 |
| Mago Arcano Oscuro | Golpe de Báculo — Físico — 40 · Rayo Oscuro — Mágico/Dark — 35 · Maldición Debilitante — Debuff (Debilidad) — 25 |

### 4. Jefes — `models/boss.go`, `game/bossmenu.go`

Los jefes ya no aparecen durante la exploración: se eligen libremente desde la
opción **"Enfrentar a un Jefe"** del menú principal (`game.ChallengeBoss`), que
lista `models.BossRoster` con su elemento y **nivel recomendado** (con una
advertencia si el jugador está por debajo). Cada jefe se construye siempre a su
propio nivel recomendado — no al del jugador — para que la dificultad mostrada
sea real, y siempre pelea en solitario. Al caer al **50% de su HP máximo**,
cualquier jefe activa `Enrage()`: un buff grande de Ataque Físico que dura el
resto del combate.

| Jefe | Elemento | Nivel recomendado | Perfil |
|---|---|---|---|
| Gólem Primigenio | Earth | 2 | Tanque lento y resistente — buen primer jefe |
| Rey de los Huesos | Dark | 4 | Híbrido físico/mágico no-muerto |
| Coloso de Tormenta | Wind | 6 | Rápido y agresivo, puede aturdirte |
| Leviatán de las Profundidades | Water | 8 | Muy resistente, ofensiva mágica pesada |
| Gran Dragón Carmesí | Fire | 10 | Jefe final: equilibrado y letal |

Moveset del Dragón: Garra Feroz (Físico) · Aliento de Fuego (Mágico/Fire) ·
Rugido Aterrador (Debuff: Aturdimiento) · Escamas Endurecidas (Buff: Defensa Física).

### 5. Eventos de Exploración — `game/exploration.go`

La opción "Explorar Mazmorra" ya no siempre termina en combate:

| Resultado | Probabilidad |
|---|---|
| Combate | 55% |
| Encontrar Oro | 15% |
| Encontrar Objeto | 12% |
| Trampa (daño) | 10% |
| Mercader Ambulante (mini-tienda) | 5% |
| Nada | 3% |

### 6. Combates Multienemigo — `game/combat.go`

`StartCombat` recibe `[]*models.Enemy` en vez de un solo enemigo. Un 30% de los
combates comunes son una oleada de 2 enemigos (`rollEncounterGroup`); si hay más
de un enemigo vivo, el jugador elige objetivo al atacar o lanzar hechizo. Los jefes
siempre pelean en solitario.

### 7. Progresión de Talentos — `models/talent.go`

Al subir de nivel, Vida y Maná máximos siguen creciendo automáticamente, pero
el resto de estadísticas ya no: `models.RollTalentOptions(level)` ofrece 3
talentos al azar de un pool de 8, cada uno en uno de 3 niveles de potencia
(**Base / Plus (+) / Extra Plus (++)**), y el jugador elige uno.

Fuera de niveles especiales, cada opción tiene una chance baja de salir en
Plus/Extra Plus (**Base 85% / Plus 12% / Extra Plus 3%** por opción). En
niveles **múltiplos de 5** las 3 opciones son Plus; en **múltiplos de 10**,
las 3 son Extra Plus.

| Talento | Efecto | Base | Plus | Extra Plus |
|---|---|---|---|---|
| Fuerza Bruta | Ataque Físico | +6 | +10 | +15 |
| Mente Arcana | Ataque Mágico | +6 | +10 | +15 |
| Piel de Acero | Defensa Física | +5 | +9 | +14 |
| Barrera Mística | Defensa Mágica | +5 | +9 | +14 |
| Vitalidad | Vida Máxima (cura completa) | +25 | +45 | +70 |
| Pozo de Maná | Maná Máximo (restaura completo) | +15 | +28 | +45 |
| Sed de Sangre | Robavida permanente en ataques físicos | +5% | +9% | +14% |
| Pies Ligeros | Bonus permanente a probabilidad de huir | +8% | +15% | +25% |

Sed de Sangre se acumula con el Lifesteal de arma; Pies Ligeros se suma al 40%
base de huida (tope 95%).

### 8. Sistema de Misiones — `models/quest.go`

Misiones simples de "derrota N enemigos" con recompensa de oro y, opcionalmente,
un objeto. Se otorgan 4 al crear el personaje:

| Misión | Objetivo | Recompensa |
|---|---|---|
| Cazador de Goblins | Derrotar 3× Goblin del Bosque | 50 Oro + Poción de Vida |
| Exterminador | Derrotar 5 enemigos (cualquiera) | 80 Oro |
| El Acecho del Esqueleto | Derrotar 2× Esqueleto Guerrero | 40 Oro + Elixir de Maná |
| El Desafío del Dragón | Derrotar al Gran Dragón Carmesí | 200 Oro + Escamas de Dragón |

---

## 🔮 Notas para la Semana 7: Concurrencia con Goroutines y Canales

Cuando el curso avance a la **Semana 7 (Concurrencia: Goroutines y Canales)**, GoQuest puede extenderse con las siguientes ideas, demostrando cómo la concurrencia mejora la experiencia del juego:

### 1. Animación de Carga Concurrente con Goroutines
Al explorar o iniciar el juego, mostrar una animación de "cargando mazmorra" mientras se genera el enemigo en paralelo:

```go
// goroutine: ejecuta la generación del enemigo de forma concurrente
func spawnEnemyConcurrent(level int) <-chan *models.Enemy {
    ch := make(chan *models.Enemy)
    go func() {
        // Simula proceso pesado (ej: generación aleatoria compleja)
        enemy := models.GetRandomEnemy(level)
        ch <- enemy  // envía el resultado por el canal
    }()
    return ch  // retorna el canal para que main reciba el resultado
}
```

### 2. Sistema de Eventos de Combate con Canales
Usar canales (`chan string`) para transmitir eventos del combate (ataques, efectos, nivel) a un sistema de log separado que se ejecuta en su propia goroutine:

```go
type CombatEvent struct {
    Turn    int
    Actor   string
    Message string
}

// Canal de eventos: el motor de combate envía, el logger recibe
func combatLogger(events <-chan CombatEvent, done chan<- bool) {
    go func() {
        for event := range events {
            // registrar o mostrar eventos
            fmt.Printf("[Turno %d] %s: %s\n", event.Turn, event.Actor, event.Message)
        }
        done <- true
    }()
}
```

### 3. Timer de Turno Concurrente (Modo Drástico)
Implementar un temporizador en una goroutine separada que presione huir automáticamente si el jugador no elige en X segundos, usando `select` con un canal de tiempo:

```go
select {
case choice := <-playerInput:  // el jugador eligió a tiempo
    executeAction(choice)
case <-time.After(15 * time.Second):  // tiempo agotado
    fmt.Println("⏰ ¡Se acabó el tiempo! El enemigo ataca.")
    enemyTurn(enemy, player)
}
```

### 4. Sincronización con `sync.WaitGroup`
Si en el futuro se crean combates por oleadas (múltiples enemigos), un `WaitGroup` puede esperar a que terminen los cálculos paralelos de IA enemiga antes de resolver el turno.
