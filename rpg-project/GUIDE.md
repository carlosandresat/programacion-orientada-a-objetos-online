# ⚔️ GoQuest — Guía del Jugador

Esta es la guía de referencia de **GoQuest**: todo lo que existe hoy en el juego —
clases, elementos, party, hechizos, ítems, enemigos, jefes, talentos, misiones,
exploración y concurrencia — en un solo lugar. Si buscas cómo está construido el
proyecto en código, esa es la otra guía: [`README.md`](README.md). Esta es solo
para jugar.

## 📋 Índice

- [Cómo empezar](#cómo-empezar)
- [Las 7 clases](#las-7-clases)
- [El sistema de 4 estadísticas + Velocidad](#el-sistema-de-4-estadísticas--velocidad)
- [Party y bono de XP](#party-y-bono-de-xp)
- [Muerte y resurrección](#muerte-y-resurrección)
- [Elementos](#elementos)
- [Efectos de estado](#efectos-de-estado)
- [Hechizos](#hechizos)
- [Talentos](#talentos)
- [Disparadores de combate](#disparadores-de-combate)
- [Ítems](#ítems)
- [Bestiario](#bestiario)
- [Jefes multifase](#jefes-multifase)
- [Misiones](#misiones)
- [Zonas y exploración](#zonas-y-exploración)
- [Economía y tienda](#economía-y-tienda)
- [Calidad de vida](#calidad-de-vida)

---

## Cómo empezar

Al iniciar partida creas entre 1 y 4 personajes (cada uno con su nombre y clase)
para formar tu **roster** y tu **party** activo inicial. Desde el menú principal
puedes: Explorar una mazmorra (eligiendo zona), Enfrentar a un Jefe (por elección
propia, cuando quieras), abrir el Inventario y Equipamiento del party, visitar la
Tienda, ver las Estadísticas del party, revisar las Misiones, o gestionar tu
Roster y Party (crear más personajes, cambiar quién está activo).

El combate usa **CTB** (Charge Time Battle, ver
[El sistema de 4 estadísticas + Velocidad](#el-sistema-de-4-estadísticas--velocidad)):
ya no hay rondas, cada combatiente acumula su propio contador de turno y actúa
en cuanto lo completa, así que un personaje veloz actúa más veces que uno
lento en el mismo lapso, no solo antes. En tu turno eliges entre: Atacar con
Arma, Lanzar Hechizo, Usar Consumible de la mochila del party, Cambiar Arma,
Cambiar Armadura, Huir (40% de probabilidad base, mejorable con el talento Pies
Ligeros, tope 95%) o, si tu clase lo permite, Inspeccionar a un enemigo. Cada
acción tiene su propio costo, así que las más baratas (Inspeccionar, usar un
objeto) te devuelven el turno antes que un ataque o un hechizo.

---

## Las 7 clases

| Clase | Vida | Maná | Atq. Físico | Atq. Mágico | Def. Física | Def. Mágica | Vel | Oro inicial | Nicho | Carencia deliberada |
|---|---|---|---|---|---|---|---|---|---|---|
| ⚔️ Warrior | 130 | 25 | 22 | 3 | 11 | 4 | 10 | 50 | Daño físico sostenido | Sin curación ni magia útil |
| 🗡️ Rogue | 95 | 45 | 18 | 6 | 6 | 5 | 18 | 60 | Actúa más veces, debuffs | Frágil, sin curación |
| 🛡️ Paladín | 145 | 50 | 14 | 10 | 14 | 12 | 8 | 70 | Tanque-soporte, Light | Mata muy lento |
| ✨ Mago Blanco | 80 | 100 | 3 | 14 | 4 | 12 | 12 | 75 | Curación, buffs, Light | Casi no hace daño |
| 🔮 Mago Negro | 70 | 95 | 3 | 24 | 3 | 8 | 11 | 75 | Daño mágico puro | De cristal: 2 golpes y cae |
| 💀 Nigromante | 65 | 85 | 5 | 18 | 4 | 9 | 10 | 65 | DoT, drenaje, Dark | El HP más bajo del juego |
| 🏹 Cazador | 105 | 40 | 20 | 8 | 7 | 6 | 16 | 60 | Físico rápido + utilidad | Sin curación, defensa baja |

Rango de Velocidad de personajes: **8 (Paladín) a 18 (Rogue)** — el Rogue actúa
poco más del doble de veces que el Paladín en la misma ventana de tiempo (ver
CTB abajo). Antes de la Semana 8 este rango era más estrecho (6-16) pero los
enemigos sí escalaban Velocidad con el nivel sin límite, así que a partir de
nivel ~4 el party ya perdía la iniciativa sistemáticamente; ahora la Velocidad
de los enemigos también es un rasgo fijo (ver [Bestiario](#bestiario)).

Las carencias son **intencionales**: lo que una clase no puede hacer es tan parte
de su identidad como lo que sí. Solo **Mago Blanco** y **Paladín** arrancan con
curación mágica real; el **Warrior** tiene un "Segundo Aliento" de cura fija baja
y costo muy alto (80% de su Maná), y el **Rogue** depende por completo de
pociones.

**Equipo y hechizos iniciales** (Nivel 1):

| Clase | Arma | Armadura | Hechizos iniciales |
|---|---|---|---|
| Warrior | Espada Corta de Hierro (+10 Atq. Físico) | Armadura de Cuero (+5 Def. Física) | *Grito de Guerra* (Buff), *Segundo Aliento* (Heal, costo alto) |
| Rogue | Dagas Gemelas (+12, Wind, DrainMP +3) | Chaqueta Reforzada (+4 Def. Física) | *Golpe Sombrío* (Damage, Dark) |
| Paladín | Espada Sagrada (+12, Light) | Armadura Bendita (+12 Def. Física) | *Luz Sanadora* (Heal), *Juicio Radiante* (Damage, Light) |
| Mago Blanco | Cetro Sagrado (+4, Light, BoostMagic +12) | Túnica Blanca (+3 Def. Física) | *Luz Purificadora* (Heal), *Destello de Luz* (Damage, bajo poder) |
| Mago Negro | Varita de Aprendiz (+5, BoostMagic +10) | Túnica Básica (+2 Def. Física) | *Chispa de Fuego* (Damage), *Ráfaga de Hielo* (Damage) |
| Nigromante | Cetro de Huesos (+6, Dark, DrainMP +4) | Manto Fúnebre (+3 Def. Física) | *Toque Drenante* (Drain, 50% del daño vuelve como Vida) |
| Cazador | Arco de Caza (+16, Wind) | Chaleco de Cuero Reforzado (+6 Def. Física) | *Marca de Caza* (Buff), *Flecha de Viento* (Damage) |

Todos empiezan además con 2× Poción de Vida en la mochila compartida del party y
con 4 misiones activas (ver [Misiones](#misiones)) — el oro y las pociones
iniciales de cada personaje se entregan al fondo común del party la primera vez
que se une a uno, no antes.

---

## El sistema de 4 estadísticas + Velocidad

El Ataque y la Defensa están separados en **Física** y **Mágica**:

- **Ataque Físico** — daño de tus ataques con arma y de los movimientos
  "Físicos" de los enemigos. Choca siempre contra la **Defensa Física** del
  objetivo.
- **Ataque Mágico** — daño (y curación) de tus hechizos y de los movimientos
  "Mágicos" de los enemigos. Choca siempre contra la **Defensa Mágica** del
  objetivo.
- **Defensa Física** / **Defensa Mágica** — reducen el daño físico/mágico
  recibido respectivamente.
- **Velocidad** — decide, mezclando aliados y enemigos, **cuántas veces**
  actúa cada uno mientras dura el combate (ver CTB abajo), no solo quién va
  primero.

Tu Ataque Físico efectivo suma tu arma equipada; tu Ataque Mágico efectivo suma
el efecto ✨ *BoostMagic* de tu arma/armadura si la tienen; tu Defensa Física
efectiva suma tu armadura equipada; tu Defensa Mágica efectiva suma el efecto
🌀 *MagicDefense* de tu armadura si la tiene; tu Velocidad efectiva suma el
efecto 🏃 *SpeedBoost* de tu accesorio si lo tiene. El daño siempre tiene un
piso de 1, y luego se multiplica por el modificador elemental.

### Cómo funciona el CTB (Charge Time Battle)

Cada combatiente tiene un contador **CT** que empieza en 0 y sube, tick a
tick, tantos puntos como su Velocidad. En cuanto un combatiente cruza 100,
actúa; al terminar su acción se le descuenta el **costo CT** de esa acción
(tabla abajo) y **el excedente se conserva** — no se reinicia a 0. El
resultado directo: Velocidad 18 actúa el doble de veces que Velocidad 9 en la
misma ventana de tiempo, mientras que en un sistema por rondas solo
significaría "pegas primero".

| Acción | Costo CT |
|---|---|
| 🔍 Inspeccionar | 50 |
| 🧪 Usar consumible / 🗡️ 🛡️ Cambiar arma o armadura | 70 |
| ⚔️ Ataque físico con arma | 100 |
| 🏃 Huir (fallido) | 100 |
| 💖 Hechizo de curación, buff o resurrección | 110 |
| ☠️ Hechizo de daño, debuff o DoT | 120 |
| 🎲 Hechizos de riesgo (RiskyPhysical, RiskyMagic, Gamble) | 140 |

Inspeccionar cuesta media acción a propósito: como solo revela información
(ver [Bestiario](#bestiario)), un costo bajo evita que se sienta como un turno
perdido. Los hechizos de riesgo son los más caros porque también son los más
devastadores.

La barra **"🎲 Próximos turnos"** que aparece antes de cada acción simula
~8 acciones hacia adelante (asumiendo que todos gastan un ataque estándar) para
que el orden nunca se sienta arbitrario — es una previsualización, no una
promesa exacta: el costo real de tu próxima acción depende de lo que elijas.

**Duraciones y personajes veloces:** los efectos de estado (buffs, debuffs,
DoT) se siguen descontando en tu propio turno, no en el reloj global. Esto
tiene una consecuencia real: un personaje veloz "gasta" sus turnos más rápido
en tiempo real, así que un DoT de 3 turnos le hace más daño total (en menos
tiempo) que a uno lento — la Velocidad no es gratis en ningún sentido.

---

## Party y bono de XP

Tu **roster** guarda a todos los personajes que has creado; tu **party**
activo son hasta **4** de ellos, los que de verdad exploran y pelean. El oro y
la mochila son **compartidos** por todo el party; el equipo (arma, armadura,
accesorio) sigue siendo individual de cada personaje. Puedes gestionar ambos
desde "Gestionar Roster y Party" en el menú principal.

Ir con menos miembros es más arriesgado (todo el peso de cada golpe cae sobre
menos personajes) pero compensa con más XP por cabeza al ganar un combate:

| Tamaño del party | Bono de XP |
|---|---|
| 1 miembro | +50% |
| 2 miembros | +30% |
| 3 miembros | +15% |
| 4 miembros | +0% |

El bono de XP depende del **tamaño del party**, no de cuántos sigan en pie al
terminar: la XP de la victoria se divide siempre entre todos los miembros
(vivos o caídos) y solo se paga a los que siguen con **vida** al repartirse —
la parte de un caído se pierde, no se reparte entre el resto. Perder a un
compañero en plena pelea cuesta, no premia a quien sobrevive.

---

## Muerte y resurrección

Cuando un personaje llega a 0 HP en combate, el juego lo anuncia
(`💀 ¡Nombre ha caído en combate!`) y lo marca **[CAÍDO]** en su barra de
estado durante el resto de la pelea; si cae todo el party a la vez, se avisa
aparte (`💀 ¡TODO EL PARTY HA CAÍDO EN COMBATE!`). Un caído pierde de inmediato
todos sus efectos de estado activos (ver [Efectos de estado](#efectos-de-estado))
y no vuelve a tener turno propio hasta que alguien lo reviva.

**Curar ya no revive por accidente:** usar una poción o un hechizo de
curación sobre un caído falla con un mensaje claro en vez de devolverle la
vida como ocurría antes de este bloque. Solo dos cosas lo reviven de verdad:

- **🪶 Pluma de Fénix** (Consumible, Épico, 450 Oro): revive con **30%** de
  Vida máxima. Usable **dentro y fuera de combate** — al elegir objetivo, el
  juego solo te deja apuntar a caídos con este ítem (y solo a vivos con el
  resto de consumibles de curación).
- **Hechizos de resurrección** (`SpellRevive`, cuestan MP muy alto y ocupan el
  mismo costo CT que curar/hacer buff, 110): *Reliquia de Vida* (Mago Blanco,
  nivel 10, 35 MP, revive al 50%) y *Juramento de Luz* (Paladín, nivel 12,
  40 MP, revive al 70%) — ver [Hechizos](#hechizos).

**Morir tiene costo real:** un personaje caído al terminar el combate **no
recibe XP** y **no cuenta como divisor** al repartir la XP de la victoria
entre el party — la parte que le hubiera tocado se pierde, no se reparte
entre los demás. El Oro sí va igual al fondo común.

**Recuperación fuera de combate:** el evento *Campamento* de la exploración
(ver [Zonas y exploración](#zonas-y-exploración)) revive a cualquier caído con
**20%** de Vida además de curar a mitad de HP/MP a quienes siguen en pie —
una salida sin gastar una Pluma de Fénix si el party quedó arrasado.

---

## Elementos

7 elementos de combate: `Fire`, `Water`, `Ice`, `Earth`, `Wind`, `Dark`, `Light`.
Ningún elemento se queda sin una fortaleza ni sin una debilidad — `Light` y
`Dark` son un par mutuamente destructivo (x2.0 en ambas direcciones) y neutros
al resto.

```
                    Ataque →
Defensor ↓    Fire   Water   Ice    Earth   Wind   Dark   Light
──────────────────────────────────────────────────────────────
Fire          1.0    2.0     0.5    0.5     1.0    1.0    1.0
Water         0.5    1.0     2.0    1.0     2.0    1.0    1.0
Ice           2.0    0.5     1.0    2.0     0.5    1.0    1.0
Earth         2.0    1.0     0.5    1.0     2.0    1.0    1.0
Wind          1.0    0.5     2.0    2.0     1.0    1.0    1.0
Dark          1.0    1.0     1.0    1.0     1.0    1.0    2.0
Light         1.0    1.0     1.0    1.0     1.0    2.0    1.0
```

(Lectura: fila = elemento que **defiende**, columna = elemento que **ataca**.)

💥 x2.0 Súper efectivo · 🛡️ x0.5 Resistido · Ningún elemento tiene inmunidad
(x0.0) hoy — la única inmunidad histórica (Dark vs Dark) se retiró en el
Bloque 1 para que ningún enemigo Dark quedara inmune de facto.

La habilidad **Inspeccionar** (exclusiva de Mago Blanco y Paladín, ver
[Calidad de vida](#calidad-de-vida)) revela las debilidades elementales reales
de cualquier enemigo sin adivinar.

---

## Efectos de estado

Buffs, debuffs y daño-por-turno con duración limitada (en turnos), separados
por estadística:

| Efecto | Estadística afectada | Ejemplos de dónde aparece |
|---|---|---|
| Buff/Debuff Ataque Físico | Ataque Físico | *Grito de Guerra*, *Furia Berserker*, armas DebuffAttack |
| Buff/Debuff Ataque Mágico | Ataque Mágico | *Maldición Real*, *Maldición Debilitante*, Bendiciones elementales |
| Buff/Debuff Defensa Física | Defensa Física | *Piel Pétrea*, *Escamas Endurecidas*, armas DebuffDefense |
| Buff/Debuff Defensa Mágica | Defensa Mágica | *Escudo Sagrado*, *Fragmentación Helada*, *Sobrecarga* de Canalización Arcana |
| Buff/Debuff Velocidad | Velocidad | *Ventaja de Emboscada*, *Escarcha Ralentizante*, Bendición de Viento |
| Daño por turno (DoT) | HP directo | *Quemadura*, *Veneno de Sombra*, *Plaga Corrosiva* |
| Aturdimiento (Stun) | Impide actuar 1 turno | *Rugido Ensordecedor*, *Rugido Aterrador* |
| Regeneración de Maná | Maná al inicio de turno | Bono persistente "Buen Presagio" (compras en tienda/mercader) |
| Golpe sorpresa (Sigilo) | x2 daño en el próximo golpe | Bono persistente por explorar sin encontrar nada, o emboscar |

Un personaje que **cae en combate** (0 HP) pierde de inmediato todos sus
efectos de estado activos: mientras está caído nunca vuelve a tener su propio
turno, así que no hay quién les descuente la duración. Sin este vaciado, la
Quemadura o el Veneno que lo mataron seguirían "activos" y podrían volver a
matarlo apenas se le revive.

---

## Hechizos

### Kit inicial (Nivel 1) — ver tabla de [clases](#las-7-clases) arriba.

### Progresión por nivel (aprendizaje automático al subir de nivel)

| Clase | Nivel | Hechizo | Tipo |
|---|---|---|---|
| Warrior | 4 | Grito Intimidante | Debuff Def. Física |
| Warrior | 8 | Furia Berserker | Buff Ataque Físico |
| Warrior | 10 | Filo Sangriento ⚠️ | Riesgo/recompensa: daño físico x2, autoinfligido 15% HP |
| Rogue | 4 | Veneno de Sombra | DoT |
| Rogue | 8 | Emboscada Letal | Daño |
| Rogue | 10 | Todo o Nada 🎲 | Apuesta: 50% daño triple / 50% fallo total |
| Paladín | 4 | Bendición Mayor | Buff Def. Física |
| Paladín | 8 | Resplandor Divino | Curación |
| Paladín | 8 | Juicio Colectivo 🌐 | Daño en Área (~60% potencia a toda la oleada) |
| Paladín | 12 | Juramento de Luz ✝️ | Resurrección (revive con 70% HP) |
| Mago Blanco | 4 | Escudo Sagrado | Buff Def. Mágica |
| Mago Blanco | 8 | Restauración Total | Curación |
| Mago Blanco | 10 | Reliquia de Vida ✝️ | Resurrección (revive con 50% HP) |
| Mago Negro | 4 | Corriente Oceánica | Daño (Water) |
| Mago Negro | 6 | Bola de Fuego | Daño (Fire) — escala desde *Chispa de Fuego* |
| Mago Negro | 8 | Lluvia de Meteoros 🌐 | Daño en Área (Fire) |
| Mago Negro | 10 | Infierno | Daño (Fire) — tope de la progresión de Fuego |
| Mago Negro | 12 | Canalización Arcana ⚠️ | Riesgo/recompensa: daño enorme, Def. Mágica a 0 por 2 turnos |
| Nigromante | 4 | Plaga Corrosiva | DoT |
| Nigromante | 6 | Plaga Extendida 🌐 | DoT en Área |
| Nigromante | 8 | Absorción Vital | Drenaje |
| Nigromante | 10 | Pacto Oscuro ⚠️ | Riesgo/recompensa: convierte HP en MP (2:1) |
| Cazador | 4 | Trampa de Raíces | Debuff Def. Física |
| Cazador | 8 | Vendaval Cortante | Daño (Wind) |

Los hechizos marcados ⚠️ tienen un costo táctico real más allá del Maná; 🎲
tiene un resultado aleatorio de todo o nada; 🌐 golpea a toda la oleada
enemiga viva a la vez (a menor potencia por objetivo); ✝️ revive a un aliado
caído (ver [Muerte y resurrección](#muerte-y-resurrección)). El daño/curación real de
un hechizo es **Ataque Mágico efectivo + Poder del hechizo**, así que escala
con tu clase y tu equipo, no solo con el hechizo en sí.

### Grimorios

Cada clase tiene un Grimorio disponible en la sección "Grimorios" de la tienda:
comprarlo y usarlo desde el inventario enseña permanentemente uno de los
hechizos de la progresión de arriba sin esperar a subir de nivel. Un grimorio
de otra clase no puede usarse.

---

## Talentos

Al subir de nivel, tu Vida y Maná máximos crecen automáticamente (con curación
completa incluida). Para el resto, eliges 1 de 3 talentos ofrecidos al azar de
este pool, cada uno en un nivel de potencia (**Base / Plus (+) / Extra Plus
(++)**):

| Talento | Efecto | Base | Plus | Extra Plus | Restricción |
|---|---|---|---|---|---|
| Fuerza Bruta | Ataque Físico | +6 | +10 | +15 | Universal |
| Mente Arcana | Ataque Mágico | +6 | +10 | +15 | Universal |
| Piel de Acero | Defensa Física | +5 | +9 | +14 | Universal |
| Barrera Mística | Defensa Mágica | +5 | +9 | +14 | Universal |
| Vitalidad | Vida Máxima (cura completa) | +25 | +45 | +70 | Universal |
| Pozo de Maná | Maná Máximo (restaura completo) | +15 | +28 | +45 | Universal |
| Paso Veloz | Velocidad | +3 | +5 | +8 | Universal |
| Sed de Sangre | Robavida permanente en ataques físicos | +5% | +9% | +14% | Universal |
| Pies Ligeros | Bonus permanente a probabilidad de huir | +8% | +15% | +25% | Universal |
| Segundo Impulso | Cura % de Vida máx. bajo 25% HP (1×/combate) | +20% | +30% | +45% | Universal |
| Botín Afortunado | Oro extra obtenido en combate | +25% | +40% | +60% | Universal |
| Golpe Oportunista | Fractura gratis si el objetivo ya tiene un DoT | +6 | +10 | +15 | Rogue |
| Contraataque | Probabilidad de devolver el daño físico recibido | 30% | 45% | 60% | Warrior |
| Llama Persistente | Turnos extra de duración a tus efectos de estado | +1 | +2 | +3 | Mago Negro |
| Cosecha | Maná recuperado al derrotar a un enemigo | +8 | +14 | +22 | Nigromante |

Normalmente las 3 opciones son tier **Base**, con una chance baja por opción de
salir potenciadas (**Base 85% / Plus 12% / Extra Plus 3%**). En niveles
**múltiplos de 5** las 3 opciones son **Plus**; en **múltiplos de 10**, las 3
son **Extra Plus**. Un mismo talento puede volver a ofrecerse en niveles
futuros y sus bonos se acumulan. Sed de Sangre se acumula con el Lifesteal de
arma; Pies Ligeros se suma al 40% base de huida (tope 95%).

---

## Disparadores de combate

Además de los talentos, algunos efectos reaccionan a un evento puntual del
turno (probabilidad + límite de usos por combate) en vez de sumar un número
fijo: el "Segundo Impulso" de arriba, "Contraataque" y "Golpe Oportunista" son
disparadores; todo personaje también trae de fábrica un pequeño ejemplo de
disparador de inicio de turno, de daño recibido y de enemigo derrotado, base
sobre la que se construyen los talentos-truco.

---

## Ítems

### Armas (catálogo de tienda)

| Arma | Bonus Atq. Físico | Elemento | Efecto | Rareza | Precio |
|---|---|---|---|---|---|
| Espada Corta | +12 | — | — | Común | 60 |
| Gran Espada de Hierro | +25 | — | — | Común | 120 |
| Espada Flamante | +20 | Fire | — | Raro | 150 |
| Martillo de Escarcha | +18 | Water | Debuff Atq. Físico -4 | Raro | 160 |
| Daga Ácida | +12 | Earth | Debuff Def. Física -3 | Común | 110 |
| Báculo Arcano | +8 | — | ✨ BoostMagic +15 | Raro | 140 |
| Vara Encantada | +10 | — | ✨ BoostMagic +22 | Raro | 200 |
| Hoja Sangrienta | +15 | Dark | 🩸 Lifesteal 20% | Épico | 180 |
| Arco Tormenta | +16 | Wind | 🌀 DrainMP +5 | Raro | 170 |
| Hacha Colosal | +28 | — | — | Raro | 220 |

### Armaduras

| Armadura | Bonus Def. Física | Efecto | Rareza | Precio |
|---|---|---|---|---|
| Armadura de Cuero | +5 | — | Común | 40 |
| Escudo de Roble | +7 | — | Común | 65 |
| Malla de Hierro | +10 | — | Común | 100 |
| Túnica de Mago | +3 | ✨ BoostMagic +8 | Raro | 130 |
| Manto Sagrado | +8 | 🌀 Def. Mágica +10 | Raro | 170 |
| Escamas de Dragón | +15 | — | Épico | 250 |
| Placa del Guardián | +20 | — | Épico | 300 |

### Accesorios (tercer slot de equipo)

| Accesorio | Efecto | Rareza | Precio |
|---|---|---|---|
| Botas Veloces | 🏃 Velocidad +6 | Común | 120 |
| Anillo del Mercader | 🍀 Oro +20% | Común | 130 |
| Amuleto de Regeneración | 💚 Regeneración +8 HP/turno | Raro | 140 |
| Anillo de Escamas de Hielo | 🌀 Resistencia Ice -30% daño | Raro | 150 |

### Consumibles

| Consumible | Efecto | Precio |
|---|---|---|
| Poción de Vida | Restaura 30 Vida | 20 |
| Super Poción | Restaura 80 Vida | 50 |
| Poción Suprema | Restaura 150 Vida | 130 |
| Elixir de Maná | Restaura 20 Maná | 25 |
| Gran Elixir Maná | Restaura 50 Maná | 60 |

### Consumibles tácticos

| Consumible | Efecto | Precio |
|---|---|---|
| Antídoto | Limpia todos los efectos de daño continuo activos | 25 |
| Elixir de Concentración | +6 Atq. Mágico durante 3 turnos | 45 |
| Tónico de Hierro | +6 Def. Física durante 3 turnos | 40 |
| Piedra de Retirada | Huida garantizada del combate al usarse | 60 |
| 🪶 Pluma de Fénix (Épico) | Revive a un aliado caído con 30% de Vida máx. | 450 |

### Legendarios (solo caen de jefes, nunca en tienda)

| Ítem | Tipo | Efecto | Fuente |
|---|---|---|---|
| Colmillo del Dragón Carmesí | Arma (Fire) | 🩸 Lifesteal 15% | Botín del Gran Dragón Carmesí (~30%) |
| Corazón del Leviatán | Accesorio | 🌀 Resistencia Water -50% daño | Botín del Leviatán de las Profundidades (~30%) |

Los efectos de arma/armadura/accesorio se activan automáticamente al llevarlos
equipados; no hace falta nada especial para usarlos.

---

## Bestiario

Cada enemigo elige uno de sus movimientos al azar por turno según su peso
relativo; ~15% de las veces aparece como variante **Élite** (prefijo
"Veterano", +50% en todas sus estadísticas y recompensas, +1 movimiento extra
de refuerzo táctico).

| Enemigo | Elemento | Movimientos |
|---|---|---|
| Goblin del Bosque | Earth | Mordisco (Físico) · Lanza Piedras (Mágico) |
| Esqueleto Guerrero | Dark | Tajo Óseo (Físico) · Toque Espectral (Debuff Atq. Físico) |
| Orco Brutal | — | Golpe Brutal (Físico) · Grito de Guerra Orco (Buff Atq. Físico) |
| Demonio de Fuego | Fire | Garra Ardiente (Físico) · Bola de Fuego (Mágico) · Quemadura (DoT) |
| Espectro de Hielo | Water | Golpe Fantasmal (Físico) · Ráfaga Helada (Mágico) · Escarcha Debilitante (Debuff Def. Física) |
| Gólem de Piedra | Earth | Puño de Piedra (Físico) · Piel Pétrea (Buff Def. Física) |
| Halcón de Tormenta | Wind | Picotazo (Físico) · Ráfaga Cortante (Mágico) |
| Mago Arcano Oscuro | Dark | Golpe de Báculo (Físico) · Rayo Oscuro (Mágico) · Maldición Debilitante (Debuff Atq. Mágico) |
| Sacerdote Corrupto | Dark | Golpe de Báculo Profano (Físico) · Rayo de Sombra (Mágico) · Plegaria Corrupta (se cura) |
| Nigromante Menor | Dark | Toque Marchito (Físico) · Descarga Umbría (Mágico) · Invoca a un Esbirro Óseo |
| Tortuga Acorazada | Earth | Embestida Lenta (Físico) · Caparazón de Piedra (Buff Def. Física) · Muro Mágico (Buff Def. Mágica) |
| Hechicero de Cristal | Ice | Latigazo de Escarcha (Físico) · Lanza de Hielo (Mágico) · Fragmentación Helada (Debuff Def. Mágica) |
| Elemental de Escarcha | Ice | Golpe Congelante (Físico) · Ventisca (Mágico) · Escarcha Ralentizante (Debuff Velocidad) |
| Guardián de Luz | Light | Golpe Radiante (Físico) · Juicio de Luz (Mágico) · Aura Protectora (Buff Def. Física) |

Los enemigos comunes se generan al nivel promedio del party y, fuera de una
emboscada, un ~30% de los combates es una oleada de 2 en vez de 1v1. Muchos
sueltan botín propio (armas, pociones, armaduras) además del Oro y XP fijos.

Vida, Ataque y Defensa escalan con el nivel del enemigo, pero la **Velocidad
es un rasgo fijo** de cada especie (rango 6-18 en enemigos comunes, 10-16 en
jefes) — no sube con el nivel. Antes sí escalaba, y eso convertía a cualquier
enemigo de nivel alto en una máquina de turnos bajo CTB (ver
[El sistema de 4 estadísticas + Velocidad](#el-sistema-de-4-estadísticas--velocidad)).

---

## Jefes multifase

Se eligen libremente desde **"Enfrentar a un Jefe"** en el menú principal —
nunca aparecen durante la exploración. Cada uno se construye siempre a su
**nivel recomendado** fijo (no al del party), así que la dificultad mostrada es
real, y pelean siempre en solitario contra el party completo (hasta 4). El
menú muestra, además del nivel, una **pista de composición recomendada**: en
varios jefes, ciertas composiciones de party no pueden ganar por diseño, sin
importar cuánto se grindee.

| Jefe | Elemento | Nivel recomendado | Perfil | Composición recomendada |
|---|---|---|---|---|
| Gólem Primigenio | Earth | 2 | Tanque lento, buen primer jefe | Cualquiera — pensado para probar al party por primera vez |
| Rey de los Huesos | Dark | 4 | Híbrido físico/mágico, se regenera al 65% HP | Magia de Luz (Paladín o Mago Blanco); sin ella se cura más rápido de lo que se le hace daño |
| Coloso de Tormenta | Wind | 6 | Rápido y agresivo, daño sostenido brutal | Curación cada ronda (Mago Blanco o Paladín); sin ella el desgaste acaba con el party |
| Leviatán de las Profundidades | Water | 8 | Muralla física casi impenetrable, ofensiva mágica pesada | Daño mágico (Mago Negro, Nigromante o Mago Blanco); un party solo físico no lo raspa |
| Gran Dragón Carmesí | Fire | 10 | Jefe final: físico → Aliento de Fuego → furia con Aturdimiento | Daño sostenido + curación constante (Mago Blanco o Paladín) |

Todos tienen **resistencia parcial** a efectos de estado (entre 50% y 70% de
duración según el jefe) — nunca inmunidad total, así que el control y el
soporte siguen aportando, solo que menos. Cada jefe suelta al menos un
Grimorio de clase en su botín; el Leviatán y el Dragón tienen además una
probabilidad de soltar su propio ítem Legendario (ver [Ítems](#ítems)).

**Consejo:** si un jefe te resulta imposible, revisa la pista de composición
del menú antes de gastar más tiempo grindeando — puede que el problema no sea
el nivel, sino la falta de un elemento o rol concreto en el party.

---

## Misiones

Se otorgan automáticamente a cada personaje al crearlo:

| Misión | Objetivo | Recompensa |
|---|---|---|
| Cazador de Goblins | Derrotar 3× Goblin del Bosque | 50 Oro + Poción de Vida |
| Exterminador | Derrotar 5 enemigos (cualquiera) | 80 Oro |
| El Acecho del Esqueleto | Derrotar 2× Esqueleto Guerrero | 40 Oro + Elixir de Maná |
| El Desafío del Dragón | Derrotar al Gran Dragón Carmesí | 200 Oro + Escamas de Dragón |

El progreso se actualiza automáticamente al ganar combates (contando a todos
los miembros del party que participaron); las recompensas se reclaman
manualmente desde "Ver Misiones" en el menú principal, y van al fondo común del
party.

---

## Zonas y exploración

Antes de explorar eliges un **bioma**: cada uno restringe qué enemigos comunes
pueden aparecer, así que conviene preparar equipo elemental acorde.

| Zona | Nivel recomendado | Enemigos temáticos |
|---|---|---|
| Bosque | 1 | Goblin del Bosque, Orco Brutal, Halcón de Tormenta |
| Cripta | 3 | Esqueleto Guerrero, Nigromante Menor, Sacerdote Corrupto |
| Volcán | 5 | Demonio de Fuego, Gólem de Piedra |
| Glaciar | 6 | Espectro de Hielo, Hechicero de Cristal, Elemental de Escarcha |
| Abismo | 8 | Mago Arcano Oscuro, Nigromante Menor, Tortuga Acorazada |
| Santuario | 7 | Guardián de Luz, Tortuga Acorazada |

La opción "Explorar Mazmorra" del menú principal tiene 11 resultados posibles
dentro de la zona elegida:

| Resultado | Probabilidad | Qué pasa |
|---|---|---|
| Combate | 40% | 1v1 (70%) o una oleada de 2 (30%), del pool de la zona |
| Emboscada | 8% | Combate donde los enemigos actúan primero en la primera ronda |
| Encontrar Oro | 10% | Oro aleatorio, más alto cuanto mayor el nivel promedio del party |
| Encontrar Objeto | 8% | Poción de Vida o Elixir de Maná al azar |
| Trampa | 7% | Daño directo a un miembro al azar del party |
| Mercader Ambulante | 5% | Mini-tienda con 2 objetos aleatorios del catálogo |
| Santuario Elemental | 8% | Elige 1 de 3 altares elementales; bendición persistente para el próximo combate |
| Campamento | 6% | Acampar cura la mitad de Vida/Maná pero arriesga (20%) una emboscada nocturna; o seguir de largo |
| Cofre Cerrado | 5% | Forzarlo (65% de éxito) da un objeto; si falla, salta una trampa |
| Viajero Herido | 2% | Ayudarlo cuesta una Poción de Vida a cambio de Oro; ignorarlo no cuesta nada |
| Nada | 1% | Sin efecto directo, pero el party gana [Sigilo]: doble daño en el primer golpe del próximo combate |

Al entrar a una zona (o al invocar a un jefe) se muestra una breve animación de
carga mientras el juego arma la oleada en segundo plano.

---

## Economía y tienda

- Comprar ítems del catálogo consume el oro del party; venderlos desde la
  mochila da el **50% de su precio de compra**.
- Comprar cualquier cosa en la tienda principal o al mercader ambulante otorga
  el bono persistente **"Buen Presagio"**: regeneración de Maná durante los
  primeros 3 turnos del próximo combate.
- El oro y la XP de un combate se otorgan por cada enemigo derrotado (en una
  oleada, se suman todos); la XP repartida se multiplica por el bono de party
  pequeño (ver [Party y bono de XP](#party-y-bono-de-xp)).
- La sección "Grimorios" de la tienda vende un tomo por clase que enseña
  permanentemente uno de los hechizos de su progresión (ver [Hechizos](#hechizos)).
- El mercader ambulante de exploración usa el mismo catálogo que la tienda
  principal, solo que ofrece 2 objetos al azar en vez del catálogo completo.

---

## Calidad de vida

- **Inspeccionar** (exclusiva de Mago Blanco y Paladín): consume el turno y
  revela elemento, debilidades elementales, moveset completo, HP/MP y
  estadísticas del enemigo elegido — la recompensa a quien estudia el juego.
  La ficha queda guardada para siempre en el **Bestiario** (opción del menú
  principal), junto con el **nivel al que se vio**: como Vida/Ataque/Defensa
  siguen escalando con el nivel del enemigo (la Velocidad no, ver
  [El sistema de 4 estadísticas + Velocidad](#el-sistema-de-4-estadísticas--velocidad)),
  una ficha capturada a nivel bajo puede quedar desactualizada frente a la
  misma especie encontrada más adelante. Volver a Inspeccionar una especie ya
  conocida a un nivel **más alto** que el registrado actualiza la ficha; a un
  nivel igual o menor no aporta nada nuevo.
- **Comparar equipo antes de equipar:** al elegir un arma, armadura o
  accesorio nuevo desde el inventario o durante el combate, el juego muestra
  cómo cambiarían tus estadísticas relevantes antes de confirmar (ej.
  "Espada Flamante: Atq. Físico 22 → 32"), para decidir con la información ya
  en pantalla en vez de tener que equipar y comparar a ciegas.
- **Resumen de combate:** al cerrar cualquier combate (por victoria, derrota o
  huida) se imprime cuántos turnos duró, cuánto daño infligió y recibió cada
  miembro del party, y cuál fue el mejor golpe de todo el combate.
