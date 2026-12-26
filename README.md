<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="knotwork" width="430">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/knotwork/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/knotwork/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/knotwork/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/knotwork/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <img src="https://img.shields.io/badge/go-1.25-17402f" alt="Go 1.25">
  <img src="https://img.shields.io/badge/license-MIT-17402f" alt="MIT license">
</p>

knotwork is an engine for regular expressions that shows its work. It draws every
step of a search, so you can see where a pattern goes back and why it does not
match. It finds patterns that a short text can keep busy for years, and hands you
that text.

It is one binary without dependencies, with its own parser and two engines of its
own: one that goes back, like those of most languages, and one that never does.

![The debugger: a rope follows the engine through the text and turns red where it goes back](docs/screenshots/debug.png)

## Try it

```sh
go install github.com/betulaydurmuss/knotwork/cmd/knotwork@latest
knotwork serve
```

or take a binary from the [releases](https://github.com/betulaydurmuss/knotwork/releases).
The panel opens on <http://127.0.0.1:8776>. The same is there for the terminal:

```sh
knotwork trace 'a+b' 'aac'
```

```
STEP  KIND    OPEN  TEXT  WHAT
1     start   0     |aac  start at position 0
2     turn    0     |aac  a+: no choice here
3     take    0     a|ac  a takes "a"
4     choose  1     a|ac  a+: another turn, keep going on for later
5     take    1     aa|c  a takes "a"
6     choose  2     aa|c  a+: another turn, keep going on for later
7     fail    2     aa|c  a does not take "c"
8     back    1     aa|c  go back to position 2, to the choice at a+
9     fail    1     aa|c  b does not take "c"
10    back    0     a|ac  go back to position 1, to the choice at a+
```

## Slow patterns

`^(\w+\s?)*$` looks harmless and works on every text you try, until somebody
sends a few words and an exclamation mark:

```sh
knotwork check '^(\w+\s?)*$'
```

```
The steps explode: a few more characters double them.

Try it with "a", then " aa" again and again, then "!".

LENGTH  STEPS              WITHOUT GOING BACK
23      5041               235
26      10042              266
29      20035              297
...
47      more than 1000000  483
```

The check looks for a word that a loop can read in two ways, or that two loops
can share, then builds a text of it and counts the steps. It only calls a
pattern slow after it has seen it being slow. `check` also has rules for parts
that are useless or probably not meant, such as `[A-z]`, `^cat|dog$` or a branch
that is never chosen, and it repairs what it safely can. `knotwork rules` lists
them.

![The steps of both engines by the length of the text](docs/screenshots/safety.png)

## Commands

| Command | What it does |
| --- | --- |
| `knotwork match PATTERN [TEXT]` | the matches and their groups; exits 1 without a match |
| `knotwork trace PATTERN [TEXT]` | every step of a run |
| `knotwork replace PATTERN TEMPLATE [TEXT]` | the text with something else in the place of the matches |
| `knotwork explain PATTERN` | the pattern in words, and texts it takes |
| `knotwork check PATTERN` | slow, useless and suspicious parts; exits 1 on errors and warnings |
| `knotwork port PATTERN` | how to write it for Go, JavaScript, Python, PCRE2, Java, .NET and Rust |
| `knotwork compare PATTERN OTHER` | texts that two patterns treat differently |
| `knotwork test [FILE]` | the tests in `knotwork.json` |
| `knotwork library` | patterns that were checked; `-use ipv4` takes one in other commands |
| `knotwork rules` | what `check` looks for |
| `knotwork serve` | the panel |

Texts that are not given are read from `-file` or the standard input. Most
commands also write `-format markdown` and `-format json`.

## Tests for patterns

```json
{
  "tests": [
    {
      "name": "day",
      "pattern": "^(?<year>\\d{4})-(?<month>\\d\\d)-(?<day>\\d\\d)$",
      "match": ["2024-05-01"],
      "reject": ["2024-5-1", "May"],
      "groups": {"2024-05-01": {"year": "2024", "month": "05"}},
      "safe": "steady"
    }
  ]
}
```

`match` and `reject` are about whole texts. `find` lists all matches in a text,
`steps` limits the steps a text may take, and `safe` lets the test fail if the
pattern can be made slow.

## Syntax

| | |
| --- | --- |
| Characters | `a` `.` `\n` `\t` `\x41` `\x{1F600}` `\u00e9` `\u{1F600}` `\cA` |
| Classes | `[a-z]` `[^a-z]` `\d` `\w` `\s` and their opposites, `\p{L}` `\p{Greek}` `\p{Script=Greek}` |
| Places | `^` `$` `\A` `\z` `\b` `\B` |
| Repeats | `*` `+` `?` `{2}` `{2,}` `{2,5}`, lazy with `?`, possessive with `+` |
| Groups | `(a)` `(?:a)` `(?<name>a)` `(?P<name>a)`, atomic `(?>a)`, flags `(?i:a)` `(?i-s:a)` |
| References | `\1` `\k<name>` `(?P=name)` |
| Looks | `(?=a)` `(?!a)` `(?<=a)` `(?<!a)`, of any length |
| Flags | `i` case, `m` lines, `s` dot takes line breaks, `x` free spacing; `(?i)` at the start |

What a pattern means follows JavaScript with the flag `u`. Positions count
characters, not bytes.

## The panel

| | |
| --- | --- |
| ![A pattern as a track and in words](docs/screenshots/meaning.png) | ![A pattern written for seven engines](docs/screenshots/engines.png) |
| ![Matches with their groups, and replacing](docs/screenshots/matches.png) | ![Patterns with texts they take and refuse](docs/screenshots/library.png) |

The pattern and the text stand in the address, so a link holds all there is to
see. The arrow keys step through a run, and `B` jumps to the next place where the
engine goes back.

`knotwork serve` listens on loopback. Any other address needs `-listen-any` and a
token (`-token` or `KNOTWORK_TOKEN`). `deploy/docker-compose.yml` runs it in a
container.

## Limits

- `steady` means that no slow text was found. Looks, references and atomic groups
  are left out of the search, so it is no proof.
- A step is one try of one part of the pattern. Other engines count differently
  and skip hopeless starts; the shape of the growth is the same, the numbers are
  not.
- What `port` says about Python, PCRE2, Java, .NET and Rust follows their
  documentation and was not run against them. Go is part of the tests, and
  JavaScript was compared on tens of thousands of random patterns.
- A run stops after a million steps unless `-limit` says otherwise.

How it is built: [docs/architecture.md](docs/architecture.md).

## License

[MIT](LICENSE)
