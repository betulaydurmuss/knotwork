import { get } from "./api.js";
import { el } from "./dom.js";

export function about(main) {
  const version = el("span", {});
  get("meta").then((m) => { version.textContent = m.version; });
  const keys = [["Right, Left", "a step on, a step back"], ["Home, End", "the first step, the last one"], ["B, Shift+B", "the next place where the engine goes back, the one before"], ["Space", "play, pause"]];
  main.append(el("h1", {}, "About"), el("p", { class: "lead" }, "knotwork ", version, " is an engine for regular expressions that shows its work."),
    el("h2", {}, "What a step is"), el("p", {}, "One step is one try of one part of the pattern: a character that fits or does not, a condition, a choice, a return. Moves inside of the engine, such as the start of a group, do not count. Other engines count in other ways and skip hopeless starts, so their numbers differ; how fast the numbers grow does not."),
    el("h2", {}, "What a pattern means"), el("p", {}, "The engine follows the rules of JavaScript with the flag u, and adds atomic groups, possessive repeats, \\A, \\z, comments and free spacing. Each turn of a loop forgets the groups inside of it, and a reference to a group that took no part fits and takes nothing."),
    el("h2", {}, "What the safety check can tell"), el("p", {}, "It looks for a word that a loop can read in two ways, or that two loops can share, and then runs the pattern on that word. A pattern is only called slow after its steps were counted. Looks, references and atomic groups are left out of the search, so a pattern called steady is not proven to be so."),
    el("h2", {}, "Keys of the debugger"), el("table", {}, el("tbody", {}, keys.map(([k, what]) => el("tr", {}, el("th", { scope: "row" }, k), el("td", {}, what))))),
    el("h2", {}, "What stays here"), el("p", {}, "The pattern and the text stand in the address of this page and go to the program that serves it, and nowhere else."));
}
