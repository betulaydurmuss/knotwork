import { post } from "./api.js";
import { now } from "./bench.js";
import { copyButton, el, plural, show, visible } from "./dom.js";

let kept = JSON.stringify({ tests: [{ name: "day", pattern: "^\\d{4}-\\d\\d-\\d\\d$", match: ["2024-05-01"], reject: ["2024-5-1", "May"], safe: "steady" }] }, null, 2);

export function tests(main) {
  const box = el("textarea", { class: "code", id: "tests", rows: 16, spellcheck: "false", oninput: () => { kept = box.value; } }, kept);
  const out = el("div", { "aria-live": "polite" });
  const add = () => {
    const b = now();
    try {
      const file = JSON.parse(box.value);
      let n = 1;
      while (file.tests.some((t) => t.name === "pattern " + n)) n++;
      file.tests.push({ name: "pattern " + n, pattern: b.pattern, ...(b.flags && { flags: b.flags }), match: [b.text], reject: [] });
      kept = box.value = JSON.stringify(file, null, 2);
    } catch {
      show(out, el("p", { class: "back", role: "alert" }, "The tests are no JSON, so nothing can be added."));
    }
  };
  const run = async () => {
    try {
      const rs = await post("test", JSON.parse(box.value));
      const bad = rs.filter((r) => r.failures.length).length;
      show(out, el("p", { class: "verdict" }, el("strong", {}, bad ? `${plural(bad, "test")} failed.` : "All tests hold.")),
        el("table", {}, el("thead", {}, el("tr", {}, ["Test", "State", "Checks", "Most steps"].map((h) => el("th", { scope: "col" }, h)))),
          el("tbody", {}, rs.map((r) => el("tr", {}, el("td", {}, r.name), el("td", {}, r.failures.length ? el("ul", {}, r.failures.map((f) => el("li", { class: "back" }, f.text && [el("code", {}, visible(f.text)), " "], f.msg))) : "holds"), el("td", {}, r.checks), el("td", {}, r.steps))))));
    } catch (err) {
      show(out, el("p", { class: "back", role: "alert" }, err.message));
    }
  };
  main.append(el("h1", {}, "Tests"), el("p", { class: "lead" }, "The same file runs with ", el("code", {}, "knotwork test"), ". Nothing is kept here: copy it when you are done."),
    el("label", { for: "tests" }, "knotwork.json"), box,
    el("p", { class: "buttons" }, el("button", { type: "button", onclick: run }, "Run the tests"), el("button", { type: "button", onclick: add }, "Add the pattern above"), copyButton("Copy", () => box.value)), out);
}
