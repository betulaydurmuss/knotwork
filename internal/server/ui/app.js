import { complain, query, read, start } from "./bench.js";
import { el, show } from "./dom.js";
import { debug } from "./debug.js";
import { matches } from "./matches.js";
import { meaning } from "./meaning.js";
import { safety } from "./safety.js";
import { engines } from "./engines.js";
import { compare } from "./compare.js";
import { tests } from "./tests.js";
import { library } from "./library.js";
import { rules } from "./rules.js";
import { about } from "./about.js";

// A page draws itself into a node. If it returns a function, that one is
// called when the pattern or the text changes; otherwise the page does not
// depend on them.
const pages = {
  debug: ["Debugger", debug], matches: ["Matches", matches], meaning: ["Meaning", meaning], safety: ["Safety", safety], engines: ["Engines", engines],
  compare: ["Compare", compare], tests: ["Tests", tests], library: ["Library", library], rules: ["Rules", rules], about: ["About", about],
};

const main = document.getElementById("main");
const nav = document.getElementById("nav");
let page = "", refresh = null, timer = 0;

const parts = () => {
  const [path, search = ""] = location.hash.replace(/^#\/?/, "").split("?");
  const [name, arg = ""] = path.split("/");
  return { name: pages[name] ? name : "debug", arg: decodeURIComponent(arg), search };
};

function links() {
  const { name } = parts();
  show(nav, Object.entries(pages).map(([id, [title]]) => el("a", { href: `#/${id}?${query()}`, "aria-current": id === name ? "page" : null }, title)));
}

function changed() {
  clearTimeout(timer);
  timer = setTimeout(() => {
    const { name, arg } = parts();
    history.replaceState(null, "", `#/${name}${arg ? "/" + encodeURIComponent(arg) : ""}?${query()}`);
    links();
    update();
  }, 220);
}

async function update() {
  try {
    await refresh?.();
    if (refresh) complain(null);
  } catch (err) {
    complain(err);
  }
}

function route() {
  const { name, arg, search } = parts();
  read(search);
  clearTimeout(timer);
  links();
  document.title = pages[name][0] + " - knotwork";
  const same = name === page;
  page = name;
  main.replaceChildren();
  main.dataset.page = name;
  complain(null);
  refresh = pages[name][1](main, arg) ?? null;
  update();
  if (!same) scrollTo(0, 0);
}

start(changed);
if (!location.hash.includes("?")) history.replaceState(null, "", "#/debug?" + new URLSearchParams({ p: "^(\\w+\\s?)*$", t: "tie a knot!" }));
addEventListener("hashchange", route);
route();
