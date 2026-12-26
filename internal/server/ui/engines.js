import { get, post } from "./api.js";
import { now } from "./bench.js";
import { copyButton, el, show } from "./dom.js";

export function engines(main) {
  const list = el("div", { class: "engines" }), table = el("div", { class: "scroll" });
  let turn = 0;
  main.append(el("h1", {}, "Engines"), el("p", { class: "lead" }, "How to write the pattern elsewhere, and what it means there. The notes follow the documentation of the engines; only Go and JavaScript were run to compare."), list, el("h2", {}, "Who reads what"), table);
  get("meta").then((m) => show(table, el("table", {}, el("thead", {}, el("tr", {}, el("th", { scope: "col" }, "Syntax"), m.engines.map((e) => el("th", { scope: "col" }, e.name)), el("th", { scope: "col" }, "Note"))),
    el("tbody", {}, m.features.map((f) => el("tr", {}, el("th", { scope: "row", class: "code" }, f.what), [...f.reads].map((r) => el("td", { class: r === "y" ? "" : "quiet" }, r === "y" ? "yes" : "no")), el("td", {}, f.note)))))));
  const notes = (kind, ps) => ps.map((p) => el("li", {}, el("b", {}, kind), " ", el("code", {}, p.what), p.note && ": " + p.note));
  return async () => {
    const mine = ++turn;
    const rs = await post("port", now());
    if (mine !== turn) return;
    show(list, rs.map((r) => el("section", { class: r.works ? "" : "no" }, el("h3", {}, r.engine.name),
      el("p", {}, r.works ? (r.changed ? "Has to be written like this:" : "Reads it as it is.") : "Cannot do this."),
      r.works && el("p", { class: "code out" }, el("span", {}, r.pattern || "\u00a0"), r.flags && el("i", {}, "flags " + r.flags), copyButton("Copy", () => r.pattern)),
      (r.refused.length > 0 || r.differs.length > 0) && el("ul", {}, notes("Refused", r.refused), notes("Differs", r.differs)))));
  };
}
