// Infinitutor — single-page frontend (no frameworks).
"use strict";

const app = document.getElementById("app");
const nav = document.getElementById("nav");
let userId = localStorage.getItem("userId");

// ---------- utilities ----------

function escapeHTML(s) {
  return String(s).replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

async function api(method, path, body) {
  const res = await fetch(path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 204) return null;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `Request failed (${res.status})`);
  return data;
}

function toast(msg) {
  const el = document.createElement("div");
  el.className = "toast";
  el.textContent = msg;
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 2600);
}

function showError(err) {
  app.innerHTML = `<div class="card"><div class="error-box">${escapeHTML(err.message || err)}</div>
    <p><a href="#/">Back to dashboard</a></p></div>`;
}

function setNav(name, mastered = 1) {
  if (!name) { nav.innerHTML = ""; return; }
  nav.innerHTML = `<a href="#/" data-tab="dashboard">Dashboard</a><a href="#/progress" data-tab="progress">Progress</a>${mastered ? `<a href="#/review" data-tab="review">Review</a>` : ""}
    <span>·</span><span>${escapeHTML(name)}</span><a href="#/switch" title="Switch profile">Switch</a>`;
  markCurrentTab();
}

// Highlights the top-bar tab for the page you're on. Pages opened from the
// dashboard (lessons, learning, the assessment) count as Dashboard, and a
// test review counts as Progress.
function markCurrentTab() {
  const page = location.hash.replace(/^#\/?/, "").split("/")[0];
  const tab = { progress: "progress", results: "progress", review: "review" }[page] || "dashboard";
  nav.querySelectorAll("[data-tab]").forEach(a => {
    const on = a.dataset.tab === tab;
    a.classList.toggle("current", on);
    if (on) a.setAttribute("aria-current", "page"); else a.removeAttribute("aria-current");
  });
}
window.addEventListener("hashchange", markCurrentTab);

// ---------- tap-to-define glossary terms ----------
// Any <span class="term" data-term="key"> in lessons, problems, or solutions
// opens a small definition card when clicked, tapped, or activated by keyboard.

let glossaryCache = null;
async function getGlossary() {
  if (!glossaryCache) glossaryCache = await api("GET", "/api/glossary");
  return glossaryCache;
}

function closeTermCard() { document.querySelector(".term-card")?.remove(); }

async function openTermCard(el) {
  closeTermCard();
  const g = await getGlossary();
  const entry = g[el.dataset.term];
  if (!entry) return;
  const card = document.createElement("div");
  card.className = "term-card";
  card.setAttribute("role", "dialog");
  card.innerHTML = `<b>${entry.term}</b><p>${entry.definition}</p><button class="btn small" type="button">Got it</button>`;
  document.body.appendChild(card);
  const r = el.getBoundingClientRect();
  const width = Math.min(340, window.innerWidth - 24);
  card.style.width = width + "px";
  card.style.left = Math.max(12, Math.min(r.left + window.scrollX, window.scrollX + window.innerWidth - width - 12)) + "px";
  card.style.top = (r.bottom + window.scrollY + 8) + "px";
  card.querySelector("button").addEventListener("click", closeTermCard);
  card.querySelector("button").focus();
}

document.addEventListener("click", e => {
  const t = e.target.closest(".term");
  if (t) { e.preventDefault(); openTermCard(t); return; }
  if (!e.target.closest(".term-card")) closeTermCard();
});
document.addEventListener("keydown", e => {
  if (e.key === "Escape") closeTermCard();
  const t = e.target.closest && e.target.closest(".term");
  if (t && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); openTermCard(t); }
});
window.addEventListener("hashchange", closeTermCard);

// ---------- router ----------

async function route() {
  const parts = location.hash.replace(/^#\/?/, "").split("/");
  try {
    if (parts[0] === "switch") { userId = null; localStorage.removeItem("userId"); location.hash = "#/"; return; }
    if (!userId) return renderWelcome();
    switch (parts[0]) {
      case "assessment": return renderAssessment();
      case "learn": return renderPractice("learn", parts[1] || "");
      case "lesson":
        sessionStorage.setItem(`lessonSeen:${userId}:${parts[1]}`, "1"); // don't show it twice on the way to practice
        return showLesson(parts[1], () => { location.hash = `#/learn/${parts[1]}`; }, "refresher");
      case "review": return renderPractice("review", "");
      case "progress": return renderProgress();
      case "results": return renderTestReview(Number(parts[1]));
      default: return renderDashboard();
    }
  } catch (err) {
    if (/profile not found/.test(err.message)) { userId = null; localStorage.removeItem("userId"); return renderWelcome(); }
    showError(err);
  }
}
window.addEventListener("hashchange", route);

// ---------- welcome / profiles ----------

async function renderWelcome() {
  setNav(null);
  const users = await api("GET", "/api/users");
  users.sort((a, b) => a.name.localeCompare(b.name));
  app.innerHTML = `
    <section class="hero">
      <h1>Get ready for your math placement test</h1>
      <p>Take an adaptive assessment to find out what you already know, then learn the topics you're ready for — one step at a time, with worked explanations.</p>
    </section>
    <div class="features">
      <div class="card"><b>1. Adaptive assessment</b><span>Up to 30 questions, like ALEKS. Each answer tells us about related topics, so you never grind through material you already know.</span></div>
      <div class="card"><b>2. Learn what you're ready for</b><span>Topics unlock as you master their prerequisites. Answer 3 in a row to master a topic.</span></div>
      <div class="card"><b>3. Review to keep it</b><span>Review mode re-checks mastered topics. Miss one and it returns to your learning list.</span></div>
    </div>
    <div class="grid grid-2">
      <div class="card">
        <h2>Create a profile</h2>
        <form id="create" class="row">
          <input type="text" id="name" placeholder="Your name" maxlength="40" required style="flex:1">
          <button class="btn primary">Start</button>
        </form>
        <p class="hint">No password needed — profiles are stored on this server.</p>
      </div>
      <div class="card">
        <h2>Continue</h2>
        ${users.length ? `<ul class="profiles">${users.map(u => `
          <li><span class="avatar">${escapeHTML(u.name[0].toUpperCase())}</span>
            <span><b>${escapeHTML(u.name)}</b><br><small class="empty">${u.mastered} topics mastered</small></span>
            <span class="spacer"></span>
            <button class="btn small" data-pick="${u.id}">Open</button>
            <button class="btn small ghost" data-delete="${u.id}" data-name="${escapeHTML(u.name)}" title="Delete this profile">Delete</button>
          </li>`).join("")}</ul>` : `<p class="empty">No profiles yet.</p>`}
        ${users.length ? `<p class="hint">Done studying? Delete removes a profile and all its progress.</p>` : ""}
      </div>
    </div>`;
  document.getElementById("create").addEventListener("submit", async e => {
    e.preventDefault();
    try {
      const u = await api("POST", "/api/users", { name: document.getElementById("name").value });
      userId = u.id; localStorage.setItem("userId", userId);
      location.hash = "#/";
      route();
    } catch (err) { toast(err.message); }
  });
  app.querySelectorAll("[data-pick]").forEach(b => b.addEventListener("click", () => {
    userId = b.dataset.pick; localStorage.setItem("userId", userId);
    location.hash = "#/"; route();
  }));
  // Delete asks first, in the row itself: one wrong click shouldn't wipe weeks of work.
  app.querySelectorAll("[data-delete]").forEach(b => b.addEventListener("click", () => {
    const li = b.closest("li"), id = b.dataset.delete, name = b.dataset.name;
    li.classList.add("confirm-delete");
    li.innerHTML = `<span>Delete <b>${escapeHTML(name)}</b> and all their progress? This can't be undone.</span>
      <span class="spacer"></span>
      <button class="btn small danger" data-yes>Delete</button>
      <button class="btn small" data-no>Cancel</button>`;
    li.querySelector("[data-no]").addEventListener("click", () => renderWelcome());
    li.querySelector("[data-yes]").addEventListener("click", async () => {
      try {
        await api("DELETE", `/api/users/${id}`);
      } catch (err) {
        if (!/profile not found/.test(err.message)) return toast(err.message);
      }
      for (const key of Object.keys(localStorage)) if (key.includes(id)) localStorage.removeItem(key);
      for (const key of Object.keys(sessionStorage)) if (key.includes(id)) sessionStorage.removeItem(key);
      if (localStorage.getItem("userId") === id) localStorage.removeItem("userId");
      toast(`Deleted ${name}'s profile`);
      renderWelcome();
    });
  }));
}

// ---------- dashboard ----------

// A donut "pie": one wedge per area sized by topic count; the coloured part of
// each wedge grows outward with the share of that area's topics mastered.
function pieSVG(areas, size = 260) {
  const total = areas.reduce((s, a) => s + a.total, 0);
  const cx = size / 2, cy = size / 2, r0 = size * 0.17, r1 = size * 0.48;
  let angle = -Math.PI / 2;
  const pt = (r, a) => `${(cx + r * Math.cos(a)).toFixed(2)} ${(cy + r * Math.sin(a)).toFixed(2)}`;
  const wedge = (ra, rb, a0, a1) => {
    const large = a1 - a0 > Math.PI ? 1 : 0;
    return `M ${pt(ra, a0)} L ${pt(rb, a0)} A ${rb} ${rb} 0 ${large} 1 ${pt(rb, a1)} L ${pt(ra, a1)} A ${ra} ${ra} 0 ${large} 0 ${pt(ra, a0)} Z`;
  };
  let out = `<svg class="pie" viewBox="0 0 ${size} ${size}" width="${size}" height="${size}" role="img" aria-label="Mastery by area">`;
  for (const a of areas) {
    const span = (a.total / total) * 2 * Math.PI;
    const a0 = angle + 0.012, a1 = angle + span - 0.012;
    const frac = a.total ? a.mastered / a.total : 0;
    out += `<path d="${wedge(r0, r1, a0, a1)}" fill="${a.color}" opacity="0.18"><title>${escapeHTML(a.name)}: ${a.mastered}/${a.total}</title></path>`;
    if (frac > 0) out += `<path d="${wedge(r0, r0 + (r1 - r0) * frac, a0, a1)}" fill="${a.color}"><title>${escapeHTML(a.name)}: ${a.mastered}/${a.total}</title></path>`;
    angle += span;
  }
  const m = areas.reduce((s, a) => s + a.mastered, 0);
  out += `<text x="${cx}" y="${cy - 2}" text-anchor="middle" font-size="26" font-weight="800" fill="var(--ink)">${m}</text>
          <text x="${cx}" y="${cy + 16}" text-anchor="middle" font-size="11" fill="var(--muted)">of ${total} topics</text></svg>`;
  return out;
}

// How a topic was mastered, in words a student can check against what they did.
const MASTERED_BY = {
  answered: { count: n => `${n} you answered correctly in the assessment`, tag: "answered correctly" },
  assumed: { count: n => `${n} assumed from your other answers: either you got a harder topic right that builds on ${n === 1 ? "it" : "them"}, or the assessment's 30 questions didn't reach ${n === 1 ? "it" : "them"} and you answered nearly everything else correctly`, tag: "assumed from your other answers" },
  practice: { count: n => `${n} mastered in practice (3 right in a row)`, tag: "3 in a row in practice" },
  granted: { count: n => `${n} unlocked for testing, not earned`, tag: "unlocked for testing" },
  "": { count: n => `${n} from an older assessment. Retake it for a fresh check`, tag: "older assessment" },
};
const masteredByInfo = key => MASTERED_BY[key || ""] || MASTERED_BY[""];

// masteryExplainHTML says what the score means and where each mastered topic came from.
function masteryExplainHTML(s) {
  const plural = n => n === 1 ? "topic" : "topics";
  if (!s.mastered) {
    return `<p class="explain">Your score is the share of all ${s.total} topics you've mastered. You haven't mastered any yet, so it starts at 0 and goes up as you learn.</p>`;
  }
  const by = s.masteredBy || {};
  const lines = Object.keys(by).filter(k => by[k]).map(k => `<li>${masteredByInfo(k).count(by[k])}</li>`);
  return `<div class="explain">
      <p>Your score is the share of all ${s.total} topics you've mastered: <b>${s.mastered} of ${s.total}</b> ${plural(s.total)}, which is <b>${s.score} out of 100</b>.</p>
      <p>How you got credit for ${s.mastered === 1 ? "it" : `those ${s.mastered}`}:</p>
      <ul class="mastery-how">${lines.join("")}</ul>
      ${by.assumed ? `<p class="hint">Assumed topics weren't asked directly. Review checks them. Miss one and it goes back on your path.</p>` : ""}
    </div>`;
}

// ---------- all topics, optionally filtered to one class ----------

const classFilterKey = () => `classFilter:${userId}`;
let topicQuery = ""; // what's typed in the dashboard's search box

// topicSearchMatcher turns what the student typed into a test for one of a
// topic's search fields ("search": name, key words and idea; "searchName":
// the name alone). Every typed word must start some word of the field, so
// "square ro" finds "square root". When some topics contain the typed words
// side by side (a phrase), only those are kept, which keeps "square root"
// from matching every topic that merely mentions a square somewhere.
function topicSearchMatcher(query, topics, field = "search") {
  const words = query.toLowerCase().replace(/√/g, " sqrt ").split(/[^a-z0-9²³]+/).filter(Boolean);
  if (!words.length) return null;
  const each = words.map(w => new RegExp(`(^| )${w}`));
  const phrase = new RegExp(`(^| )${words.join(" ")}`);
  const allWords = t => each.every(re => re.test(t[field]));
  if (words.length > 1 && topics.some(t => phrase.test(t[field]))) return t => phrase.test(t[field]);
  return allWords;
}

// topicRowHTML is one topic in the "All topics" list: status, link, and detail.
// area, if given, is shown as a small coloured tag (for lists that mix areas).
function topicRowHTML(t, topicName, area) {
  return `
    <li><span class="badge ${t.status}">${t.status}</span>
      ${area ? `<span class="area-dot" style="background:${area.color}" title="${escapeHTML(area.name)}"></span>` : ""}
      ${t.status === "ready" ? `<a href="#/learn/${t.id}">${escapeHTML(t.name)}</a>`
        : t.status === "mastered" ? `<a href="#/lesson/${t.id}" title="Open the lesson again">${escapeHTML(t.name)}</a>`
        : escapeHTML(t.name)}
      ${t.status === "mastered" ? `<small class="empty">${masteredByInfo(t.masteredBy).tag}</small>` : ""}
      ${t.status === "locked" ? `<small class="empty">needs ${t.prereqs.map(p => escapeHTML(topicName[p])).join(", ")}</small>` : ""}
      ${t.attempts ? `<span class="spacer"></span><small class="empty">${t.correct}/${t.attempts} correct</small>` : ""}
    </li>`;
}

// renderTopicsCard draws "All topics" grouped by area. Choosing a class shows
// only that class's topics (still grouped by area, opened), so a student who
// knows which class they'll place into can see just what it covers.
function renderTopicsCard(s, topicName, assessed) {
  const card = document.getElementById("topicsCard");
  const chosen = s.courses.find(c => c.id === localStorage.getItem(classFilterKey()));
  const inClass = chosen ? new Set(chosen.topics) : null;
  const classAreas = s.areas.map(a => ({ ...a, topics: inClass ? a.topics.filter(t => inClass.has(t.id)) : a.topics }));
  // A search lists topics whose name matches first; topics that only use the
  // term (in their key words or lesson idea) go under a collapsed "Also uses".
  // With no name match, everything that matches is listed as usual.
  const classTopicsAll = classAreas.flatMap(a => a.topics);
  const anyMatch = topicSearchMatcher(topicQuery, classTopicsAll);
  const nameMatch = topicSearchMatcher(topicQuery, classTopicsAll, "searchName");
  let matches = anyMatch, alsoUses = [];
  if (nameMatch && classTopicsAll.some(nameMatch)) {
    matches = nameMatch;
    alsoUses = classTopicsAll.filter(t => !nameMatch(t) && anyMatch(t));
  }
  const areaOf = {};
  classAreas.forEach(a => a.topics.forEach(t => { areaOf[t.id] = a; }));
  const areas = classAreas
    .map(a => ({ ...a, topics: matches ? a.topics.filter(matches) : a.topics }))
    .filter(a => a.topics.length);
  const count = list => list.filter(t => t.status === "mastered").length;
  const classTopics = areas.flatMap(a => a.topics);
  card.innerHTML = `
    <h2>${matches ? `Topics matching “${escapeHTML(topicQuery.trim())}”` : chosen ? `Topics in ${escapeHTML(chosen.name)}` : "All topics"}</h2>
    <div class="class-filter" role="group" aria-label="Show the topics for one class">
      <span class="empty">Show topics for:</span>
      <button class="chip-btn${chosen ? "" : " active"}" data-class="">All classes</button>
      ${s.courses.map(c => `<button class="chip-btn${chosen && chosen.id === c.id ? " active" : ""}" data-class="${c.id}">${escapeHTML(c.name)}${assessed && c.id === s.suggestedCourse ? ` <small>· suggested</small>` : ""}</button>`).join("")}
    </div>
    ${chosen ? `<p class="class-note">Mastering these topics is what you need to be ready for <b>${escapeHTML(chosen.name)}</b>. It's a checklist to prepare with, not everything the class will teach you.</p>
      <p class="hint class-about">${escapeHTML(chosen.about)} You've mastered <b>${count(classTopics)} of ${classTopics.length}</b>.</p>` : ""}
    ${areas.map(a => `
      <details${chosen || matches ? " open" : ""}>
        <summary><span class="swatch" style="background:${a.color}"></span>${escapeHTML(a.name)}
          <span class="bar"><span style="width:${(100 * count(a.topics) / a.topics.length).toFixed(0)}%;background:${a.color}"></span></span>
          <span class="count">${count(a.topics)}/${a.topics.length}</span></summary>
        <ul class="topic-rows">${a.topics.map(t => topicRowHTML(t, topicName)).join("")}</ul>
      </details>`).join("")}
    ${alsoUses.length ? `
      <details class="also-uses">
        <summary>Also uses “${escapeHTML(topicQuery.trim())}” (${alsoUses.length} more)</summary>
        <p class="hint">These topics aren't about it, but they use it along the way.</p>
        <ul class="topic-rows">${alsoUses.map(t => topicRowHTML(t, topicName, areaOf[t.id])).join("")}</ul>
      </details>` : ""}
    ${matches && !areas.length ? `<p class="empty">No topics match “${escapeHTML(topicQuery.trim())}”${chosen ? ` in ${escapeHTML(chosen.name)}. Try “All classes”` : ""}.</p>` : ""}`;
  card.querySelectorAll("[data-class]").forEach(b => b.addEventListener("click", () => {
    if (b.dataset.class) localStorage.setItem(classFilterKey(), b.dataset.class);
    else localStorage.removeItem(classFilterKey());
    renderTopicsCard(s, topicName, assessed);
  }));
}

// ---------- progress page: scores, mastery, streaks, and the next goals ----------

// lineChartSVG draws one series as a line with round markers over a light
// grid. points: [{x: label under the axis, y: value, tip: hover text}].
// Hovering a point (or anywhere in its column) shows its tooltip.
function lineChartSVG(points, { yMax, yLabel, height = 220, fill = false, id }) {
  const W = 560, H = height, left = 40, right = 16, top = 14, bottom = 34;
  const iw = W - left - right, ih = H - top - bottom;
  const n = points.length;
  const x = i => left + (n === 1 ? iw / 2 : (i / (n - 1)) * iw);
  const y = v => top + ih - (v / yMax) * ih;
  const step = yMax <= 10 ? 2 : yMax <= 30 ? 5 : yMax <= 70 ? 10 : 25;
  let grid = "";
  for (let v = 0; v <= yMax + 1e-9; v += step) {
    grid += `<line class="chart-grid" x1="${left}" x2="${W - right}" y1="${y(v)}" y2="${y(v)}"/>
      <text class="chart-tick" x="${left - 8}" y="${y(v) + 4}" text-anchor="end">${v}</text>`;
  }
  const labelEvery = Math.max(1, Math.ceil(n / 6));
  const xLabels = points.map((p, i) => (i % labelEvery === 0 || i === n - 1)
    ? `<text class="chart-tick" x="${x(i)}" y="${H - 12}" text-anchor="middle">${escapeHTML(p.x)}</text>` : "").join("");
  const path = points.map((p, i) => `${i ? "L" : "M"} ${x(i).toFixed(1)} ${y(p.y).toFixed(1)}`).join(" ");
  const area = fill && n > 1 ? `<path class="chart-area" d="${path} L ${x(n - 1)} ${y(0)} L ${x(0)} ${y(0)} Z"/>` : "";
  const showMarkers = n <= 40;
  const marks = points.map((p, i) => `
    <g class="chart-hit" data-tip="${escapeHTML(p.tip)}">
      <rect x="${x(i) - (n === 1 ? iw / 2 : iw / (n - 1) / 2)}" y="${top}" width="${n === 1 ? iw : iw / (n - 1)}" height="${ih}" fill="transparent"/>
      <line class="chart-cross" x1="${x(i)}" x2="${x(i)}" y1="${top}" y2="${top + ih}"/>
      <circle class="chart-dot${showMarkers ? "" : " hover-only"}" cx="${x(i)}" cy="${y(p.y)}" r="5"/>
    </g>`).join("");
  return `<div class="chart" id="${id}">
    <svg viewBox="0 0 ${W} ${H}" role="img" aria-label="${escapeHTML(yLabel)}">${grid}${xLabels}${area}
      ${n > 1 ? `<path class="chart-line" d="${path}"/>` : ""}${marks}</svg>
    <div class="chart-tip" hidden></div></div>`;
}

// wireChartTips shows a chart's tooltip next to the hovered point.
function wireChartTips(root) {
  root.querySelectorAll(".chart").forEach(chart => {
    const tip = chart.querySelector(".chart-tip");
    chart.querySelectorAll(".chart-hit").forEach(g => {
      g.addEventListener("mouseenter", () => {
        const dot = g.querySelector("circle").getBoundingClientRect(), box = chart.getBoundingClientRect();
        tip.textContent = g.dataset.tip;
        tip.hidden = false;
        tip.style.left = `${Math.min(dot.left - box.left, box.width - 150)}px`;
        tip.style.top = `${dot.top - box.top - 40}px`;
      });
      g.addEventListener("mouseleave", () => { tip.hidden = true; });
    });
  });
}

const shortDate = d => new Date(d.length === 10 ? d + "T12:00" : d).toLocaleDateString(undefined, { month: "short", day: "numeric" });

// progressBarHTML is a labelled bar such as "College Algebra 10 / 19".
function progressBarHTML(label, done, total, color = "var(--brand)", extra = "") {
  const pct = total ? Math.round(100 * done / total) : 0;
  return `<div class="pbar"><div class="pbar-head"><span>${label}</span><span class="pbar-count">${done} / ${total}${extra}</span></div>
    <div class="pbar-track"><span style="width:${pct}%;background:${color}"></span></div></div>`;
}

async function renderProgress() {
  const p = await api("GET", `/api/users/${userId}/progress`);
  setNav(p.name, p.mastered);
  const cheer = p.mastered === p.total ? "Every topic mastered. Keep it fresh with Review."
    : p.masteredThisWeek ? `${p.masteredThisWeek} topic${p.masteredThisWeek === 1 ? "" : "s"} mastered this week. Keep the momentum going!`
    : p.dayStreak ? `You're on a ${p.dayStreak}-day streak. One more problem keeps it alive.`
    : "Every problem you practice moves these numbers. Let's get one done today.";

  const maxActivity = Math.max(1, ...p.activity.map(d => d.answered));
  const level = n => n === 0 ? 0 : Math.min(4, Math.ceil(4 * n / maxActivity));
  const weeks = [];
  for (let i = 0; i < p.activity.length; i += 7) weeks.push(p.activity.slice(i, i + 7));

  const scoreChart = p.assessments.length
    ? lineChartSVG(p.assessments.map((a, i) => ({ x: shortDate(a.date), y: a.score, tip: `Assessment ${i + 1} · ${shortDate(a.date)}: ${a.score}/100 · ${a.course}` })),
        { yMax: 100, yLabel: "Assessment score out of 100", id: "scoreChart" })
    : `<p class="empty">No assessments yet. Take one to see where you stand. Retake it later to watch your score climb.</p>
       <a class="btn primary" href="#/">Go to the dashboard</a>`;
  const masteryChart = p.masteryOverTime.length
    ? lineChartSVG(p.masteryOverTime.map(d => ({ x: shortDate(d.date), y: d.count, tip: `${shortDate(d.date)}: ${d.count} topic${d.count === 1 ? "" : "s"} mastered` })),
        { yMax: p.total, yLabel: "Topics mastered over time", fill: true, id: "masteryChart" })
    : `<p class="empty">Nothing mastered yet. Get 3 in a row on a topic and it shows up here.</p>`;

  app.innerHTML = `
    <h1>Your progress</h1>
    <p class="sub">${escapeHTML(cheer)}</p>
    <div class="tiles">
      <div class="tile"><b>${p.score}<small>/100</small></b><span>mastery score</span></div>
      <div class="tile"><b>${p.mastered}<small>/${p.total}</small></b><span>topics mastered</span></div>
      <div class="tile"><b>${p.dayStreak ? "🔥 " : ""}${p.dayStreak}</b><span>day streak${p.bestDayStreak > p.dayStreak ? ` · best ${p.bestDayStreak}` : ""}</span></div>
      <div class="tile"><b>${p.masteredThisWeek}</b><span>mastered this week</span></div>
      <div class="tile"><b>${p.attempts}</b><span>practice problems</span></div>
      <div class="tile"><b>${p.attempts ? p.correctPct + "%" : "–"}</b><span>practice accuracy</span></div>
    </div>

    <div class="grid grid-2 progress-grid">
      <div class="card">
        <h2>Next goals</h2>
        ${p.milestones.filter(m => !m.achieved).map(m => progressBarHTML(escapeHTML(m.label), m.done, m.goal, "var(--brand)",
            ` ${m.unit} · ${m.goal - m.done} to go`)).join("") || `<p class="empty">You've hit every goal. Impressive.</p>`}
        ${p.milestones.some(m => m.achieved) ? `<div class="trophies">${p.milestones.filter(m => m.achieved).map(m => `<span class="trophy">🏆 ${escapeHTML(m.label)}</span>`).join("")}</div>` : ""}
      </div>
      <div class="card">
        <h2>Practice in the last 5 weeks</h2>
        <div class="heatmap" role="img" aria-label="Problems practiced each day for the last 5 weeks">
          ${weeks.map(w => `<div class="heat-week">${w.map(d => `<span class="heat l${level(d.answered)}" title="${shortDate(d.date)}: ${d.answered ? `${d.answered} problem${d.answered === 1 ? "" : "s"}, ${d.correct} right` : "no practice"}"></span>`).join("")}</div>`).join("")}
        </div>
        <div class="heat-legend"><span>Less</span>${[0, 1, 2, 3, 4].map(l => `<span class="heat l${l}"></span>`).join("")}<span>More</span></div>
        <p class="hint">Each square is a day; the right-hand column ends today. Darker means more problems practiced.</p>
      </div>
    </div>

    <div class="card">
      <h2>Assessment scores</h2>
      <p class="hint">Your mastery score out of 100 after each placement assessment.</p>
      ${scoreChart}
      ${p.assessments.length ? pastTestsHTML(p.assessments) : ""}
    </div>

    <div class="card">
      <h2>Topics mastered over time</h2>
      <p class="hint">How many of the ${p.total} topics you had mastered by the end of each day.</p>
      ${masteryChart}
    </div>

    <div class="grid grid-2 progress-grid">
      <div class="card">
        <h2>Ready for each class</h2>
        <p class="hint">Topics mastered out of what each class expects you to know going in.</p>
        ${p.classes.map(c => progressBarHTML(escapeHTML(c.name), c.mastered, c.total, "var(--brand)", c.mastered === c.total ? " ✓" : "")).join("")}
      </div>
      <div class="card">
        <h2>Mastery by area</h2>
        ${p.areas.map(a => progressBarHTML(`<span class="swatch" style="background:${a.color}"></span>${escapeHTML(a.name)}`, a.mastered, a.total, a.color)).join("")}
      </div>
    </div>

    <div class="card">
      <h2>Recently mastered</h2>
      ${p.recentlyMastered.length ? `<ul class="recent">${p.recentlyMastered.map(t => `
        <li><span class="swatch" style="background:${t.areaColor}"></span><a href="#/lesson/${t.id}">${escapeHTML(t.name)}</a>
          <span class="spacer"></span><small class="empty">${masteredByInfo(t.masteredBy).tag}${t.masteredAt && !t.masteredAt.startsWith("0001") ? ` · ${shortDate(t.masteredAt)}` : ""}</small></li>`).join("")}</ul>`
        : `<p class="empty">Nothing yet. Your first mastered topic will show up here.</p>`}
    </div>`;
  wireChartTips(app);
}

async function renderDashboard() {
  const s = await api("GET", `/api/users/${userId}`);
  setNav(s.name, s.mastered);
  const assessed = s.assessments.length > 0;
  const topicName = {}, topicArea = {};
  s.areas.forEach(a => a.topics.forEach(t => { topicName[t.id] = t.name; topicArea[t.id] = a; }));
  const last = s.assessments[s.assessments.length - 1];

  let mainCTA;
  if (s.assessmentActive) {
    mainCTA = `<div class="card"><h2>Assessment in progress</h2><p class="sub">Pick up where you left off.</p>
      <a class="btn primary" href="#/assessment">Resume assessment</a></div>`;
  } else if (!assessed && !s.mastered) {
    mainCTA = `<div class="card"><h2>Start with the placement assessment</h2>
      <p class="sub">It adapts to your answers and takes at most 30 questions. Don't use a calculator, and choose "I don't know" rather than guessing — that gives you the most accurate starting point.</p>
      <button class="btn primary" id="startAssess">Begin assessment</button>
      <a class="btn ghost" href="#/learn">Skip and start learning</a></div>`;
  } else {
    mainCTA = "";
  }

  // Learning path: one clear next topic, a short preview of what follows,
  // and every other unlocked topic tucked away behind a toggle.
  const chip = id => {
    const a = topicArea[id];
    return `<a class="topic-chip" style="--c:${a.color}" href="#/learn/${id}"><b>${escapeHTML(topicName[id])}</b><small>${escapeHTML(a.name)}</small></a>`;
  };
  const [nextId, ...laterIds] = s.ready;
  let pathCard;
  if (!nextId) {
    pathCard = `<div class="card"><h2>Your learning path</h2><p class="empty">${s.mastered === s.total
      ? "You've mastered every topic. 🎉 Use Review to stay sharp." : "Nothing is unlocked yet."}</p></div>`;
  } else {
    const a = topicArea[nextId];
    const nextStarted = a.topics.find(t => t.id === nextId);
    const preview = laterIds.slice(0, 2);
    pathCard = `
      <div class="card up-next" style="--c:${a.color}">
        <div class="row"><h2 style="margin:0">Up next on your path</h2><span class="spacer"></span>
          ${s.mastered ? `<a class="btn small" href="#/review">Review mastered topics</a>` : ""}</div>
        <div class="next-topic">
          <span class="area-tag" style="background:${a.color}">${escapeHTML(a.name)}</span>
          <h3 class="next-name">${escapeHTML(topicName[nextId])}</h3>
          ${s.nextIdea ? `<p class="next-idea">${s.nextIdea}</p>` : ""}
          <a class="btn primary" href="#/learn/${nextId}">${nextStarted && nextStarted.attempts ? "Continue" : "Start lesson"}</a>
        </div>
        ${preview.length ? `
          <div class="then">
            <span class="empty">Coming up:</span>
            <ol class="path-preview">${preview.map(id => `<li>${escapeHTML(topicName[id])}</li>`).join("")}</ol>
          </div>` : ""}
        ${laterIds.length ? `
          <details class="other-topics">
            <summary>Choose a different topic instead (${laterIds.length} more available)</summary>
            <p class="hint">Any of these are fine. You already know what they build on. Following the path keeps things in a gentle order.</p>
            <div class="ready-list">${laterIds.map(chip).join("")}</div>
          </details>` : ""}
      </div>`;
  }

  app.innerHTML = `
    <h1>Hi, ${escapeHTML(s.name)}</h1>
    <p class="sub">${assessed ? `Last assessment: ${new Date(last.date).toLocaleDateString()} · ${last.questions} questions` : s.mastered ? "No assessment taken yet." : "Let's find out where you stand."}</p>
    <div class="grid grid-dash">
      <div class="grid" style="align-content:start">
        <div class="card">
          <h2>Your mastery</h2>
          <div class="score-big">${s.score}<small>/100</small></div>
          ${assessed
            ? `<span class="course">Suggested: ${escapeHTML(s.course)}</span>`
            : s.mastered
              ? `<p class="hint">No assessment yet, so there's no course suggestion. Take one any time to get one.</p>`
              : `<p class="hint">Nothing mastered yet. Take the assessment to get credit for what you already know and a course suggestion.</p>`}
          ${assessed || s.mastered ? masteryExplainHTML(s) : ""}
          <div class="pie-wrap">${pieSVG(s.areas)}</div>
          <ul class="legend">${s.areas.map(a => `<li><span class="swatch" style="background:${a.color}"></span>${escapeHTML(a.name)}<span class="count">${a.mastered}/${a.total}</span></li>`).join("")}</ul>
          <div class="stats">
            <div class="stat"><b>${s.attempts}</b><span>practice problems</span></div>
            <div class="stat"><b>${s.attempts ? s.correctPct + "%" : "–"}</b><span>practice accuracy</span></div>
            <div class="stat"><b>${s.answeredToday}</b><span>practiced today</span></div>
          </div>
          <p class="hint stats-note">These count Learn and Review practice only. Assessment answers aren't included.</p>
        </div>
        <div class="card">
          <h2>Assessments</h2>
          ${assessed ? `<ul class="test-list">${s.assessments.slice().reverse().slice(0, 5).map(a => `
            <li>
              <span class="test-score">${a.score}<small>/100</small></span>
              <span class="test-info"><span>${new Date(a.date).toLocaleDateString()}</span><small>${escapeHTML(a.course)}</small></span>
              ${a.reviewable ? `<a href="#/results/${a.index}" class="review-link">See answers</a>` : ""}
            </li>`).join("")}</ul>` : `<p class="empty">None yet.</p>`}
          <div class="row" style="margin-top:12px">
            ${s.assessmentActive ? "" : `<button class="btn small" id="retake">${assessed ? "Retake assessment" : "Take assessment"}</button>`}
          </div>
        </div>
      </div>
      <div class="grid dash-main" style="align-content:start">
        <div class="topic-search">
          <input type="search" id="topicSearch" placeholder="Search topics: square root, slope, log, sine…" aria-label="Search topics" autocomplete="off" spellcheck="false">
        </div>
        <div id="pathCards" class="grid">${mainCTA}${pathCard}</div>
        <div class="card areas" id="topicsCard"></div>
        <div class="card">
          <h2>Recent activity</h2>
          ${s.recent.length ? `<ul class="recent">${s.recent.map(e => `<li><span class="${e.correct ? "ok" : "no"}">${e.correct ? "✓" : "✗"}</span>${escapeHTML(e.topicName)}<span class="spacer"></span><small class="empty">${e.mode}</small></li>`).join("")}</ul>` : `<p class="empty">No practice yet.</p>`}
        </div>
      </div>
    </div>`;

  renderTopicsCard(s, topicName, assessed);
  const searchBox = document.getElementById("topicSearch");
  searchBox.value = topicQuery;
  document.getElementById("pathCards").style.display = topicQuery.trim() ? "none" : "";
  searchBox.addEventListener("input", () => {
    topicQuery = searchBox.value;
    document.getElementById("pathCards").style.display = topicQuery.trim() ? "none" : ""; // results sit right under the box
    renderTopicsCard(s, topicName, assessed);
  });
  searchBox.addEventListener("keydown", e => { if (e.key === "Escape") { searchBox.value = ""; searchBox.dispatchEvent(new Event("input")); } });

  const start = async restart => {
    await api("POST", `/api/users/${userId}/assessment/start`, { restart });
    location.hash = "#/assessment";
  };
  document.getElementById("startAssess")?.addEventListener("click", () => start(false));
  document.getElementById("retake")?.addEventListener("click", () => {
    if (!assessed || confirm("Retaking the assessment replaces your current mastery map with the new result. Continue?")) start(true);
  });
}

// ---------- shared answer widget ----------

const keypads = {
  number: ["/", "sqrt(", "π", "^", "(", ")", "-"],
  expr: ["x", "^", "/", "(", ")", "sqrt(", "x^2"],
  list: [",", "/", "sqrt(", "-", "(", ")", "none"],
  point: ["(", ",", ")", "-", "/"],
  ineq: ["x", "<", ">", "<=", ">=", "-", "/"],
  set: ["x", "<", ">", "<=", ">=", "!=", " or ", "inf", "(", ")", "[", "]", " U "],
  equation: ["x", "y", "=", "^", "(", ")", "/", "sqrt(", "π"],
};
// keyLabel is how a keypad key is shown: √ for sqrt(, ≤ for <=, and so on.
const keyLabel = k => ({ "sqrt(": "√", "<=": "≤", ">=": "≥", "!=": "≠", "inf": "∞", " U ": "∪", " or ": "or" })[k] || k;

// problemHTML renders the problem and its typed-answer box (every answer is
// typed, as on ALEKS), with a keypad and a live preview where they help.
function problemHTML(p) {
  const keys = keypads[p.kind] || [];
  return `<div class="prompt">${p.prompt}</div>
    <div class="answer-row"><input type="text" id="answer" autocomplete="off" spellcheck="false" placeholder="Your answer"></div>
    <p class="hint">${escapeHTML(p.hint)}</p>
    ${keys.length ? `<div class="keypad">${keys.map(k => `<button type="button" data-key="${escapeHTML(k)}">${escapeHTML(keyLabel(k))}</button>`).join("")}</div>` : ""}
    ${p.kind === "word" ? "" : `<div class="preview math" id="preview"></div>`}`;
}

function wireAnswer(onSubmit) {
  const input = document.getElementById("answer");
  const preview = document.getElementById("preview");
  if (input) {
    input.focus();
    let timer;
    const update = () => {
      clearTimeout(timer);
      timer = setTimeout(async () => {
        try {
          if (!preview) return; // word answers have no math to preview
          const r = await api("POST", "/api/preview", { input: input.value });
          preview.innerHTML = r.html;
        } catch { /* preview is optional */ }
      }, 180);
    };
    input.addEventListener("input", update);
    input.addEventListener("keydown", e => { if (e.key === "Enter") { e.preventDefault(); onSubmit(); } });
    document.querySelectorAll("[data-key]").forEach(b => b.addEventListener("click", () => {
      const k = b.dataset.key === "π" ? "pi" : b.dataset.key;
      const s = input.selectionStart ?? input.value.length, e = input.selectionEnd ?? s;
      input.value = input.value.slice(0, s) + k + input.value.slice(e);
      input.focus();
      input.setSelectionRange(s + k.length, s + k.length);
      update();
    }));
  }
  return () => (input ? input.value : "");
}

function solutionHTML(sol) {
  return `<div class="answer-line">Correct answer: ${sol.answer}</div>
    <b>Explanation</b><ol class="steps">${sol.steps.map(s => `<li>${s}</li>`).join("")}</ol>`;
}

// ---------- assessment ----------

async function renderAssessment() {
  const s = await api("GET", `/api/users/${userId}`);
  setNav(s.name);
  let state = await api("GET", `/api/users/${userId}/assessment`);
  // Only auto-start when there's no finished result to show; the dashboard's
  // buttons start (or restart) an assessment explicitly before coming here.
  if (!state.active && !state.result) state = await api("POST", `/api/users/${userId}/assessment/start`, {});
  showAssessment(state);
}

function showAssessment(state, message, previousAnswer) {
  if (!state.active) return showAssessmentResult(state.result);
  const p = state.problem;
  app.innerHTML = `
    <div class="card" style="max-width:780px;margin:0 auto">
      <div class="problem-head">
        <h2 style="margin:0">Placement assessment</h2><span class="spacer"></span>
        <span class="empty">Question ${state.number} (at most ${state.max})</span>
      </div>
      <div class="progress"><span style="width:${(100 * (state.number - 1) / state.max).toFixed(1)}%"></span></div>
      ${problemHTML(p)}
      ${message ? `<div class="feedback retry">${escapeHTML(message)}</div>` : ""}
      <div class="actions">
        <button class="btn primary" id="submit">Submit</button>
        <button class="btn" id="dontknow">I don't know</button>
        <span class="spacer"></span>
        <a class="btn ghost" href="#/">Pause</a>
      </div>
      <p class="hint">You won't see whether each answer is right during the assessment — that comes at the end as a map of what you know.</p>
    </div>`;
  let busy = false;
  const send = async body => {
    if (busy) return; busy = true;
    try {
      const next = await api("POST", `/api/users/${userId}/assessment/answer`, body);
      showAssessment(next, next.message, next.message ? body.answer : "");
    } catch (err) { showError(err); }
  };
  const read = wireAnswer(() => send({ answer: read() }));
  const box = document.getElementById("answer");
  if (box && previousAnswer) { box.value = previousAnswer; box.dispatchEvent(new Event("input")); }
  document.getElementById("submit").addEventListener("click", () => {
    const a = read();
    if (!a.trim()) return toast("Enter an answer, or choose \"I don't know\".");
    send({ answer: a });
  });
  document.getElementById("dontknow").addEventListener("click", () => send({ dontKnow: true }));
}

async function showAssessmentResult(result) {
  const s = await api("GET", `/api/users/${userId}`);
  app.innerHTML = `
    <div class="card banner" style="max-width:780px;margin:0 auto">
      <div class="big">📊</div>
      <h1>Assessment complete</h1>
      <p class="sub">${result ? `${result.questions} questions answered.` : ""}</p>
      <div class="score-big">${result ? result.score : s.score}<small>/100</small></div>
      <span class="course">Suggested: ${escapeHTML(result ? result.course : s.course)}</span>
      <div class="pie-wrap">${pieSVG(s.areas)}</div>
      <div class="result-explain">${masteryExplainHTML(s)}</div>
      ${s.ready.length ? `<p class="sub">Your learning path is ready. Start with the first topic.</p>` : ""}
      <div class="row" style="justify-content:center">
        <a class="btn primary" href="#/learn">Start learning</a>
        ${result && result.reviewable ? `<a class="btn" href="#/results/${result.index}">See your answers</a>` : ""}
        <a class="btn" href="#/">Go to dashboard</a>
      </div>
    </div>`;
}

// ---------- reviewing a finished test ----------

// The list of past tests under the score chart, newest first.
function pastTestsHTML(tests) {
  return `<h3 class="past-head">Past assessments</h3>
    <ul class="past-tests">${tests.slice().reverse().map(a => `
      <li><span><b>Assessment ${a.index + 1}</b> · ${new Date(a.date).toLocaleDateString()}</span>
        <span class="empty">${a.score}/100 · ${escapeHTML(a.course)}</span>
        <span class="spacer"></span>
        ${a.reviewable ? `<a class="btn small" href="#/results/${a.index}">See answers</a>` : `<small class="empty" title="Answers are saved for tests taken from now on">Answers not saved</small>`}
      </li>`).join("")}</ul>`;
}

// Every question of one finished test: what was asked, what you answered, the
// right answer, and how to solve it.
async function renderTestReview(n) {
  const [s, r] = await Promise.all([api("GET", `/api/users/${userId}`), api("GET", `/api/users/${userId}/assessments/${n}`)]);
  setNav(s.name, s.mastered);
  const saved = r.items.filter(it => it.saved);
  const missed = r.items.filter(it => !it.correct).length;
  const itemHTML = it => {
    const verdict = it.correct ? `<span class="badge mastered">✓ Right</span>`
      : it.dontKnow ? `<span class="badge locked">I don't know</span>` : `<span class="badge wrong">✗ Missed</span>`;
    const body = !it.saved ? `<p class="empty">This question was answered before answers were saved, so only the result is kept.</p>` : `
      <div class="prompt">${it.prompt}</div>
      <div class="review-answers">
        <div><span class="label">Your answer</span><span class="${it.correct ? "ok" : "no"}">${it.dontKnow ? "I don't know" : it.answer ? `<span class="math">${it.answer}</span>` : "(blank)"}</span></div>
        ${it.correct ? "" : `<div><span class="label">Correct answer</span><span>${it.correctAnswer}</span></div>`}
      </div>
      <details class="review-steps"><summary>How to solve it</summary><ol class="steps">${it.steps.map(st => `<li>${st}</li>`).join("")}</ol></details>`;
    return `<div class="card review-item ${it.correct ? "is-right" : "is-missed"}" style="--c:${it.areaColor}">
      <div class="review-head">
        <b>Question ${it.number}</b>
        <span class="area-tag" style="background:${it.areaColor}">${escapeHTML(it.areaName)}</span>
        <a href="#/lesson/${it.topicId}" class="review-topic" title="Open the lesson">${escapeHTML(it.topicName)}</a>
        <span class="spacer"></span>${verdict}
      </div>${body}</div>`;
  };
  app.innerHTML = `
    <a href="#/progress" class="back-link">← Progress</a>
    <h1>Assessment ${r.number}</h1>
    <p class="sub">${new Date(r.result.date).toLocaleDateString()} · score ${r.result.score}/100 · suggested ${escapeHTML(r.result.course)}</p>
    <div class="tiles review-tiles">
      <div class="tile"><b>${r.right}<small>/${r.items.length}</small></b><span>answered right</span></div>
      <div class="tile"><b>${missed}</b><span>missed or skipped</span></div>
      <div class="tile"><b>${r.result.score}</b><span>mastery score</span></div>
    </div>
    ${r.items.length && !saved.length ? `<p class="empty">This test was taken before answers were saved, so only right and wrong are shown. Tests you take from now on keep every question.</p>` : ""}
    ${r.items.length ? `<div class="class-filter" id="reviewFilter">
      <span class="empty">Show:</span>
      <button class="chip-btn active" data-show="all">All ${r.items.length}</button>
      <button class="chip-btn" data-show="missed">Missed ${missed}</button>
      <button class="chip-btn" data-show="right">Right ${r.right}</button>
    </div>
    <div class="grid" id="reviewList">${r.items.map(itemHTML).join("")}</div>`
      : `<p class="empty">No questions were saved for this test.</p>`}
    <p class="hint review-note">Missed something? Click a topic name to open its lesson.</p>`;
  document.getElementById("reviewFilter")?.addEventListener("click", e => {
    const b = e.target.closest("[data-show]");
    if (!b) return;
    document.querySelectorAll("#reviewFilter .chip-btn").forEach(x => x.classList.toggle("active", x === b));
    document.querySelectorAll("#reviewList .review-item").forEach(card => {
      card.style.display = b.dataset.show === "all" || card.classList.contains(b.dataset.show === "right" ? "is-right" : "is-missed") ? "" : "none";
    });
  });
}

// ---------- learning & review ----------

async function renderPractice(mode, topic) {
  const s = await api("GET", `/api/users/${userId}`);
  setNav(s.name, s.mastered);
  let data;
  try {
    data = await api("POST", `/api/users/${userId}/practice/next`, { mode, topic });
  } catch (err) {
    app.innerHTML = `<div class="card banner" style="max-width:640px;margin:0 auto">
      <h2>${escapeHTML(err.message)}</h2><p><a class="btn" href="#/">Back to dashboard</a></p></div>`;
    return;
  }
  // The first time a topic is opened in learning mode, teach it before asking.
  const topicInfo = s.areas.flatMap(a => a.topics).find(t => t.id === data.problem.topic);
  const lessonSeenKey = `lessonSeen:${userId}:${data.problem.topic}`;
  if (mode === "learn" && topicInfo && topicInfo.attempts === 0 && !sessionStorage.getItem(lessonSeenKey)) {
    sessionStorage.setItem(lessonSeenKey, "1");
    return showLesson(data.problem.topic, () => showPractice(mode, data), "first");
  }
  showPractice(mode, data);
}

// ---------- lessons: key idea, method, and a step-by-step worked example ----------

async function showLesson(topic, backToPractice, reason) {
  let lv;
  try { lv = await api("GET", `/api/topics/${topic}/lesson`); }
  catch (err) { return showError(err); }
  const L = lv.lesson, ex = lv.example;
  app.innerHTML = `
    <div class="card lesson" style="max-width:780px;margin:0 auto">
      <div class="problem-head">
        <span class="area-tag" style="background:${lv.areaColor}">${escapeHTML(lv.areaName)}</span>
        <h2 style="margin:0">Lesson: ${escapeHTML(lv.topicName)}</h2>
      </div>
      ${reason === "first" ? `<p class="sub">New topic! Read the idea, step through an example, then try one yourself.</p>` : ""}
      ${reason === "refresher" ? `<p class="sub">You've mastered this topic. Here's the lesson again whenever you want a refresher. Extra practice won't take your mastery away.</p>` : ""}
      ${lv.words && lv.words.length ? `
      <section class="words">
        <h3>Words to know</h3>
        <dl>${lv.words.map(w => `<div><dt>${w.term}</dt><dd>${w.definition}</dd></div>`).join("")}</dl>
      </section>` : ""}
      <section class="lesson-idea">
        <h3>Key idea</h3>
        <p>${L.idea}</p>
        ${L.figures && L.figures.length ? `<div class="fig-row lesson-figures">${L.figures.join("")}</div>` : ""}
      </section>
      ${L.why ? `
      <section class="why">
        <h3>Why it works</h3>
        <p>${L.why}</p>
      </section>` : ""}
      <section>
        <h3>How to do it</h3>
        <ol class="method">${L.method.map(m => `<li>${m}</li>`).join("")}</ol>
        ${L.tip ? `<div class="tip"><b>Tip:</b> ${L.tip}</div>` : ""}
      </section>
      <section class="worked">
        <h3>Worked example</h3>
        <div class="prompt">${ex.prompt}</div>
        <ol class="steps reveal" id="exSteps"></ol>
        <div class="feedback correct" id="exAnswer" hidden><b>Answer:</b> <span class="answer-line">${ex.answer}</span></div>
        <div class="row" id="stepControls">
          <button class="btn primary" id="nextStep">Show the first step</button>
          <button class="btn ghost" id="allSteps">Show all steps</button>
          <span class="spacer"></span>
          <span class="empty" id="stepCount">${ex.steps.length} steps</span>
        </div>
      </section>
      <div class="actions">
        <button class="btn" id="anotherExample">Another example</button>
        <span class="spacer"></span>
        <button class="btn" id="tryIt">${reason === "first" ? "Try one yourself" : reason === "refresher" ? "Practice this topic" : "Back to my problem"}</button>
      </div>
    </div>`;
  window.scrollTo(0, 0);

  const list = document.getElementById("exSteps");
  const nextBtn = document.getElementById("nextStep");
  let shown = 0;
  const reveal = () => {
    if (shown >= ex.steps.length) return;
    list.insertAdjacentHTML("beforeend", `<li class="step-in">${ex.steps[shown]}</li>`);
    shown++;
    document.getElementById("stepCount").textContent = `Step ${shown} of ${ex.steps.length}`;
    if (shown === ex.steps.length) {
      document.getElementById("exAnswer").hidden = false;
      document.getElementById("stepControls").hidden = true;
      const tryIt = document.getElementById("tryIt");
      tryIt.classList.add("primary");
      tryIt.focus();
    } else {
      nextBtn.textContent = "Next step";
      nextBtn.focus();
    }
  };
  nextBtn.addEventListener("click", reveal);
  document.getElementById("allSteps").addEventListener("click", () => { while (shown < ex.steps.length) reveal(); });
  document.getElementById("anotherExample").addEventListener("click", () => showLesson(topic, backToPractice, reason));
  document.getElementById("tryIt").addEventListener("click", backToPractice);
}

function streakDots(streak, goal, mastered) {
  if (mastered) return `<span class="streak mastered-tag" title="Extra practice won't take your mastery away">✓ Mastered · refresher</span>`;
  let out = `<span class="streak" title="Answer ${goal} in a row to master this topic">`;
  for (let i = 0; i < goal; i++) out += `<span class="dot ${i < streak ? "on" : ""}"></span>`;
  return out + `<span>${streak}/${goal} in a row</span></span>`;
}

function showPractice(mode, data) {
  const p = data.problem;
  const title = mode === "learn" ? "Learning" : "Review";
  app.innerHTML = `
    <div class="card" style="max-width:780px;margin:0 auto">
      <div class="problem-head">
        <span class="area-tag" style="background:${p.areaColor}">${escapeHTML(p.areaName)}</span>
        <h2 style="margin:0">${escapeHTML(p.topicName)}</h2>
        <span class="spacer"></span>
        ${mode === "learn" ? streakDots(data.streak, data.streakGoal, data.mastered) : `<span class="empty">${title} mode</span>`}
      </div>
      ${problemHTML(p)}
      <div id="fb"></div>
      <div class="actions" id="actions">
        <button class="btn primary" id="check">Check</button>
        <button class="btn" id="explain">Explain</button>
        <button class="btn ghost" id="seeExample">See an example</button>
        <span class="spacer"></span>
        <a class="btn ghost" href="#/">Dashboard</a>
      </div>
    </div>`;
  const fb = document.getElementById("fb");
  const actions = document.getElementById("actions");
  let busy = false;

  const nextButtons = (out) => {
    let html = "";
    if (out && out.justMastered) {
      html = `<a class="btn primary" href="#/learn" id="nextTopic">Next topic</a>`;
    } else if (out && out.lostMastery) {
      html = `<a class="btn primary" href="#/learn/${p.topic}">Relearn this topic</a><button class="btn" id="next">Keep reviewing</button>`;
    } else {
      html = `<button class="btn primary" id="next">Next problem</button>`;
    }
    actions.innerHTML = html + `<span class="spacer"></span><a class="btn ghost" href="#/">Dashboard</a>`;
    const nb = document.getElementById("next");
    if (nb) { nb.addEventListener("click", () => renderPractice(mode, mode === "learn" ? p.topic : "")); nb.focus(); }
    const nt = document.getElementById("nextTopic");
    if (nt) nt.addEventListener("click", e => { e.preventDefault(); location.hash = "#/learn"; route(); });
    document.querySelectorAll("#answer, .keypad button").forEach(el => el.disabled = true);
  };

  const check = async () => {
    if (busy) return;
    const ans = read();
    if (!ans.trim()) { toast("Enter an answer first — or press Explain to see how it's done."); return; }
    busy = true;
    try {
      const out = await api("POST", `/api/users/${userId}/practice/answer`, { answer: ans });
      if (out.result.status === "retry") {
        fb.innerHTML = `<div class="feedback retry">${escapeHTML(out.result.message)}</div>`;
        busy = false;
        return;
      }
      const ok = out.result.status === "correct";
      let head = ok ? "✓ Correct!" : "✗ Not quite.";
      let extra = "";
      if (out.justMastered) extra = `<div class="banner"><div class="big">🎉</div><h3>Topic mastered!</h3><p class="sub">It's now part of your knowledge map.</p></div>`;
      if (out.lostMastery) extra = `<p><b>This topic has moved back to your learning list.</b> A quick refresher will bring it back.</p>`;
      if (mode === "learn" && !out.justMastered) {
        const dots = document.querySelector(".streak");
        if (dots) dots.outerHTML = streakDots(out.streak, data.streakGoal, out.mastered);
      }
      fb.innerHTML = `<div class="feedback ${ok ? "correct" : "incorrect"}"><h3>${head}</h3>${extra}${solutionHTML(out.solution)}</div>`;
      nextButtons(out);
    } catch (err) { toast(err.message); busy = false; }
  };

  const read = wireAnswer(check);
  document.getElementById("check").addEventListener("click", check);
  // The current problem stays pending on the server, so coming back shows it again.
  document.getElementById("seeExample").addEventListener("click", () => showLesson(p.topic, () => showPractice(mode, data), "help"));
  document.getElementById("explain").addEventListener("click", async () => {
    if (busy) return; busy = true;
    try {
      const sol = await api("POST", `/api/users/${userId}/practice/explain`);
      fb.innerHTML = `<div class="feedback explain"><h3>Here's how to solve it</h3>${solutionHTML(sol)}
        <p class="hint">Explanations don't affect your streak. Try the next one on your own!</p></div>`;
      nextButtons(null);
    } catch (err) { toast(err.message); busy = false; }
  });
}

route();

// ---------- light / dark theme ----------
// index.html sets the starting theme; this button flips it and remembers the
// choice. Until someone picks, the page follows the device's setting live.
(function () {
  const btn = document.getElementById("themeBtn");
  const root = document.documentElement;
  const label = () => {
    const dark = root.dataset.theme === "dark";
    btn.textContent = dark ? "☀" : "☾";
    btn.title = btn.ariaLabel = dark ? "Switch to light mode" : "Switch to dark mode";
  };
  btn.addEventListener("click", () => {
    root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
    localStorage.setItem("theme", root.dataset.theme);
    label();
  });
  matchMedia("(prefers-color-scheme: dark)").addEventListener("change", e => {
    if (localStorage.getItem("theme")) return;
    root.dataset.theme = e.matches ? "dark" : "light";
    label();
  });
  label();
})();
