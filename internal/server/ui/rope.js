// Draws a run as a rope: from left to right through the text, one line down
// for each step. Going back lays a loop.

import { sign, svg } from "./dom.js";

const cell = 22, row = 15, left = 40, top = 34;

// strands cuts the way of the engine into pieces of the same colour.
export function strands(events, x, y) {
  const out = [];
  let cur = null, last = null;
  const go = (back, from, to) => {
    if (!cur || cur.back !== back) out.push(cur = { back, d: `M${from.join(" ")}` });
    const dy = to[1] - from[1];
    cur.d += back && from[0] !== to[0]
      ? `C${from[0] + 26} ${from[1] + dy * 0.9} ${to[0] - 26} ${to[1] - dy * 0.9} ${to.join(" ")}`
      : `C${from[0]} ${from[1] + dy * 0.55} ${to[0]} ${to[1] - dy * 0.55} ${to.join(" ")}`;
  };
  events.forEach((e, i) => {
    if (e.kind === "start") { cur = null; last = [x(e.to), y(i)]; return; }
    const to = [x(e.to), y(i)];
    if (last) go(e.kind === "back" || e.kind === "none", last, to);
    last = to;
  });
  return out;
}

// close draws the steps around the one that is shown.
export function close(events, at, chars, says, choose) {
  const rows = 26;
  const from = Math.max(0, Math.min(at - 13, events.length - rows)), to = Math.min(events.length, from + rows);
  const some = events.slice(from, to);
  const columns = 30;
  const first = Math.max(0, Math.min(events[at].to - 15, chars.length + 1 - columns));
  const width = Math.min(columns, chars.length + 1);
  const x = (pos) => left + (pos - first) * cell, y = (i) => top + i * row;
  const w = left + width * cell, h = top + rows * row;
  const node = svg("svg", { viewBox: `0 0 ${Math.max(w, 380)} ${h}`, width: Math.max(w, 380), height: h, class: "rope", role: "img", "aria-label": `Steps ${from + 1} to ${to} of the run; step ${at + 1}: ${says[at]}` });
  for (let c = 0; c < width; c++) {
    const pos = first + c;
    node.append(svg("line", { x1: x(pos), x2: x(pos), y1: top - 8, y2: h - 4, class: "grid" }));
    if (pos < chars.length) node.append(svg("text", { x: x(pos) + cell / 2, y: 16, class: pos === events[at].pos ? "here" : "" }, sign(chars[pos])));
  }
  node.append(svg("rect", { x: 0, y: y(at - from) - row / 2, width: Math.max(w, 380), height: row, class: "row" }));
  const inside = svg("g", {});
  for (const s of strands(some, x, y)) inside.append(svg("path", { d: s.d, class: s.back ? "back" : "on" }));
  some.forEach((e, i) => {
    if (e.kind === "fail") inside.append(svg("path", { d: `M${x(e.to) - 3.5} ${y(i) - 3.5}l7 7m0-7l-7 7`, class: "stop" }));
    if (e.kind === "choose") inside.append(svg("circle", { cx: x(e.to), cy: y(i), r: 3, class: "open" }));
    if (e.kind === "found") inside.append(svg("circle", { cx: x(e.to), cy: y(i), r: 5, class: "found" }));
  });
  node.append(inside);
  some.forEach((_, i) => {
    if ((from + i + 1) % 5 === 0 || from + i === at) node.append(svg("text", { x: 30, y: y(i) + 4, class: "no" + (from + i === at ? " here" : "") }, String(from + i + 1)));
    node.append(svg("rect", { x: 0, y: y(i) - row / 2, width: Math.max(w, 380), height: row, class: "hit", onclick: () => choose(from + i) }, svg("title", {}, `${from + i + 1}: ${says[from + i]}`)));
  });
  return node;
}

// whole draws all steps on a narrow strip.
export function whole(events, at, length, choose) {
  const w = 120, h = 424;
  const x = (pos) => 8 + (pos / Math.max(1, length)) * (w - 16), y = (i) => 6 + (i / Math.max(1, events.length - 1)) * (h - 12);
  const pick = (e) => {
    const box = node.getBoundingClientRect();
    choose(Math.max(0, Math.min(events.length - 1, Math.round(((e.clientY - box.top) / box.height * h - 6) / (h - 12) * (events.length - 1)))));
  };
  const node = svg("svg", { viewBox: `0 0 ${w} ${h}`, width: w, height: h, class: "whole", "aria-hidden": "true", onpointerdown: pick, onpointermove: (e) => { if (e.buttons) pick(e); } });
  const thin = Math.max(1, Math.ceil(events.length / 1500));
  const some = events.filter((e, i) => i % thin === 0 || e.kind === "start");
  const place = thin === 1 ? y : (i) => 6 + (i / Math.max(1, some.length - 1)) * (h - 12);
  for (const s of strands(some, x, place)) node.append(svg("path", { d: s.d, class: s.back ? "back" : "on" }));
  node.append(svg("line", { x1: 0, x2: w, y1: y(at), y2: y(at), class: "row" }));
  return node;
}
