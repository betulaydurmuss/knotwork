import { get } from "./api.js";
import { put, query } from "./bench.js";
import { el, show, visible } from "./dom.js";

export function library(main) {
  const list = el("tbody", {});
  main.append(el("h1", {}, "Library"), el("p", { class: "lead" }, "Patterns that were checked: each has tests, and no text was found that makes one slow."),
    el("table", { class: "shelf" }, el("thead", {}, el("tr", {}, ["Name", "Pattern", "Takes", "Refuses"].map((h) => el("th", { scope: "col" }, h)))), list));
  get("library").then((ts) => show(list, ts.map((t) => el("tr", {},
    el("th", { scope: "row" }, el("button", { type: "button", class: "link", onclick: () => { put({ pattern: t.pattern, flags: t.flags ?? "", text: t.match[0] || t.match[1] }); location.hash = "#/meaning?" + query(); } }, t.name)),
    el("td", { class: "code pattern" }, t.pattern, t.flags && el("i", {}, " flags " + t.flags)),
    [t.match, t.reject].map((all) => el("td", { class: "code" }, all.slice(0, 2).map((s) => el("div", {}, visible(s) || el("i", {}, "empty")))))))));
}
