# Check the ecosystem catalogue

Run from a trusted Git checkout with Git, Go 1.23 or newer and the
`cmark-gfm` command on PATH (tested with 0.29.0.gfm.13). Both checkers
read committed files at HEAD. Uncommitted edits are invisible.

```sh
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ci/catalog/*.go
go vet ci/catalog/*.go
go run ci/docs/main.go
go run ci/catalog/main.go
```

The first checker covers local links and headings. The second restricts
external links in the marked sections of the [README](../../README.md)
and [catalogue](../../docs/ECOSYSTEM.md) to the [inventory](projects.tsv).
Use single-line inline links and full commit IDs for files. Reserve
brackets for inline links. Use literal destinations and simple code spans
for names and expressions. Keep HTML, escapes, images, code blocks and
reference definitions outside these sections. The Go checker
compares the destinations in source order with the links in the full
GFM syntax tree, including tables and automatic links. Inspect the rendered links on GitHub as well. Each evidence
commit needs a file link in the detailed catalogue. CI and release links
must also appear there. Line fragments are checked for syntax only.

## Refresh against GitHub

The live check uses a read-only adapter. The executable receives the GitHub
REST path, including its query string, as the final argument. It must emit
the JSON response on standard output and return a nonzero exit code on
failure. For example, a reader using GitHub CLI with public read access
on github.com can run

```sh
go run ci/catalog/main.go -live -- gh api --method GET
```

Use an adapter scoped to public reads. Keep credentials out of arguments,
files and logs. The checker needs no Go dependencies outside the standard
library. Run live checks separately from untrusted pull requests. A quota
error, a truncated tree or an unavailable API leaves the result inconclusive.

- Enumerate public owner repositories with pagination. Compare account,
  count, names and repository IDs. Check the default head of every other
  repository. `self` avoids pinning the commit that contains the inventory.
- For a project with evidence, check each linked file or directory against
  its pinned Git tree. Compare the recorded successful Actions run with
  the first evidence SHA and the recorded stand context with the default
  head. For projects without a recorded run, check for runs at that head.
- Compare the latest public release by publication time, including
  prereleases. Check that the recorded lightweight tag points directly to
  the recorded commit. An annotated tag needs separate review.
- A dash means no value. For repositories without evidence, skip CI and
  release inspection. Keep their heads to detect new work in scope.

On drift, inspect the new tree, including projects without a language name
in their title. Read the source, claims, assumptions, negative controls,
workflow jobs and release notes before updating the manifest and both
sections. A status confirms a reported result. This procedure cannot
reconstruct a missing proof artifact, rerun AnTT or certify the prose.
