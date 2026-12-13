/* Flux SSE depuis webui/server.go */
const es = new EventSource("/events");

/* Historique par génération : la clé est le numéro de génération. */
const snapshots = {};          // { gen: { stats, population } }
let latestGen = 0;
let currentIndividual = null; // fiche du meilleur individu (génome inclus)
let viewGen = null;            // génération affichée (null = temps réel)

const $ = (id) => document.getElementById(id);

es.addEventListener("connected", () => {
  $("conn").className = "badge badge-success";
  $("conn").textContent = "connecté";
});
es.onerror = () => {
  // /events absent (GitHub Pages : pas de Go derrière) : mode démo.
  // EventSource reconnecte indéfiniment sur 404 : on le ferme d'abord.
  if (demoStarted) return;
  demoStarted = true;
  es.close();
  startDemo();
};

let demoStarted = false;

/* --- Mode démo : rejeu d'un run archivé (publication statique) --- */
async function startDemo() {
  try {
    const res = await fetch("data/run.json");
    if (!res.ok) throw new Error("HTTP " + res.status);
    const events = await res.json();
    $("conn").className = "badge badge-ghost";
    $("conn").textContent = "démo · run archivé";
    for (const ev of events) dispatch(ev); // mêmes gestionnaires que le SSE
  } catch (err) {
    $("conn").className = "badge badge-error";
    $("conn").textContent = "hors ligne";
  }
}

// dispatch répartit un événement vers les gestionnaires de rendu. Partagé
// par le flux SSE temps réel et par le mode démo (run archivé, section 8).
function dispatch(ev) {
  switch (ev.type) {
    case "stats":      onStats(ev.payload); break;
    case "population": onPopulation(ev.payload); break;
    case "individual": onIndividual(ev.payload); break;
    case "derivation": onDerivation(ev.payload); break;
    case "immune":      onImmune(ev.payload); break;
    case "fragments":   onFragments(ev.payload); break;
  }
}

es.addEventListener("evogo", (e) => dispatch(JSON.parse(e.data)));

/* --- Stats : archive un snapshot, rafraîchit le slider --- */
function onStats(p) {
  latestGen = p.generation;
  snapshots[p.generation] = Object.assign(snapshots[p.generation] || {}, { stats: p });
  const r = $("range");
  r.max = latestGen;
  if (viewGen === null) { r.value = latestGen; renderGeneration(latestGen); }
}

function onPopulation(p) {
  latestGen = p.generation;
  snapshots[p.generation] = Object.assign(snapshots[p.generation] || {}, { population: p });
  if (viewGen === null && p.generation === latestGen) renderGeneration(p.generation);
}

function onIndividual(p) {
  currentIndividual = p;                 // garde le génome en mémoire
  if (viewGen === null) renderIndividualPanel();
}

/* --- Rendu d'une génération quelconque (relecture) --- */
function renderGeneration(gen) {
  const s = (snapshots[gen] || {}).stats;
  if (s) {
    $("stGen").textContent = s.generation;
    $("stAvg").textContent = s.averageFitness.toFixed(2);
    $("stFit").textContent = s.bestFitness.toFixed(2);
    $("stEvals").textContent = s.evals;
  }
  const pop = (snapshots[gen] || {}).population;
  const imm = (snapshots[gen] || {}).immune;
  if (imm) renderImmune(imm); // rapport immunitaire rejoué en relecture
  const frag = (snapshots[gen] || {}).fragments;
  if (frag) renderFragments(frag); // fragments cellulaires rejoués en relecture
  const tb = $("popBody");
  tb.innerHTML = "";
  $("popMeta").textContent = pop
    ? (pop.rows.length < pop.total
        ? `échantillon de ${pop.rows.length} individus sur ${pop.total} · tri fitness décroissante`
        : `${pop.total} individus`)
    : "";
  for (const r of (pop ? pop.rows : [])) {
    const badge = r.status === "elite" ? "badge-success"
      : r.status === "warn" ? "badge-warning" : "badge-error";
    const label = r.status === "elite" ? "élite"
      : r.status === "warn" ? "à corriger" : "faible";
    tb.insertAdjacentHTML("beforeend",
      `<tr><td class="font-mono text-xs">${r.phenotype}</td>` +
      `<td>${r.fitness.toFixed(2)}</td>` +
      `<td><span class="badge ${badge}">${label}</span></td></tr>`);
  }
  // Barre de répartition : proportions réelles (StatusCounts), pas celles
  // de l'échantillon stratifié.
  const bar = $("popBar");
  const lg = $("popBarLegend");
  if (pop && pop.statusCounts) {
    const c = pop.statusCounts;
    const tot = Math.max(c.elite + c.warn + c.low, 1);
    const pct = (x) => Math.round((100 * x) / tot);
    const seg = (n, color) =>
      n > 0 ? `<div class="${color}" style="width:${pct(n)}%"></div>` : "";
    bar.innerHTML =
      seg(c.elite, "bg-success") + seg(c.warn, "bg-warning") + seg(c.low, "bg-error");
    lg.textContent =
      `${c.elite} élites (${pct(c.elite)}%) · ${c.warn} à corriger (${pct(c.warn)}%) · ` +
      `${c.low} faibles (${pct(c.low)}%)`;
  } else {
    bar.innerHTML = "";
    lg.textContent = "";
  }
  drawChart();
}

function renderIndividualPanel() {
  if (!currentIndividual) return;
  $("stBest").textContent = currentIndividual.phenotype;
  $("genome").textContent =
    "Génome (" + currentIndividual.genome.length + " codons, " +
    currentIndividual.usedCodons + " utilisés) : [" +
    currentIndividual.genome.join(" ") + "]";
}

/* --- Chemin grammatical + génome --- */
function onDerivation(p) {
  const d = $("derivation");
  d.innerHTML = "";
  $("stBest").textContent = p.phenotype;
  for (const s of p.steps) {
    const cls = s.fitness >= 0.8 ? "badge-success"
      : s.fitness >= 0.5 ? "badge-warning" : "badge-error";
    d.insertAdjacentHTML("beforeend",
      `<span class="badge ${cls}">${s.index}. ${s.symbol} <b>${s.fitness.toFixed(2)}</b></span>`);
  }
}

/* --- Fragments cellulaires : motifs sains vs toxiques, par zone --- */
let currentFragments = null; // dernier évènement reçu (affichage temps réel)

function onFragments(p) {
  snapshots[p.generation] = Object.assign(snapshots[p.generation] || {}, { fragments: p });
  currentFragments = p;
  if (viewGen === null || p.generation === viewGen) renderFragments(p);
}

function renderFragments(p) {
  const box = $("fragments");
  box.innerHTML = "";
  if (!p || !p.rows || p.rows.length === 0) {
    box.insertAdjacentHTML("beforeend",
      `<p class="text-xs opacity-60">aucune connaissance consolidée</p>`);
    return;
  }
  for (const r of p.rows) {
    let badges = "";
    for (const m of (r.healthy || [])) {
      badges += `<span class="badge badge-sm bg-[#8b5cf6] border-[#8b5cf6] text-white font-mono">${m}</span>`;
    }
    for (const m of (r.toxic || [])) {
      badges += `<span class="badge badge-sm bg-[#ef4444] border-[#ef4444] text-white font-mono line-through" title="promesse de réparation révoquée (mémoire de toxicité)">${m}</span>`;
    }
    if (badges === "") badges = `<span class="text-xs opacity-60">silence honnête (aucun motif exporté)</span>`;
    box.insertAdjacentHTML("beforeend",
      `<div class="flex flex-wrap items-center gap-1">` +
      `<span class="badge badge-ghost font-mono">${r.nonTerminal}</span>` +
      badges +
      (r.support ? `<span class="text-xs opacity-50">support ${r.support.toFixed(2)}</span>` : "") +
      `</div>`);
  }
}

/* --- Rapport immunitaire : badge actif/repos + cumul du run --- */
const immuneTotals = { template: 0, genome: 0, enzymes: 0, acquired: 0, treated: 0 };

function onImmune(p) {
  snapshots[p.generation] = Object.assign(snapshots[p.generation] || {}, { immune: p });
  immuneTotals.template += p.template;
  immuneTotals.genome += p.genome;
  immuneTotals.enzymes += p.enzymes;
  immuneTotals.acquired += p.acquired || 0;
  immuneTotals.treated += p.treated;
  if (viewGen === null || p.generation === viewGen) renderImmune(p);
}

function renderImmune(p) {
  const div = $("immune");
  const total = p.template + p.genome + p.enzymes + (p.acquired || 0);
  // actif = le système travaille (vert, sans connotation d'alarme) ;
  // au repos = population stable, bonne nouvelle (neutre, PAS rouge :
  // le rouge reste réservé aux états dégradés, ex. épuisés > 0).
  const head = total > 0
    ? '<span class="badge badge-success">actif</span>'
    : '<span class="badge badge-ghost">au repos · population stable</span>';
  const mechanisms = total > 0
    ? `<span class="text-xs opacity-80">
        ${p.template} ARN non-codants · ${p.genome} lymphocytes ·
        ${p.enzymes} enzymes de réparation · ${p.acquired || 0} immunité acquise
        ${p.exhausted ? ` · ${p.exhausted} épuisés` : ""}
       </span>`
    : "";
  const notable = p.notable.map((f) => {
    const delta = (f.after - f.before).toFixed(2);
    const mech = f.mechanism === "ncrna" ? "ARN non-codant"
      : f.mechanism === "lymphocyte" ? "lymphocyte"
      : f.mechanism === "acquired" ? "immunité acquise" : "enzyme";
    return `<li class="font-mono text-xs">${f.phenotype} :
      ${f.before.toFixed(2)} → ${f.after.toFixed(2)}
      <b>(${delta >= 0 ? "+" : ""}${delta})</b> · ${mech}</li>`;
  }).join("");
  div.innerHTML =
    `<p class="mb-1">${head} ${mechanisms}</p>` +
    (notable ? `<ul class="list-disc pl-5">${notable}</ul>` : "") +
    `<p class="mt-2 text-xs opacity-70">Cumul du run :
      ${immuneTotals.treated} génomes traités ·
      ${immuneTotals.template} ARN non-codants ·
      ${immuneTotals.genome} lymphocytes ·
      ${immuneTotals.enzymes} enzymes ·
      ${immuneTotals.acquired} immunité acquise</p>`;
}

/* --- Marqueurs immunitaires sur la courbe --- */
/* Marqueurs sous l'axe : générations en « vague » de corrections (≥ seuil),
   colorés par mécanisme dominant. Cercle creux : correction spectaculaire
   (delta ≥ +0.2) sur la meilleure fitness de la génération. */
const IMMUNE_WAVE_MIN = 5;   // seuil d'intensité d'une « vague » (réglable)
const IMMUNE_NOTABLE_DELTA = 0.2; // « spectaculaire »

function immuneMarkers(x, y) {
  let ticks = "", circles = "";
  for (const [g, snap] of Object.entries(snapshots)) {
    const imm = snap.immune;
    if (!imm) continue;
    const gen = +g;
    const total = imm.template + imm.genome + imm.enzymes + (imm.acquired || 0);
    // Tick : vague d'activité immunitaire, couleur du mécanisme dominant.
    // class/data-gen portent l'info de survol (infobulle de contexte).
    if (total >= IMMUNE_WAVE_MIN) {
      const color = imm.template >= imm.genome && imm.template >= imm.enzymes && imm.template >= (imm.acquired || 0) ? "#14b8a6"
        : imm.genome >= imm.enzymes && imm.genome >= (imm.acquired || 0) ? "#f59e0b"
        : (imm.acquired || 0) >= imm.enzymes ? "#8b5cf6" : "#ef4444";
      ticks += `<line class="imm-marker" data-gen="${gen}" x1="${x(gen)}" y1="${y(0) + 3}" x2="${x(gen)}" y2="${y(0) + 8}" stroke="${color}" stroke-width="2"/>`;
    }
    // Cercle : bond de fitness dû au système immunitaire (un par génération).
    if (imm.notable && snap.stats && snap.stats.bestFitness !== undefined) {
      for (const f of imm.notable) {
        if (f.after - f.before >= IMMUNE_NOTABLE_DELTA) {
          circles += `<circle class="imm-marker" data-gen="${gen}" cx="${x(gen)}" cy="${y(snap.stats.bestFitness)}" r="5" fill="none" stroke="#ef4444" stroke-width="1.5"/>`;
          break;
        }
      }
    }
  }
  return ticks + circles;
}

/* Annotation dynamique : le seuil n'est jamais désynchronisé du code. */
$("chartImmuneNote").textContent =
  `Marqueurs sous l'axe : générations où le système immunitaire a dépassé ` +
  `${IMMUNE_WAVE_MIN} corrections ; cercle : bond de fitness dû à une correction.`;

/* --- Infobulle de contexte au survol des marqueurs immunitaires --- */
/* Les ticks et cercles portent class="imm-marker" et data-gen ; le survol
   dévoile le détail du rapport immunitaire de la génération (mécanismes,
   corrections notables avec deltas). L'écoute est posée sur #chartBox,
   qui survit aux re-rendus du SVG (seul l'élément #chart est remplacé). */
const tip = $("tip");
const chartBox = $("chartBox");

function tipText(gen) {
  const imm = (snapshots[gen] || {}).immune;
  if (!imm) return null;
  const total = imm.template + imm.genome + imm.enzymes + (imm.acquired || 0);
  const parts = [
    `Génération ${imm.generation}`,
    total > 0
      ? `${total} corrections : ${imm.template} ARN non-codants, ` +
        `${imm.genome} lymphocytes, ${imm.enzymes} enzymes, ` +
        `${imm.acquired || 0} immunité acquise` +
        (imm.exhausted ? `, ${imm.exhausted} épuisés` : "")
      : "système immunitaire au repos",
  ];
  for (const f of imm.notable || []) {
    const d = f.after - f.before;
    parts.push(`${f.phenotype} : ${f.before.toFixed(2)} → ${f.after.toFixed(2)} ` +
      `(${d >= 0 ? "+" : ""}${d.toFixed(2)})`);
  }
  return parts.join(" · ");
}

chartBox.addEventListener("mousemove", (e) => {
  const el = e.target;
  if (!el.classList || !el.classList.contains("imm-marker")) {
    tip.classList.add("hidden");
    return;
  }
  const text = tipText(el.dataset.gen);
  if (!text) { tip.classList.add("hidden"); return; }
  tip.textContent = text;
  tip.classList.remove("hidden");
  const rect = chartBox.getBoundingClientRect();
  tip.style.left = (e.clientX - rect.left + 12) + "px";
  tip.style.top = (e.clientY - rect.top - 10) + "px";
});
chartBox.addEventListener("mouseleave", () => tip.classList.add("hidden"));

/* --- Courbe SVG complète sur toutes les générations --- */
function drawChart() {
  const W = 640, H = 220, pad = 30;
  const gens = Math.max(latestGen, 1);
  const x = (g) => pad + (W - 2 * pad) * (g / gens);
  const y = (f) => H - pad - (H - 2 * pad) * Math.min(Math.max(f, 0), 1);
  const series = (key) => Object.entries(snapshots)
    .filter(([, s]) => s.stats)
    .sort((a, b) => a[0] - b[0])
    .map(([g, s]) => `${x(g)},${y(s.stats[key])}`).join(" ");
  const marker = viewGen !== null ? viewGen : latestGen;
  const svg = `
    <svg id="chart" viewBox="0 0 ${W} ${H}" class="w-full">
      <line x1="${pad}" y1="${y(0)}" x2="${W - pad}" y2="${y(0)}" stroke="#cbd5e1"/>
      <line x1="${pad}" y1="${y(0)}" x2="${pad}" y2="${y(1)}" stroke="#cbd5e1"/>
      <line x1="${pad}" y1="${y(0.8)}" x2="${W - pad}" y2="${y(0.8)}" stroke="#f59e0b" stroke-dasharray="4 3"/>
      <polyline points="${series("averageFitness")}" fill="none" stroke="#14b8a6" stroke-width="2"/>
      <polyline points="${series("bestFitness")}" fill="none" stroke="#4f46e5" stroke-width="2.5"/>
      <line x1="${x(marker)}" y1="${y(0)}" x2="${x(marker)}" y2="${y(1)}" stroke="#4f46e5" stroke-dasharray="2 2" opacity=".5"/>
      <circle cx="${x(marker)}" cy="${y((snapshots[marker] || {}).stats ? snapshots[marker].stats.bestFitness : 0)}" r="4" fill="#4f46e5"/>
      ${immuneMarkers(x, y)}
    </svg>`;
  const old = $("chart");
  if (old) old.outerHTML = svg;
}

/* --- Slider de relecture génération par génération --- */
const range = $("range");
range.addEventListener("input", () => {
  const g = +range.value;
  if (g === +range.max) { viewGen = null; $("rangeLabel").textContent = "temps réel"; }   // retour au temps réel
  else { viewGen = g; $("rangeLabel").textContent = "génération " + g; }
  renderGeneration(g);
});