// Draws a pattern as a track: every way from the left end to the right one
// is a text the pattern takes.

import { part, svg, visible } from "./dom.js";

const gap = 14, turn = 9, high = 26;
const wide = (text) => Math.max(20, Array.from(text).length * 7.6 + 16);

// Each piece knows its width, how far it reaches above and below its line,
// and how to draw itself at a place.
const box = (text, cls, id) => {
  const shown = Array.from(text).length > 34 ? Array.from(text).slice(0, 33).join("") + "\u2026" : text;
  const w = wide(shown);
  return { w, up: high / 2, down: high / 2, draw: (g, x, y) => {
    g.append(svg("g", { class: "piece " + cls, "data-node": id },
      svg("rect", { x, y: y - high / 2, width: w, height: high, rx: cls === "char" ? 13 : 2 }), svg("text", { x: x + w / 2, y: y + 4.5 }, shown)));
  } };
};
const track = (g, d) => g.append(svg("path", { d, class: "track" }));
const none = { w: 24, up: 4, down: 4, draw: (g, x, y) => track(g, `M${x} ${y}h24`) };

const row = (parts) => parts.length === 0 ? none : {
  w: parts.reduce((s, p) => s + p.w, 0) + gap * (parts.length - 1), up: Math.max(...parts.map((p) => p.up)), down: Math.max(...parts.map((p) => p.down)),
  draw: (g, x, y) => parts.forEach((p, i) => { p.draw(g, x, y); x += p.w; if (i < parts.length - 1) track(g, `M${x} ${y}h${gap}`); x += gap; }),
};

function choice(parts) {
  const w = Math.max(...parts.map((p) => p.w)) + 4 * turn;
  const ys = [0];
  for (let i = 1; i < parts.length; i++) ys.push(ys[i - 1] + parts[i - 1].down + parts[i].up + 8);
  return { w, up: parts[0].up, down: ys.at(-1) + parts.at(-1).down, draw: (g, x, y) => parts.forEach((p, i) => {
    const inner = x + (w - p.w) / 2, line = y + ys[i];
    if (i === 0) track(g, `M${x} ${y}H${inner}M${inner + p.w} ${y}H${x + w}`);
    else track(g, `M${x} ${y}q${turn} 0 ${turn} ${turn}V${line - turn}q0 ${turn} ${turn} ${turn}H${inner}M${inner + p.w} ${line}H${x + w - 2 * turn}q${turn} 0 ${turn} ${-turn}V${y + turn}q0 ${-turn} ${turn} ${-turn}`);
    p.draw(g, inner, line);
  }) };
}

function frame(p, label, id, cls = "") {
  const w = Math.max(p.w + 20, wide(label) - 4);
  return { w, up: p.up + 22, down: p.down + 8, draw: (g, x, y) => {
    const inner = x + (w - p.w) / 2;
    g.append(svg("g", { class: "frame " + cls, "data-node": id }, svg("rect", { x, y: y - p.up - 8, width: w, height: p.up + p.down + 16, rx: 3 }), svg("text", { x: x + 4, y: y - p.up - 12 }, label)));
    track(g, `M${x} ${y}H${inner}M${inner + p.w} ${y}H${x + w}`);
    p.draw(g, inner, y);
  } };
}

function loop(p, min, max, mode, id) {
  const skip = min === 0, again = max !== 1;
  const many = max === -1 ? (min > 1 ? `${min} or more` : "") : max === 1 ? "" : min === max ? `${min} times` : `${min} to ${max} times`;
  const note = [many, mode === "greedy" ? "" : mode].filter(Boolean).join(", ");
  const w = Math.max(p.w, wide(note) - 16) + 4 * turn, up = p.up + (skip ? 12 : 0), low = p.down + 10;
  return { w, up, down: again ? low + (note ? 14 : 2) : p.down + (note ? 16 : 0), draw: (g, x, y) => {
    const inner = x + (w - p.w) / 2;
    track(g, `M${x} ${y}H${inner}M${inner + p.w} ${y}H${x + w}`);
    if (skip) track(g, `M${x} ${y}q${turn} 0 ${turn} ${-turn}V${y - up + turn}q0 ${-turn} ${turn} ${-turn}H${x + w - 2 * turn}q${turn} 0 ${turn} ${turn}V${y - turn}q0 ${turn} ${turn} ${turn}`);
    if (again) track(g, `M${inner + p.w} ${y}q${turn} 0 ${turn} ${turn}V${y + low - turn}q0 ${turn} ${-turn} ${turn}H${inner}q${-turn} 0 ${-turn} ${-turn}V${y + turn}q0 ${-turn} ${turn} ${-turn}`);
    if (note) g.append(svg("text", { x: x + w / 2, y: y + (again ? low : p.down) + 13, class: "note", "data-node": id }, note));
    p.draw(g, inner, y);
  } };
}

const places = { linestart: "line start", lineend: "line end", textstart: "start", textend: "end", word: "word edge", notword: "no word edge" };

function piece(n, source) {
  const text = part(source, n.from, n.to), sub = () => piece(n.subs[0], source);
  switch (n.op) {
    case "empty": return none;
    case "char": return box(visible(String.fromCodePoint(n.rune ?? 0)), "char", n.id);
    case "class": return box(text === "." ? "any character" : text, "class", n.id);
    case "concat": return row(join(n.subs, source));
    case "alternate": return choice(n.subs.map((s) => piece(s, source)));
    case "repeat": return loop(sub(), n.min ?? 0, n.max ?? 0, n.mode, n.id);
    case "capture": return frame(sub(), `group ${n.num}${n.name ? " " + n.name : ""}`, n.id);
    case "atomic": return frame(sub(), "never gives back", n.id, "look");
    case "group": return sub();
    case "look": return frame(sub(), `${n.behind ? "before" : "after"} this ${n.not ? "is not" : "is"}`, n.id, "look");
    case "backref": return box(`group ${n.name ?? n.num} again`, "place", n.id);
  }
  return box(places[n.op], "place", n.id);
}

// join puts characters that follow each other into one box.
function join(subs, source) {
  const out = [];
  for (let i = 0; i < subs.length; i++) {
    let end = i;
    while (subs[end]?.op === "char") end++;
    if (end - i > 1) {
      out.push(box(subs.slice(i, end).map((s) => visible(String.fromCodePoint(s.rune ?? 0))).join(""), "char", subs[i].id));
      i = end - 1;
    } else out.push(piece(subs[i], source));
  }
  return out;
}

export function rail(root, source) {
  const p = piece(root, source);
  const w = p.w + 64, h = p.up + p.down + 24, y = p.up + 12;
  const node = svg("svg", { width: w, height: h, viewBox: `0 0 ${w} ${h}`, class: "rail", role: "img", "aria-label": "The pattern as a track; the table below says the same in words" });
  track(node, `M12 ${y}h20M${w - 32} ${y}h20`);
  node.append(svg("circle", { cx: 9, cy: y, r: 4 }), svg("circle", { cx: w - 9, cy: y, r: 4 }));
  p.draw(node, 32, y);
  return node;
}
