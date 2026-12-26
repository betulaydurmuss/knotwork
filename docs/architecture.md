# Architecture

```
pattern ──> syntax ──> prog ──> vm ──> trace ──┐
              │                  ▲             ├──> study ──> report, server
              ├──> nfa ──> danger┘──> lint ────┤
              └──> explain, port, sample ──────┘
```

| Package | Job |
| --- | --- |
| `internal/runeset` | sets of characters as sorted ranges |
| `internal/syntax` | reads a pattern into a tree whose nodes know their place |
| `internal/prog` | turns the tree into instructions |
| `internal/vm` | runs the instructions, goes back, reports each step |
| `internal/nfa` | the engine that never goes back |
| `internal/danger` | looks for texts that take long, and runs them |
| `internal/lint` | rules, findings and repairs |
| `internal/trace` | keeps the steps of a run and puts them into words |
| `internal/explain` | patterns in words |
| `internal/port` | what other engines read, and how to write it for them |
| `internal/sample` | texts that fit, and comparing two patterns |
| `internal/subst` | templates for replacing |
| `internal/suite`, `internal/library` | tests in a file, and patterns that come with them |
| `internal/study` | puts the above together for one pattern and one text |
| `internal/report` | tables, Markdown and JSON for the command line |
| `internal/server` | API and panel |

## The engine that goes back

A pattern becomes a list of instructions. The machine has a position, registers
and a stack of open choices. Registers hold the ends of groups and what loops and
looks have to remember. A change of a register is written to a trail, so going
back means to undo the trail down to the mark of the choice. Nothing is copied.

A look or an atomic group leaves a mark on the stack. When its inside is done,
the choices above the mark are dropped, but the trail stays: what happened
inside is still undone if the engine goes back further. The inside of a
lookbehind is compiled to run from right to left.

One step is one event: a character that fits or not, a condition, a choice, a
return. Moves such as saving a position are not counted. The number of steps is
always the number of events, and a fuzz test holds that.

## The engine that never goes back

It keeps the set of all states the pattern can be in and moves them together
through the text. States stay in the order the other engine would try them, so
both find the same match; a test runs both on thousands of random patterns. It
refuses references, looks and atomic groups. It also refuses a repeat with a limit
whose inside may prefer to take nothing, since a turn that takes nothing does not
count and a state cannot remember that.

## Looking for slow patterns

`danger` works on a graph of the states that take a character. An edge knows
whether there is more than one way to follow it.

- If a word leads from a state back to itself in two ways, each further turn
  doubles the ways: the steps explode. The search walks two copies of the graph
  at once and looks for the moment they part.
- If a word leads from one loop to itself, from there to a second loop, and from
  the second loop to itself, the steps grow with a power of the length. This walks
  three copies. The attempts at later positions count as a loop in front of the
  pattern, which finds patterns that are only slow to search with.

The word found is put behind the shortest way to the state, with something at the
end that makes the match fail. Then the text is run with more and more turns.
The verdict comes from the steps that were counted, not from the graph, so
a pattern is never called slow by mistake.

The graph leaves out references, looks and atomic groups and cuts long repeats
short. Because of that, and because the search has a limit, `steady` is no proof.

## Other engines

The parser notes everything that was written in a way not every engine reads.
`port` has a table of who reads what, and replaces only those places, so the rest
of a pattern stays as it was written. A `$` becomes `\z` where the engine would
also accept a line feed behind it. What cannot be said is refused, and what
means something else is listed.

## The panel

The server keeps nothing: each request holds the pattern and the text. Requests
that run patterns wait for one of four places, and all have limits of size and
steps. The page is plain modules without a build step. It sends at most 6000
steps of a run to the browser; the numbers are about the whole run.
