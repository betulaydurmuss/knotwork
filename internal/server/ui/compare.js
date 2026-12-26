import { post } from "./api.js";
import { now, put } from "./bench.js";
import { el, field, show, visible } from "./dom.js";

let other = "";

export function compare(main) {
  const box = el("input", { class: "code", id: "other", spellcheck: "false", autocomplete: "off", value: other, oninput: () => { other = box.value; clearTimeout(timer); timer = setTimeout(load, 220); } });
  const out = el("div", {});
  let turn = 0, timer = 0;
  const span = (s) => (s[0] < 0 ? "no match" : `${s[0]}\u2013${s[1]}`);

  async function load() {
    const mine = ++turn;
    if (!box.value) return show(out, el("p", { class: "quiet" }, "Write a second pattern to compare."));
    const b = now();
    await post("port", b); // tells a mistake in the first pattern from one in the second
    try {
      const c = await post("compare", { ...b, other: box.value });
      if (mine !== turn) return;
      show(out, el("p", { class: "verdict" }, el("strong", {}, c.differences.length ? "They differ." : "No difference was found."), ` ${c.tried} texts were tried${c.differences.length ? "" : "; that is no proof that there is none"}.`),
        el("p", {}, `The first took ${c.stepsA.toLocaleString("en")} steps, the second ${c.stepsB.toLocaleString("en")}.`, c.stopped > 0 && ` ${c.stopped} took too long to tell.`),
        c.differences.length > 0 && el("table", {}, el("thead", {}, el("tr", {}, ["Text", "First", "Second", ""].map((h) => el("th", { scope: "col" }, h)))),
          el("tbody", {}, c.differences.map((d) => el("tr", {}, el("td", { class: "code" }, visible(d.text) || el("i", {}, "empty")), el("td", {}, span(d.a)), el("td", {}, span(d.b)), el("td", {}, el("button", { type: "button", onclick: () => put({ text: d.text }) }, "Take this text")))))));
    } catch (err) {
      if (mine === turn) show(out, el("p", { class: "back", role: "alert" }, err.message));
    }
  }
  main.append(el("h1", {}, "Compare"), el("p", { class: "lead" }, "Looks for texts that two patterns treat differently: the text above, and hundreds that are made up from both."), field("Second pattern", box),
    el("p", {}, el("button", { type: "button", onclick: () => { const b = now(); [box.value, other] = [b.pattern, b.pattern]; load(); } }, "Copy the first one here")), out);
  return load;
}
