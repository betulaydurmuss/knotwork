import { post } from "./api.js";
import { now } from "./bench.js";
import { copyButton, el, field, plural, show, visible } from "./dom.js";

let template = "[$&]";

export function matches(main) {
  const marked = el("p", { class: "code marked" }), table = el("div", { class: "scroll" }), count = el("p", {});
  const out = el("pre", { class: "code" }), wrong = el("p", { class: "back", role: "alert", hidden: true });
  const box = el("input", { class: "code", id: "with", spellcheck: "false", autocomplete: "off", value: template, oninput: () => { template = box.value; replace(); } });
  let turn = 0, second = 0;

  async function replace() {
    const mine = ++second;
    try {
      const r = await post("replace", { ...now(), with: template });
      if (mine !== second) return;
      out.textContent = r.text;
      wrong.hidden = true;
    } catch (err) {
      if (mine !== second) return;
      wrong.textContent = err.message;
      wrong.hidden = false;
    }
  }

  async function load() {
    const mine = ++turn, b = now();
    const look = await post("look", b);
    if (mine !== turn) return;
    const chars = Array.from(b.text), found = look.matches.found;
    const kids = [];
    let at = 0;
    found.forEach((m, i) => {
      const { from, to } = m.groups[0];
      kids.push(chars.slice(at, from).join(""), el("mark", { class: from === to ? "empty" : i % 2 ? "odd" : "", title: `match ${i + 1}, ${from} to ${to}` }, chars.slice(from, to).join("")));
      at = to;
    });
    show(marked, kids, chars.slice(at).join(""));
    count.textContent = `${found.length === 1 ? "1 match" : found.length + " matches"}, ${plural(look.matches.steps, "step")}${look.matches.stopped ? "; stopped, this takes too long" : ""}.`;
    show(table, found.length > 0 && el("table", {}, el("thead", {}, el("tr", {}, ["No", "Place", ...look.names.map((n, i) => (i === 0 ? "Match" : n ? `${i} ${n}` : `Group ${i}`)), "Steps"].map((h) => el("th", { scope: "col" }, h)))),
      el("tbody", {}, found.slice(0, 200).map((m, i) => el("tr", {}, el("td", {}, i + 1), el("td", {}, `${m.groups[0].from}\u2013${m.groups[0].to}`), m.groups.map((g) => el("td", { class: g.from < 0 ? "quiet" : "code" }, g.from < 0 ? "no part" : visible(g.text) || el("i", {}, "empty"))), el("td", {}, m.steps))))));
    await replace();
  }

  main.append(el("h1", {}, "Matches"), marked, count, table,
    el("h2", {}, "Replace"), field("Put in the place of each match", box), el("p", { class: "quiet" }, "$1 and ${name} stand for groups, $& for the match, $$ for a dollar sign."), wrong, out, copyButton("Copy", () => out.textContent));
  return load;
}
