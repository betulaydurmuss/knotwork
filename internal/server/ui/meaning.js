import { post } from "./api.js";
import { now } from "./bench.js";
import { el, show } from "./dom.js";
import { rail } from "./rail.js";

export function meaning(main) {
  const drawing = el("div", { class: "scroll", tabindex: "0", "aria-label": "Drawing" }), words = el("tbody", {});
  let turn = 0;
  main.append(el("h1", {}, "Meaning"), el("p", { class: "lead" }, "Follow the track from left to right: each way through is a text the pattern takes."), drawing,
    el("table", { class: "words" }, el("thead", {}, el("tr", {}, el("th", { scope: "col" }, "Part"), el("th", { scope: "col" }, "Meaning"))), words));
  const light = (id, on) => {
    for (const n of drawing.querySelectorAll(`[data-node="${id}"]`)) n.classList.toggle("lit", on);
  };
  return async () => {
    const mine = ++turn, b = now();
    const look = await post("look", { pattern: b.pattern, flags: b.flags, text: "" });
    if (mine !== turn) return;
    show(drawing, rail(look.root, b.pattern));
    show(words, look.explain.map((l) => {
      const cell = el("td", { class: "code" }, l.text || "\u00a0");
      cell.style.paddingLeft = 10 + l.depth * 20 + "px";
      return el("tr", { onpointerenter: () => light(l.node, true), onpointerleave: () => light(l.node, false) }, cell, el("td", {}, l.what));
    }));
  };
}
