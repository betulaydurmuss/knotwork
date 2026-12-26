import { get } from "./api.js";
import { put } from "./bench.js";
import { el, show } from "./dom.js";

export function rules(main, aim) {
  const list = el("div", { class: "rules" });
  main.append(el("h1", {}, "Rules"), el("p", { class: "lead" }, "What the safety page and ", el("code", {}, "knotwork check"), " look for. Press an example to put it above."), list);
  const example = (p) => el("button", { type: "button", class: "code", onclick: () => put({ pattern: p, flags: "" }) }, p);
  get("meta").then((m) => {
    show(list, m.rules.map((r) => el("section", { id: r.id, class: r.id === aim ? "aim" : "" }, el("h2", {}, r.id, " ", el("b", { class: r.severity }, r.severity), " ", r.title), el("p", {}, r.why), el("p", { class: "pair" }, "Found in ", example(r.bad), " better ", example(r.good)))));
    if (aim) document.getElementById(aim)?.scrollIntoView({ block: "center" });
  });
}
