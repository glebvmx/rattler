# Documentation checks

From the repository root in a full clone, run the same offline checks as the `Baseline inputs` job.

```sh
export GOPROXY=off GOTOOLCHAIN=local
go test -count=1 ci/docs/*.go
go vet ci/docs/*.go
go run ci/docs/main.go
```

The Pages check resolves quoted local `href` and `src` values under `/rattler/` to tracked files in `docs/`, including directory index pages. It does not render HTML or validate external site links.

The checker reads committed Git objects at HEAD. Untracked files cannot satisfy links. It checks the [Qedran README](../../README.md) for the logo, workflow badge and attribution link. The original README must appear verbatim in [UPSTREAM.md](../../UPSTREAM.md) and stay off the project page. Relative links and heading fragments are checked throughout the project documentation. It also checks the former fork name in scripts, CI and other fork files. Allow the historical rename, archived PR and Actions references, and the two published releases in their named documents. The former checkout URL remains invalid.

Use simple ATX headings and single-line inline links or images with plain labels, including a linked image. Use quoted attributes on single-line HTML tags. Preserve the current badge markup and the upstream disclosure on their own lines. Use ordinary fenced examples for text that should not be treated as links.

This is a lint check for the conventions in this tree. It does not render GitHub Markdown. Review reference links, escapes, nested formatting, multi-line constructs, complex heading IDs and external fragments separately. Continue the [visual review](../../CONTRIBUTING.md#supply-evidence).

For tracked symlinks, the checker reads the target from Git and rejects cycles, absolute targets and traversal outside the tree. For links to source files it checks bounds on fragments such as `#L12-L14`.

## External audit

After independently reviewing the revision and outgoing URLs, run `go run ci/docs/main.go -external` from a credential-free environment outside GitHub Actions. This optional command checks public HTTPS pages on github.com, rattle.onle.gs and releases.bazel.build without redirects or credentials. It also checks the three exact links in [Tool publisher signatures](../../docs/inputs/PUBLIC.md#tool-publisher-signatures). Other paths and query strings on those publisher sites remain outside the audit. It prints the result, HTTP status and URL, one row per distinct request. Exit status is nonzero if any check does not pass.

HTTP 404 and 410 mean the page was unavailable to the public client. Preserve documented historical evidence, including the [Guizo run](../../docs/ECOSYSTEM.md), and investigate before editing. Quota responses, network errors, unreviewed hosts and inconclusive HTTP responses are reported separately. They cannot establish that a resource disappeared.
