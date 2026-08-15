// ==================================================
// FRONTEND DE LA SALA DE COMBATE (Bloque F, Semana 8)
// ==================================================
// Cliente HTML/CSS/JS plano (sin frameworks, decisión ya cerrada en ROADMAP-SEMANA8.md) para
// la API del Bloque E. Todo el estado del combate vive en el servidor -- esta página solo
// dibuja lo que recibe de GET /api/state y manda la acción elegida a POST /api/action.
// Sincronización por polling: se pide el estado cada ~1s, tal como fijan las "Decisiones ya
// cerradas".

const POLL_INTERVAL_MS = 1000;

// session identifica el asiento de este navegador en la sala. Se guarda en sessionStorage
// para sobrevivir a una recarga de página sin perder el token (cada pestaña/dispositivo tiene
// su propio sessionStorage, así que no se pisa entre estudiantes).
const session = {
  token: sessionStorage.getItem("gq_token") || null,
  myCharacter: sessionStorage.getItem("gq_character") || null,
  myClass: sessionStorage.getItem("gq_class") || null,
  isHost: sessionStorage.getItem("gq_isHost") === "1",
};

function persistSession() {
  sessionStorage.setItem("gq_token", session.token || "");
  sessionStorage.setItem("gq_character", session.myCharacter || "");
  sessionStorage.setItem("gq_class", session.myClass || "");
  sessionStorage.setItem("gq_isHost", session.isHost ? "1" : "0");
}

function resetSession() {
  session.token = null;
  session.myCharacter = null;
  session.myClass = null;
  session.isHost = false;
  persistSession();
  showScreen("screen-select");
}

// Estado local de la selección de acción en curso (Bloque F.3: botones + selección de
// objetivo). Se resetea cada vez que se manda una acción o se vuelve atrás.
let actionMode = null;
let pendingSpellIndex = null;
let pendingItemIndex = null;

function resetActionSelection() {
  actionMode = null;
  pendingSpellIndex = null;
  pendingItemIndex = null;
}

// ==================================================
// Cliente HTTP
// ==================================================

async function handleJSON(res) {
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Error HTTP ${res.status}`);
  }
  return data;
}

async function postJSON(url, body) {
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  return handleJSON(res);
}

const API = {
  pool: () => fetch("/api/pool").then(handleJSON),
  join: (poolIndex, playerName) => postJSON("/api/join", { poolIndex, playerName }),
  start: (token, boss) => postJSON("/api/start", { token, boss: boss || "" }),
  state: (token) => fetch("/api/state?token=" + encodeURIComponent(token)).then(handleJSON),
  action: (token, action) => postJSON("/api/action", Object.assign({ token }, action)),
};

// ==================================================
// Utilidades de UI
// ==================================================

function showScreen(id) {
  document.querySelectorAll(".screen").forEach((el) => el.classList.add("hidden"));
  document.getElementById(id).classList.remove("hidden");
}

let errorTimer = null;
function showError(msg) {
  const toast = document.getElementById("error-toast");
  toast.textContent = msg;
  toast.classList.remove("hidden");
  clearTimeout(errorTimer);
  errorTimer = setTimeout(() => toast.classList.add("hidden"), 4000);
}

function pct(current, max) {
  if (max <= 0) return 0;
  return Math.max(0, Math.min(100, Math.round((current * 100) / max)));
}

function escapeHtml(text) {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}

function myPartyIndex(view) {
  return (view.party || []).findIndex((m) => m.name === session.myCharacter);
}

// ==================================================
// Pantalla 1: elegir personaje del pool
// ==================================================

async function refreshPool() {
  try {
    const data = await API.pool();
    renderPool(data.characters || []);
  } catch (e) {
    showError(e.message);
  }
}

function renderPool(characters) {
  const list = document.getElementById("pool-list");
  list.innerHTML = "";
  characters.forEach((c) => {
    const card = document.createElement("div");
    card.className = "card" + (c.taken ? " taken" : " selectable");
    card.innerHTML =
      `<h3>${escapeHtml(c.name)}</h3><p>${escapeHtml(c.class)} · Nivel ${c.level}</p>` +
      (c.taken ? '<span class="tag">Ocupado</span>' : "");
    if (!c.taken) {
      card.addEventListener("click", () => joinAs(c.index));
    }
    list.appendChild(card);
  });
}

async function joinAs(poolIndex) {
  const name = document.getElementById("player-name").value.trim();
  try {
    const res = await API.join(poolIndex, name);
    session.token = res.token;
    session.isHost = res.isHost;
    session.myCharacter = res.character;
    session.myClass = res.class;
    persistSession();
    resetActionSelection();
    showScreen("screen-lobby");
    tick();
  } catch (e) {
    showError(e.message);
  }
}

// ==================================================
// Pantalla 2: sala de espera
// ==================================================

function renderLobby(view) {
  document.getElementById("lobby-my-character").textContent =
    `${session.myCharacter} (${session.myClass})`;

  const list = document.getElementById("seat-list");
  list.innerHTML = "";
  (view.seats || []).forEach((s) => {
    const card = document.createElement("div");
    card.className = "card" + (s.isYou ? " you" : "");
    card.innerHTML = `
      <h3>${escapeHtml(s.character)}</h3>
      <p>${escapeHtml(s.class)}</p>
      <p>${escapeHtml(s.playerName)}${s.isHost ? " 👑 anfitrión" : ""}</p>
    `;
    list.appendChild(card);
  });

  const btnStart = document.getElementById("btn-start");
  const waitMsg = document.getElementById("lobby-wait-msg");
  if (session.isHost) {
    btnStart.classList.remove("hidden");
    waitMsg.classList.add("hidden");
  } else {
    btnStart.classList.add("hidden");
    waitMsg.classList.remove("hidden");
  }
}

document.getElementById("btn-start").addEventListener("click", async () => {
  try {
    await API.start(session.token, "");
    tick();
  } catch (e) {
    showError(e.message);
  }
});

// ==================================================
// Pantalla 3: combate
// ==================================================

function renderCombat(view) {
  document.getElementById("boss-info").textContent = `🐉 ${view.boss}  ·  Acción ${view.actionCount || 0}`;

  const order = document.getElementById("turn-order");
  const chips = (view.turnOrder || [])
    .map((name, i) => `<span class="turn-chip${i === 0 ? " current" : ""}">${escapeHtml(name)}</span>`)
    .join("");
  order.innerHTML = `<h3>Orden de turno (CTB)</h3><div class="turn-row">${chips}</div>`;

  renderParty(view);
  renderEnemies(view);
  renderLog(document.getElementById("log-list"), view.log || []);

  const waitMsg = document.getElementById("waiting-turn-msg");
  const panel = document.getElementById("action-panel");
  if (view.yourTurn) {
    waitMsg.classList.add("hidden");
    panel.classList.remove("hidden");
    renderActionPanel(view);
  } else {
    panel.classList.add("hidden");
    waitMsg.classList.remove("hidden");
    waitMsg.textContent = `Esperando el turno de ${view.turn}…`;
  }
}

function renderParty(view) {
  const panel = document.getElementById("party-panel");
  panel.innerHTML = "<h3>Party</h3>";
  (view.party || []).forEach((m) => {
    const fallen = m.hp <= 0;
    const card = document.createElement("div");
    card.className =
      "combatant-card" +
      (m.name === view.turn ? " active-turn" : "") +
      (fallen ? " fallen" : "");
    const statusChips = (m.statusEffects || [])
      .map((se) => `<span class="status-chip">${escapeHtml(se.name)} (${se.remaining})</span>`)
      .join("");
    card.innerHTML = `
      <div class="combatant-name">${escapeHtml(m.name)}${fallen ? " 💀 [CAÍDO]" : ""}${m.name === session.myCharacter ? " (tú)" : ""}</div>
      <div class="bar hp"><div class="bar-fill" style="width:${pct(m.hp, m.maxHP)}%"></div><span>${m.hp}/${m.maxHP} HP</span></div>
      <div class="bar mp"><div class="bar-fill" style="width:${pct(m.mp, m.maxMP)}%"></div><span>${m.mp}/${m.maxMP} MP</span></div>
      <div class="status-list">${statusChips}</div>
    `;
    panel.appendChild(card);
  });
}

function renderEnemies(view) {
  const panel = document.getElementById("enemy-panel");
  panel.innerHTML = "<h3>Enemigos</h3>";
  (view.enemies || []).forEach((e) => {
    const card = document.createElement("div");
    card.className =
      "combatant-card enemy" + (!e.alive ? " fallen" : "") + (e.name === view.turn ? " active-turn" : "");

    let statsHtml = '<p class="unknown">Stats y moveset desconocidos — ¡Inspecciónalo!</p>';
    if (e.known && e.stats) {
      statsHtml = `
        <p>Atq. Físico ${e.stats.physicalAttack} · Atq. Mágico ${e.stats.magicAttack}</p>
        <p>Def. Física ${e.stats.physicalDefense} · Def. Mágica ${e.stats.magicDefense}</p>
        <p>Velocidad ${e.stats.speed}</p>
      `;
    }

    card.innerHTML = `
      <div class="combatant-name">${escapeHtml(e.name)}${!e.alive ? " 💀" : ""}</div>
      <p class="element">Elemento: ${escapeHtml(e.element)}</p>
      <div class="bar hp"><div class="bar-fill" style="width:${pct(e.hp, e.maxHP)}%"></div><span>${e.hp}/${e.maxHP} HP</span></div>
      ${statsHtml}
    `;
    panel.appendChild(card);
  });
}

function renderLog(container, events) {
  container.innerHTML = events
    .slice(-40)
    .map((ev) => {
      let cls = "log-line";
      if (ev.damage) cls += ev.dealtByAlly ? " dmg-out" : " dmg-in";
      return `<div class="${cls}">${escapeHtml(ev.message)}</div>`;
    })
    .join("");
  container.scrollTop = container.scrollHeight;
}

// -- Panel de acción: botones -> selección de objetivo -> envío --

function backButton() {
  return '<button id="btn-back" class="back-btn">← Volver</button>';
}

function wireBack(view) {
  const btn = document.getElementById("btn-back");
  if (btn) {
    btn.addEventListener("click", () => {
      pendingSpellIndex = null;
      pendingItemIndex = null;
      actionMode = null;
      renderActionPanel(view);
    });
  }
}

async function sendAction(action) {
  resetActionSelection();
  try {
    await API.action(session.token, action);
  } catch (e) {
    showError(e.message);
  }
  tick();
}

const ENEMY_TARGET_SPELLS = ["Damage", "Debuff", "DoT", "Drain", "RiskyPhysical", "RiskyMagic", "Gamble"];

function renderActionPanel(view) {
  const panel = document.getElementById("action-panel");
  const myIdx = myPartyIndex(view);
  const me = view.party[myIdx];
  if (!me) {
    panel.innerHTML = "";
    return;
  }

  if (actionMode === null) {
    panel.innerHTML = `
      <h3>Tu turno</h3>
      <div class="action-buttons">
        <button data-mode="attack">⚔️ Atacar</button>
        <button data-mode="spell">🔮 Hechizo</button>
        <button data-mode="item">🎒 Objeto</button>
        <button data-mode="swapWeapon">🗡️ Cambiar arma</button>
        <button data-mode="swapArmor">🛡️ Cambiar armadura</button>
        <button data-mode="inspect">🔍 Inspeccionar</button>
        <button data-mode="flee">🏃 Huir</button>
      </div>
    `;
    panel.querySelectorAll("button[data-mode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const mode = btn.dataset.mode;
        if (mode === "flee") {
          sendAction({ kind: "flee", enemyTargetIndex: -1, allyTargetIndex: -1, spellIndex: -1, itemIndex: -1 });
          return;
        }
        actionMode = mode;
        renderActionPanel(view);
      });
    });
    return;
  }

  if (actionMode === "attack" || actionMode === "inspect") {
    panel.innerHTML =
      `<h3>${actionMode === "attack" ? "Elige objetivo" : "Elige a quién inspeccionar"}</h3>` +
      '<div class="target-list" id="target-list"></div>' +
      backButton();
    const list = panel.querySelector("#target-list");
    (view.enemies || []).forEach((e, i) => {
      if (!e.alive) return;
      const b = document.createElement("button");
      b.textContent = `${e.name} (${e.hp}/${e.maxHP} HP)`;
      b.addEventListener("click", () =>
        sendAction({ kind: actionMode, enemyTargetIndex: i, allyTargetIndex: -1, spellIndex: -1, itemIndex: -1 })
      );
      list.appendChild(b);
    });
    wireBack(view);
    return;
  }

  if (actionMode === "spell") {
    renderSpellMode(view, panel, me);
    return;
  }

  if (actionMode === "item") {
    renderItemMode(view, panel);
    return;
  }

  if (actionMode === "swapWeapon" || actionMode === "swapArmor") {
    const wantCategory = actionMode === "swapWeapon" ? "Weapon" : "Armor";
    const items = (view.bag || []).filter((it) => it.category === wantCategory);
    panel.innerHTML =
      `<h3>Elige ${wantCategory === "Weapon" ? "un arma" : "una armadura"}</h3>` +
      '<div class="target-list" id="item-list"></div>' +
      backButton();
    const list = panel.querySelector("#item-list");
    if (items.length === 0) list.innerHTML = "<p>No tienes ninguno en la mochila.</p>";
    items.forEach((it) => {
      const b = document.createElement("button");
      b.textContent = it.name;
      b.addEventListener("click", () =>
        sendAction({ kind: actionMode, itemIndex: it.index, enemyTargetIndex: -1, allyTargetIndex: -1, spellIndex: -1 })
      );
      list.appendChild(b);
    });
    wireBack(view);
  }
}

function renderSpellMode(view, panel, me) {
  if (pendingSpellIndex === null) {
    panel.innerHTML = "<h3>Elige un hechizo</h3>" + '<div class="target-list" id="spell-list"></div>' + backButton();
    const list = panel.querySelector("#spell-list");
    const spells = me.spells || [];
    if (spells.length === 0) list.innerHTML = "<p>No conoces ningún hechizo todavía.</p>";
    spells.forEach((s, i) => {
      const b = document.createElement("button");
      b.disabled = me.mp < s.mpCost;
      b.textContent = `${s.name} (${s.mpCost} MP)`;
      b.addEventListener("click", () => {
        pendingSpellIndex = i;
        renderActionPanel(view);
      });
      list.appendChild(b);
    });
    wireBack(view);
    return;
  }

  const spell = me.spells[pendingSpellIndex];

  // Área o auto-objetivo (HPToMP siempre se lanza sobre uno mismo): no hace falta elegir.
  if (spell.targetsAll || spell.spellType === "HPToMP") {
    sendAction({ kind: "spell", spellIndex: pendingSpellIndex, enemyTargetIndex: -1, allyTargetIndex: -1, itemIndex: -1 });
    return;
  }

  if (ENEMY_TARGET_SPELLS.includes(spell.spellType)) {
    panel.innerHTML =
      `<h3>Elige objetivo para ${spell.name}</h3>` + '<div class="target-list" id="target-list"></div>' + backButton();
    const list = panel.querySelector("#target-list");
    (view.enemies || []).forEach((e, i) => {
      if (!e.alive) return;
      const b = document.createElement("button");
      b.textContent = `${e.name} (${e.hp}/${e.maxHP} HP)`;
      b.addEventListener("click", () =>
        sendAction({ kind: "spell", spellIndex: pendingSpellIndex, enemyTargetIndex: i, allyTargetIndex: -1, itemIndex: -1 })
      );
      list.appendChild(b);
    });
    wireBack(view);
    return;
  }

  // Heal / Buff / Revive: objetivo aliado. Revive solo puede elegir caídos, el resto vivos.
  const wantFallen = spell.spellType === "Revive";
  panel.innerHTML =
    `<h3>Elige objetivo para ${spell.name}</h3>` + '<div class="target-list" id="target-list"></div>' + backButton();
  const list = panel.querySelector("#target-list");
  const candidates = (view.party || []).filter((m) => (m.hp <= 0) === wantFallen);
  if (candidates.length === 0) {
    list.innerHTML = `<p>${wantFallen ? "No hay ningún aliado caído." : "No hay aliados vivos disponibles."}</p>`;
  }
  (view.party || []).forEach((m, i) => {
    const fallen = m.hp <= 0;
    if (fallen !== wantFallen) return;
    const b = document.createElement("button");
    b.textContent = `${m.name} (${m.hp}/${m.maxHP} HP)`;
    b.addEventListener("click", () =>
      sendAction({ kind: "spell", spellIndex: pendingSpellIndex, allyTargetIndex: i, enemyTargetIndex: -1, itemIndex: -1 })
    );
    list.appendChild(b);
  });
  wireBack(view);
}

function renderItemMode(view, panel) {
  const bag = view.bag || [];
  const consumables = bag.filter((it) => it.category === "Consumable");

  if (pendingItemIndex === null) {
    panel.innerHTML = "<h3>Elige un objeto</h3>" + '<div class="target-list" id="item-list"></div>' + backButton();
    const list = panel.querySelector("#item-list");
    if (consumables.length === 0) list.innerHTML = "<p>No hay objetos usables en la mochila.</p>";
    consumables.forEach((it) => {
      const b = document.createElement("button");
      b.textContent = it.name;
      b.addEventListener("click", () => {
        pendingItemIndex = it.index;
        renderActionPanel(view);
      });
      list.appendChild(b);
    });
    wireBack(view);
    return;
  }

  const item = bag.find((it) => it.index === pendingItemIndex);
  const wantFallen = item && item.effectType === "Revive";
  panel.innerHTML =
    `<h3>Elige objetivo para ${item ? item.name : "el objeto"}</h3>` +
    '<div class="target-list" id="target-list"></div>' +
    backButton();
  const list = panel.querySelector("#target-list");
  const candidates = (view.party || []).filter((m) => (m.hp <= 0) === wantFallen);
  if (candidates.length === 0) {
    list.innerHTML = `<p>${wantFallen ? "No hay ningún aliado caído." : "No hay aliados vivos disponibles."}</p>`;
  }
  (view.party || []).forEach((m, i) => {
    const fallen = m.hp <= 0;
    if (fallen !== wantFallen) return;
    const b = document.createElement("button");
    b.textContent = `${m.name} (${m.hp}/${m.maxHP} HP)`;
    b.addEventListener("click", () =>
      sendAction({ kind: "item", itemIndex: pendingItemIndex, allyTargetIndex: i, enemyTargetIndex: -1, spellIndex: -1 })
    );
    list.appendChild(b);
  });
  wireBack(view);
}

// ==================================================
// Pantalla 4: resultado
// ==================================================

const OUTCOME_TITLES = {
  victory: "🏆 ¡Victoria!",
  defeat: "💀 Derrota",
  fled: "🏃 El party huyó",
};

function renderResult(view) {
  document.getElementById("result-title").textContent = OUTCOME_TITLES[view.outcome] || "Combate terminado";

  let summary = `${view.actionCount || 0} acciones ejecutadas contra ${view.boss}.`;
  if (view.pendingLevelUps && view.pendingLevelUps.length > 0) {
    summary += ` Talentos pendientes por elegir: ${view.pendingLevelUps.join(", ")} (el anfitrión los asigna desde la consola).`;
  }
  document.getElementById("result-summary").textContent = summary;

  renderLog(document.getElementById("result-log"), view.log || []);
}

// ==================================================
// Bucle principal: polling + enrutado de pantallas
// ==================================================

function render(view) {
  if (!view.started) {
    showScreen("screen-lobby");
    renderLobby(view);
    return;
  }
  if (view.outcome && view.outcome !== "ongoing") {
    showScreen("screen-result");
    renderResult(view);
    return;
  }
  showScreen("screen-combat");
  renderCombat(view);
}

async function tick() {
  if (!session.token) {
    if (!document.getElementById("screen-select").classList.contains("hidden")) {
      await refreshPool();
    }
    return;
  }
  try {
    const view = await API.state(session.token);
    render(view);
  } catch (e) {
    showError(e.message);
    if (e.message.includes("token inválido")) {
      resetSession();
    }
  }
}

async function init() {
  if (session.token) {
    showScreen("screen-lobby");
  } else {
    showScreen("screen-select");
    await refreshPool();
  }
  tick();
  setInterval(tick, POLL_INTERVAL_MS);
}

init();
