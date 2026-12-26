import { post } from "./api.js";
import { now, put } from "./bench.js";
import { el, part, plural, show, sign, visible } from "./dom.js";
import { close, whole } from "./rope.js";

let from = 0; // where the run starts

export function debug(main) {
  let look = null, bench = null, chars = [], at = 0, player = 0, turn = 0;
  const src = el("p", { class: "code source" }), txt = el("p", { class: "code source text" });
  const say = el("p", { class: "say", "aria-live": "polite" });
  const rope = el("div", { class: "close" }), strip = el("div", {});
  const list = el("ol", { class: "steps" }), groups = el("div", {}), sums = el("p", { class: "sums" });
  const slider = el("input", { type: "range", min: "0", "aria-label": "Step", oninput: () => move(+slider.value) });
  const begin = el("input", { type: "number", min: "0", class: "short", "aria-label": "Start at position", oninput: () => { from = Math.max(0, +begin.value || 0); load(); } });
  begin.value = from;
  const button = (label, title, onclick) => el("button", { type: "button", title, onclick: () => { stop(); onclick(); } }, label);
  const play = el("button", { type: "button", title: "Space", onclick: () => (player ? stop() : go()) }, "Play");
  const seek = (dir) => {
    for (let i = at + dir; i >= 0 && i < look.trace.events.length; i += dir) if (look.trace.events[i].kind === "back") return move(i);
  };

  function stop() { clearInterval(player); player = 0; play.textContent = "Play"; }
  function go() {
    if (at === look.trace.events.length - 1) move(0);
    play.textContent = "Pause";
    player = setInterval(() => { if (!main.contains(play) || at >= look.trace.events.length - 1) stop(); else move(at + 1); }, 420);
  }

  function move(to) {
    const events = look.trace.events;
    at = Math.max(0, Math.min(events.length - 1, to));
    const e = events[at], n = look.nodes[e.node];
    slider.value = at;
    show(say, el("b", { class: e.kind }, `${at + 1}. `), look.says[at]);
    show(src, part(bench.pattern, 0, n.from), el("mark", { class: e.kind }, part(bench.pattern, n.from, n.to) || "\u00a0"), part(bench.pattern, n.to));
    const start = events.findLast((x, i) => i <= at && x.kind === "start")?.pos ?? 0;
    const lo = Math.min(e.pos, e.to), hi = Math.max(e.pos, e.to);
    const near = Math.max(0, lo - 60);
    show(txt, near > 0 && "\u2026", chars.slice(near, hi + 60).map((c, i) => {
      const pos = near + i;
      const cls = [pos >= start && pos < e.to && "taken", pos >= lo && pos < hi && "now", pos === e.to && "cursor"].filter(Boolean).join(" ");
      return el("span", { class: cls }, sign(c));
    }), el("span", { class: e.to === chars.length ? "cursor end" : "end" }, "\u00a0"));
    show(rope, close(events, at, chars, look.says, (i) => { stop(); move(i); }));
    show(strip, whole(events, at, chars.length, (i) => { stop(); move(i); }));
    steps();
    held(e);
  }

  function steps() {
    const events = look.trace.events, first = Math.max(0, Math.min(at - 6, events.length - 14));
    list.start = first + 1;
    show(list, events.slice(first, first + 14).map((e, i) => el("li", { "aria-current": first + i === at ? "step" : null }, el("button", { type: "button", class: e.kind, onclick: () => { stop(); move(first + i); } }, look.says[first + i]))));
  }

  function held(e) {
    const g = look.trace.changes.findLast((c) => c.step <= at)?.groups ?? [];
    const rows = look.names.map((name, i) => {
      if (i === 0) return null;
      const [a, b] = [g[2 * i], g[2 * i + 1]];
      return el("tr", {}, el("th", { scope: "row" }, name ? `${i} ${name}` : i), el("td", { class: "code" }, a >= 0 && b >= 0 ? visible(chars.slice(a, b).join("")) || "empty" : "\u2013"));
    });
    show(groups, look.names.length > 1 && el("table", {}, el("caption", {}, "Groups at this step"), el("tbody", {}, rows)), el("p", { class: "quiet" }, plural(e.depth, "way") + " open for later"));
  }

  function summary() {
    const t = look.trace, s = look.straight;
    show(sums, t.result.groups ? "Match" : t.stopped ? el("b", { class: "back" }, "Stopped") : "No match", ` after ${plural(t.result.steps, "step").replace(/\d+/, (n) => (+n).toLocaleString("en"))}; went back ${plural(t.backs, "time").replace(/\d+/, (n) => (+n).toLocaleString("en"))}.`,
      s.why ? ` It needs an engine that goes back: ${s.why}.` : ` An engine that never goes back takes ${s.steps.toLocaleString("en")}.`,
      t.cut && ` The first ${t.events.length.toLocaleString("en")} steps are shown.`);
  }

  async function load() {
    const mine = ++turn;
    stop();
    const b = now();
    const limit = Array.from(b.text).length;
    const next = await post("look", { ...b, from: Math.min(from, limit) });
    if (mine !== turn) return;
    next.nodes = [];
    const walk = (n) => { next.nodes[n.id] = n; n.subs?.forEach(walk); };
    walk(next.root);
    [look, bench, chars] = [next, b, Array.from(b.text)];
    slider.max = look.trace.events.length - 1;
    begin.max = limit;
    summary();
    move(0);
    body.hidden = false;
  }

  const keys = (e) => {
    if (!main.contains(body)) return removeEventListener("keydown", keys);
    if (!look || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return;
    const act = { ArrowRight: () => move(at + 1), ArrowDown: () => move(at + 1), ArrowLeft: () => move(at - 1), ArrowUp: () => move(at - 1), Home: () => move(0), End: () => move(Infinity), b: () => seek(1), B: () => seek(-1) }[e.key];
    if (act) { e.preventDefault(); stop(); act(); }
    if (e.key === " " && e.target.tagName !== "BUTTON") { e.preventDefault(); play.click(); }
  };
  addEventListener("keydown", keys);

  const body = el("div", { hidden: true },
    el("div", { class: "controls" },
      button("First", "Home", () => move(0)), button("Back", "Left arrow", () => move(at - 1)), button("Next", "Right arrow", () => move(at + 1)), button("Last", "End", () => move(Infinity)), play,
      button("Previous return", "Shift+B", () => seek(-1)), button("Next return", "B", () => seek(1)), slider, el("label", {}, "from position ", begin)),
    say,
    el("div", { class: "views" },
      el("div", { class: "drawn" }, rope, strip),
      el("div", { class: "told" }, el("h2", {}, "Where it stands"), src, txt, groups, el("h2", {}, "Steps"), list)),
    sums);
  main.append(el("h1", {}, "Debugger"), el("p", { class: "lead" }, "The rope follows the engine through the text, one line down for each step. Where it goes back, the rope turns red."), body,
    el("p", { class: "examples" }, "Try: ", [["a loop in a loop", "^(a+)+$", "aaaaaaaaaaaa!"], ["greedy and lazy", "<.+>|<.+?>", "<b>knot</b>"], ["a reference", "(\\w)(\\w)\\2\\1", "a noon knot"], ["looking behind", "(?<=\\$)\\d+", "5 or $42"], ["no way back", "(?>a+)ab", "aaab"]].map(([label, pattern, text], i) => [i > 0 && ", ", el("button", { type: "button", class: "link", onclick: () => put({ pattern, text, flags: "" }) }, label)])));
  return load;
}
