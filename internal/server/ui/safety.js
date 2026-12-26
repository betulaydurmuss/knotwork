import { post } from "./api.js";
import { now, put, query } from "./bench.js";
import { chart } from "./chart.js";
import { el, part, show, visible } from "./dom.js";

const verdict = (r) => ({
  explodes: ["The steps explode", "A few more characters double them. Whoever may choose the text can stop the program."],
  slow: [r.power > 2 ? `The steps grow with the length to the power of ${r.power}` : "The steps grow with the square of the length", r.search ? "The pattern is tried again at every position. Harmless on short texts." : "Harmless on short texts; limit how long they may be."],
  unknown: ["Too large to tell", "The pattern has too many parts for this check."],
  steady: ["Steady", "No text was found that takes more than its share of steps."],
})[r.verdict];

export function safety(main) {
  const body = el("div", {});
  let turn = 0;
  main.append(el("h1", {}, "Safety"), body);

  const attack = (a) => {
    const text = (n) => a.prefix + a.pump.repeat(n) + a.suffix;
    const many = Math.max(1, Math.min(12, Math.floor(24 / Array.from(a.pump).length)));
    return el("p", {}, "The text that does it: ", a.prefix && [el("code", {}, visible(a.prefix)), ", then "], el("code", {}, visible(a.pump)), " again and again", a.suffix && [", then ", el("code", {}, visible(a.suffix))], ". ",
      el("button", { type: "button", onclick: () => { put({ text: text(many) }); location.hash = "#/debug?" + query(); } }, "Watch it in the debugger"));
  };

  const finding = (f, pattern) => el("li", {}, el("a", { href: "#/rules/" + f.rule + "?" + query() }, f.rule), " ", el("b", { class: f.severity }, f.severity), " ", f.msg,
    el("div", { class: "code source" }, part(pattern, 0, f.from), el("mark", {}, part(pattern, f.from, f.to) || "\u00a0"), part(pattern, f.to)),
    f.canFix && el("button", { type: "button", onclick: () => put({ pattern: part(pattern, 0, f.from) + (f.fix ?? "") + part(pattern, f.to) }) }, f.fix ? ["Write ", el("code", {}, f.fix)] : "Leave it out"));

  return async () => {
    const mine = ++turn, b = now();
    const s = await post("check", b);
    if (mine !== turn) return;
    const [title, more] = verdict(s.report);
    show(body, el("p", { class: "verdict " + s.report.verdict }, el("strong", {}, title + "."), " ", more),
      s.report.attack && attack(s.report.attack), s.report.runs && chart(s.report.runs, s.straight),
      el("h2", {}, "Findings"), s.findings.length ? el("ul", { class: "findings" }, s.findings.map((f) => finding(f, b.pattern))) : el("p", {}, "Nothing to complain about."),
      s.fixed && s.findings.filter((f) => f.canFix).length > 1 && el("p", {}, el("button", { type: "button", onclick: () => put({ pattern: s.fixed }) }, "Make all repairs"), " ", el("code", {}, s.fixed)));
  };
}
