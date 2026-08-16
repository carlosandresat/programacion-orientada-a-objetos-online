# Dockerfile (Bloque H, Semana 8) — despliega la sala de combate web de GoQuest como un único
# binario sin dependencias externas: el frontend del Bloque F ya va embebido con go:embed, y
# aquí se hornea también el pool de personajes del Bloque G, para que el contenedor no necesite
# ni volúmenes ni pasos manuales al arrancar. Contexto de build: este directorio (rpg-project/).

# ---------- etapa builder ----------
FROM golang:1.25-alpine AS builder
WORKDIR /src

# Cachear el descargado de módulos en su propia capa: solo se repite si go.mod/go.sum cambian.
COPY go.mod ./
RUN go mod download

COPY . .

# cmd/seed (Bloque G) genera saves/pool.json con personajes de nivel 10-12 -- el mismo comando
# que se correría a mano antes de la clase, pero reproducible en cada build de la imagen.
RUN go run ./cmd/seed

# CGO_ENABLED=0 para un binario estático que corra en la imagen alpine mínima de abajo sin
# depender de libc del builder.
RUN CGO_ENABLED=0 go build -o /out/server ./web

# ---------- etapa final ----------
FROM alpine:3.20
WORKDIR /app

COPY --from=builder /out/server ./server
COPY --from=builder /src/saves/pool.json ./saves/pool.json

# PORT es la variable que Render y Fly.io inyectan al desplegar (ver web/server.go); 8080 es
# solo el valor por defecto para correr el contenedor a mano. GOQUEST_SAVE_DIR no hace falta
# fijarla aquí: con WORKDIR /app, la ruta relativa "saves" que usa game/savefile.go ya apunta al
# pool horneado arriba.
ENV PORT=8080
EXPOSE 8080

CMD ["/app/server"]
