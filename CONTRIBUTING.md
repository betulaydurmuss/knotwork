# Contributing

Thank you for wanting to help.

- Keep to the standard library; knotwork has no dependencies and should stay that
  way. The package `regexp` is only used in tests, as a second opinion.
- Run `gofmt`, `make lint` and `make test` before sending a change. The engine has
  fuzz tests: `go test ./internal/vm -fuzz=FuzzMatch -fuzztime=1m`.
- A new rule needs a pattern it finds and one it does not. Both stand in the rule,
  and a test runs them.
- A new pattern of the library needs texts it takes and texts it refuses, and no
  finding.
- A change of the table in `internal/port` should name the page of the engine's
  documentation it follows.
- Names and addresses in code, tests and documents are made up or come from the
  documentation ranges, such as example.com and 192.0.2.0/24.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
