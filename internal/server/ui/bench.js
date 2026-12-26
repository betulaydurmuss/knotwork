// The pattern and the text that all pages look at. They stand in the
// address, so a link holds all there is to see.

import { el, part, show } from "./dom.js";

const pattern = document.getElementById("pattern");
const text = document.getElementById("text");
const mistake = document.getElementById("mistake");
const boxes = {};
let changed = () => {};

const about = { i: "upper and lower case are the same", m: "^ and $ hold at every line", s: "a dot takes line breaks, too", x: "blanks in the pattern do not count" };

export const now = () => ({ pattern: pattern.value, flags: Object.keys(boxes).filter((f) => boxes[f].checked).join(""), text: text.value });

export function put(next) {
  const all = { ...now(), ...next };
  pattern.value = all.pattern;
  text.value = all.text;
  for (const [f, box] of Object.entries(boxes)) box.checked = all.flags.includes(f);
  changed();
}

export const query = () => {
  const b = now();
  return new URLSearchParams({ p: b.pattern, ...(b.flags && { f: b.flags }), t: b.text }).toString();
};

// read takes over what stands in an address.
export function read(search) {
  const q = new URLSearchParams(search);
  if (!q.has("p")) return false;
  const next = { pattern: q.get("p"), flags: q.get("f") ?? "", text: q.get("t") ?? "" };
  const old = now();
  if (Object.keys(next).every((k) => next[k] === old[k])) return false;
  put(next);
  return true;
}

export function start(onChange) {
  changed = onChange;
  show(document.getElementById("flags"), Object.entries(about).map(([f, title]) => el("label", { title }, boxes[f] = el("input", { type: "checkbox", onchange: () => changed() }), f)));
  pattern.addEventListener("input", () => changed());
  text.addEventListener("input", () => changed());
}

// complain shows a mistake below the pattern, with the place it is at.
export function complain(err) {
  mistake.hidden = !err;
  pattern.setAttribute("aria-invalid", err ? "true" : "false");
  if (!err) return;
  if (err.at === undefined) {
    show(mistake, err.message);
    return;
  }
  const src = pattern.value;
  show(mistake, el("code", {}, part(src, 0, err.at), el("mark", {}, part(src, err.at, err.at + 1) || "\u00a0"), part(src, err.at + 1)), " ", err.message);
}
