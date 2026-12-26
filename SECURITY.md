# Security policy

## Reporting

Please report problems in private through
[GitHub security advisories](https://github.com/betulaydurmuss/knotwork/security/advisories/new).
You will get an answer within a week. The newest release is supported.

## Patterns that never end

- Every run has a limit of steps, so a pattern can be slow but not endless. The
  sizes of patterns, texts, repeats and requests are limited, too.
- At most four requests of the panel run patterns at the same time.
- `steady` means that no slow text was found, not that there is none. For
  patterns or texts of strangers, use an engine that never goes back.

## What it touches

- knotwork reads the files it is given and writes none. It runs no other program
  and opens no connection of its own.
- The texts it makes up to show that a pattern is slow are only run on its own
  engine.

## The panel

- It listens on 127.0.0.1:8776 by default. Any other address needs `-listen-any`
  and a token (`-token` or `KNOTWORK_TOKEN`), which is compared in constant time.
- Without a token, requests are only answered under a loopback name, and requests
  from other sites are refused.
- It is served with a strict Content Security Policy: no inline script, no inline
  style, no outside origin. Patterns and texts are only ever shown as text.
- The pattern and the text stand behind the `#` of the address, which browsers do
  not send, but keep in their history. A token stands in front of it.
