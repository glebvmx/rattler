# RND-06 — Review changes to the trusted computing base

For changes to CI, GitHub workflows and local actions, the checker itself,
the experiments module dependencies, experimental patches or frozen paths,
explain how the change affects the trusted computing base (TCB). State
which assumptions change and how a reviewer can check the claim. Include
the section in the PR body before opening the PR. For example,

```markdown
## Soundness

The TCB now includes the inventory parser used to accept a stand report.
The tests exercise incomplete input, duplicate paths and changed proof bytes.
The independent kernel checks remain mandatory.
```

Use that exact heading and at least six words of prose including “TCB”,
“trusted base” or “trusted computing base”. The first such section ends
at the next hash heading. Use plain paragraphs. Lines containing HTML
comments, fenced code, indented code and
quoted lines do not supply an explanation. Remove TODO, TBD and FIXME.
The checker treats whole quoted and indented lines as inert. It recognizes
top-level hash headings and fences plus HTML comments outside these
examples. This is a text convention, with no rendering of nested Markdown
or inline formatting. The independent reviewer checks the rendered PR
and judges the argument.

## Running the policy

Use a read-only `pull_request` job before running any PR code. Check out
full history with credentials disabled. Set `BASE` and `HEAD_SHA` from the
event's pull request base and head SHAs through step environment variables.
GitHub supplies the event name, event file and workspace. Never interpolate
PR text into a shell command. With both revisions available, run the
reviewed base version from a fresh directory.

```sh
set -eu
cd "$(mktemp -d "$RUNNER_TEMP/policy.XXXXXXXX")"
git -C "$GITHUB_WORKSPACE" --no-replace-objects show "$BASE:experiments/06-trusted-base/main.go" > gate.go
GOWORK=off GO111MODULE=off GOPROXY=off GOTOOLCHAIN=local go run gate.go "$BASE" "$HEAD_SHA"
```

For first adoption on a branch without this file, review the initial
checker and record its SHA-256 independently before running it. Restrict
any bootstrap path to the exact previous base and reviewed bytes. Fail
on other missing inputs. Never run an unchecked candidate as the judge.

The command reads `GITHUB_EVENT_PATH`, checks the repository ID and both
SHAs, then compares the two committed trees with rename detection disabled.
Both old and new names count. A base-only change may conservatively require
an explanation. A read error or missing revision blocks acceptance. Test
the checker with `go test -count=1 experiments/06-trusted-base/*.go` from
the fork root. These tests include local Git fixtures for moves and deletion.

## Limits and origin

The repository freeze and all required statuses, including **Independent
review** on the exact head, remain in force. Reviewing a soundness statement
does not permit edits to frozen components. The checker only sees the event
snapshot. Recheck the body and the workflow at merge time. A workflow edited
in the PR can change its own invocation, so the reviewer must check that
the trusted policy actually ran. The checker never issues an approval.

Inspired by [Open Rattle's trusted-base check at 530fc5bf](https://github.com/openrattleorg/rattle/blob/530fc5bf06adf61fe20ebd24d4f5c3b45c501ce8/.github/scripts/trusted_base.py)
(Apache-2.0). This independent [Apache-2.0](../../LICENSE) implementation
uses Go and Git and imports no donor code. It adds a procedural check for
reviewers and leaves compiler semantics, proofs and kernel trust unchanged.
