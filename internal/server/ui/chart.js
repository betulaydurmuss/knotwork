// Draws how the steps grow with the length of the text. The scale of the
// steps is logarithmic: a straight line up is an explosion.

import { el, hint, svg, unhint } from "./dom.js";

const w = 620, h = 270, left = 74, right = 150, top = 26, bottom = 38;

export function chart(runs, straight) {
  const longest = Math.max(...runs.map((r) => r.length)), most = Math.ceil(Math.log10(Math.max(...runs.map((r) => r.steps), 10)));
  const x = (n) => left + (n / longest) * (w - left - right), y = (n) => h - bottom - (Math.log10(Math.max(1, n)) / most) * (h - top - bottom);
  const node = svg("svg", { viewBox: `0 0 ${w} ${h}`, class: "chart", role: "img", "aria-label": "Steps by length of the text; the table holds the numbers" });
  for (let p = 0; p <= most; p++) node.append(svg("line", { x1: left, x2: w - right, y1: y(10 ** p), y2: y(10 ** p), class: "grid" }), svg("text", { x: left - 8, y: y(10 ** p) + 4, "text-anchor": "end" }, (10 ** p).toLocaleString("en")));
  const step = [1, 2, 5, 10, 20, 50, 100, 200, 500].find((s) => longest / s <= 7) ?? 1000;
  for (let n = 0; n <= longest; n += step) node.append(svg("text", { x: x(n), y: h - bottom + 18, "text-anchor": "middle" }, n));
  node.append(svg("text", { x: (left + w - right) / 2, y: h - 4, "text-anchor": "middle" }, "characters"), svg("text", { x: left - 8, y: top - 14, "text-anchor": "end" }, "steps"));
  const draw = (values, cls, name) => {
    node.append(svg("path", { d: "M" + values.map((v, i) => `${x(runs[i].length)} ${y(v)}`).join("L"), class: cls }));
    values.forEach((v, i) => node.append(svg("circle", { cx: x(runs[i].length), cy: y(v), r: 4, class: cls })));
    node.append(svg("text", { x: x(longest) + 10, y: y(values.at(-1)) + 4, class: "name" }, name));
  };
  if (straight) draw(straight, "straight", "never goes back");
  draw(runs.map((r) => r.steps), "goes", "goes back");
  const line = svg("line", { y1: top, y2: h - bottom, class: "aim", visibility: "hidden" });
  node.append(line);
  node.append(svg("rect", { x: left, y: top, width: w - left - right, height: h - top - bottom, class: "hit",
    onpointermove: (e) => {
      const box = node.getBoundingClientRect(), at = (e.clientX - box.left) / box.width * w;
      const i = runs.reduce((best, r, k) => (Math.abs(x(r.length) - at) < Math.abs(x(runs[best].length) - at) ? k : best), 0);
      line.setAttribute("x1", x(runs[i].length)); line.setAttribute("x2", x(runs[i].length)); line.setAttribute("visibility", "visible");
      hint(e, `${runs[i].length} characters`, `goes back: ${steps(runs[i])}`, straight && `never goes back: ${straight[i].toLocaleString("en")}`);
    },
    onpointerleave: () => { line.setAttribute("visibility", "hidden"); unhint(); } }));
  return el("figure", {}, node, el("details", {}, el("summary", {}, "The numbers"), el("table", {}, el("thead", {}, el("tr", {}, ["Characters", "Goes back", straight && "Never goes back"].filter(Boolean).map((t) => el("th", { scope: "col" }, t)))),
    el("tbody", {}, runs.map((r, i) => el("tr", {}, el("td", {}, r.length), el("td", {}, steps(r)), straight && el("td", {}, straight[i].toLocaleString("en"))))))));
}

const steps = (r) => (r.stopped ? "stopped at " : "") + r.steps.toLocaleString("en");
