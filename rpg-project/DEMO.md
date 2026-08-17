# DEMO.md — Guion de la demo en clase (Bloque H, Semana 8)

Objetivo: 4 estudiantes se enfrentan juntos a un jefe, cada uno desde su propio navegador,
usando la sala de combate web de GoQuest (Bloques D–G). Este documento trae los comandos
exactos para desplegar (**plan principal: nube**), el respaldo si algo falla en vivo
(**plan B: túnel**), y el guion de qué mostrar y en qué orden.

---

## 0. Antes de clase (obligatorio)

1. **Regenerar el pool de personajes** (Bloque G) para asegurarte de que `saves/pool.json`
   existe y trae personajes de nivel 10-12, no el `defaultPool()` de respaldo (nivel ~5):

   ```bash
   cd rpg-project
   go run ./cmd/seed
   ```

   El servidor imprime en su log cuál de los dos usó al arrancar — confírmalo antes de
   seguir:
   - `✅ Pool cargado desde saves\pool.json: 14 personaje(s).` → correcto (2 por clase).
   - `⚠️  No se encontró ...: uso el pool por defecto.` → falta correr el seed.

2. **Elegir un jefe apropiado para la demo.** `POST /api/start` sin `boss` autoselecciona el
   jefe cuyo `RecommendedLevel` esté más cerca del nivel promedio del party — con un pool de
   nivel 10-12 eso normalmente cae en el **Gran Dragón Carmesí** (nivel 10), que tiene mucha
   más Defensa de la que el daño físico de esos niveles perfora bien: en el ensayo de este
   bloque, los ataques básicos bajaban 1 punto de HP por golpe. Es jugable (el combate llega
   a su fin igual, con derrota si no se usan hechizos/objetos), pero **para una demo corta y
   vistosa conviene forzar un jefe más bajo** con el campo `boss` de `/api/start`, por
   ejemplo `"Coloso de Tormenta"` (nivel 6) — con él, 4 personajes de nivel 10-12 ganan en
   menos de 20 acciones. Nombres válidos: ver `models/boss.go` (`Gólem Primigenio`, `Rey de
   los Huesos`, `Coloso de Tormenta`, `Leviatán de las Profundidades`, `Gran Dragón Carmesí`).
   Esto es una nota de balance del juego, no un bug de despliegue — no hace falta tocar
   código para la clase, solo elegir bien el jefe al arrancar el combate.

3. **Compilar y ensayar localmente:**

   ```bash
   cd rpg-project
   go build -o rpg-server.exe ./web
   GOQUEST_SAVE_DIR=saves PORT=8080 ./rpg-server.exe
   ```

   Abre `http://localhost:8080` en **dos navegadores distintos** (o dos dispositivos),
   únete con dos personajes, inicia el combate desde el anfitrión (pidiendo explícitamente
   un jefe bajo, ver punto 2) y pelea hasta el final. Comprueba:
   - la fila "Orden de turno (CTB)" se ve y cambia cada acción;
   - el navegador a quien le toca ve los botones de acción; el otro ve "Esperando el turno
     de …";
   - si el que no tiene turno intenta actuar de todos modos (recargando y reenviando, o
     desde la consola del navegador), la API responde `409` con `"no es tu turno"`.

---

## 1. Plan principal: desplegar en Render

El repo trae `render.yaml` en la raíz (blueprint) y `rpg-project/Dockerfile`
(multi-stage: compila el binario y hornea `saves/pool.json` con `cmd/seed` durante el
build, así el contenedor final es un único binario + su pool, sin volúmenes).

1. Sube los cambios de esta semana a GitHub si no lo has hecho ya.
2. En https://dashboard.render.com/blueprints → **New Blueprint Instance** → conecta el
   repositorio → Render detecta `render.yaml` solo.
3. Render construye la imagen (usa `rootDir: rpg-project` y
   `dockerfilePath: ./Dockerfile` del blueprint) e inyecta `PORT` automáticamente —
   `web/server.go` ya lo lee.
4. Cuando el servicio quede "Live", copia la URL pública (`https://goquest-XXXX.onrender.com`)
   y compártela con los estudiantes.
5. **Repite el ensayo del paso 0.3 contra esa URL pública**, no solo en local — es el
   entorno real en el que van a entrar el día de la demo.

Nota sobre el plan gratuito de Render: el servicio se "duerme" tras un rato sin tráfico y
tarda unos segundos en despertar con la primera petición. Ábrelo tú un par de minutos antes
de que empiecen a unirse los estudiantes para que ya esté caliente.

Alternativa equivalente si prefieres Fly.io o Railway: ambos también construyen directo
desde `rpg-project/Dockerfile`; solo cambia el paso 2 (su propio flujo de conectar el repo).

---

## 2. Plan B: túnel local (si el despliegue falla en plena clase)

Sin cuenta, sin Docker, un solo comando extra sobre lo que ya usas para desarrollar:

```bash
cd rpg-project
GOQUEST_SAVE_DIR=saves PORT=8080 go run ./web
```

En otra terminal (requiere tener instalado [`cloudflared`](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/)):

```bash
cloudflared tunnel --url http://localhost:8080
```

`cloudflared` imprime una URL pública tipo `https://algo-al-azar.trycloudflare.com` —
compártela con los estudiantes. **Cambia en cada arranque**, así que si tienes que
reiniciar el servidor local a mitad de clase, vuelve a copiar y compartir el enlace nuevo.

---

## 3. Guion de la demo (qué proyectar y en qué orden)

1. **Lobby** — proyecta la URL, pide a 4 voluntarios que se unan desde sus propios
   celulares/laptops, cada uno eligiendo una clase distinta del pool. Señala en pantalla
   quién ya se sentó (columna "Sala de espera").
2. **El anfitrión inicia el combate.** Aparece la pantalla de combate para todos a la vez
   (polling cada ~1s, Bloque E).
3. **Fila de orden de turno (CTB, Bloque C.5)** — señálala explícitamente: es la
   previsualización que hace legible "quién actúa cuántas veces", el tema central del
   Bloque C.
4. **Bestiario ocultando información (Bloque A/E.7)** — antes de Inspeccionar, el jefe
   aparece como "Stats y moveset desconocidos"; usa el botón Inspeccionar de un estudiante y
   muestra cómo el resto de la sala ve la ficha revelarse también (el Bestiario es
   compartido por todo el party).
5. **Turno claramente marcado** — resalta que solo el navegador de quien tiene el turno
   muestra los botones de acción; el resto ve "Esperando a X…". Es la UX crítica del
   Bloque F.
6. **Resultado** — al ganar (o perder), la pantalla de resumen muestra acciones totales,
   daño repartido y quién dio el golpe más fuerte (`CombatLogger`, Semana 7).

---

## 4. Checklist de fallos comunes

- **"la sala ya tiene los 4 asientos ocupados"** — solo hay una sala global (el roadmap deja
  salas múltiples fuera de alcance esta semana, ver "A futuro" en `ROADMAP-SEMANA8.md`). Si
  se coló un quinto voluntario o alguien se unió por error, no hay forma de liberar un
  asiento desde la API: hay que reiniciar el servicio (ver el punto siguiente).
- **"el combate ya empezó, no se puede unir a la sala"** — el anfitrión le dio a "Iniciar
  combate" antes de tiempo. Mismo remedio: reiniciar el servicio para volver al lobby.
- **La sala no se reinicia sola.** No hay botón de "nueva partida" en el servidor: el estado
  vive en memoria de un único `*Room` (ver `web/room.go`). Para empezar de cero (otro grupo
  de 4, o repetir la demo), reinicia el proceso — en Render, el botón "Manual Deploy → Clear
  cache & deploy" o simplemente "Restart Service"; en local o túnel, `Ctrl+C` y volver a
  arrancar.
- **Puerto ocupado en local** — cambia `PORT` al arrancar:
  `PORT=8081 go run ./web`.
- **`⚠️  No se encontró ... pool.json`** en el log al arrancar — nadie corrió
  `go run ./cmd/seed` en esa máquina/imagen: la sala arranca igual pero con el
  `defaultPool()` de nivel ~5, mucho menos vistoso contra un jefe.
