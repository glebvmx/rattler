# RND-01. Check the producers before comparing verification results

On Anthropic Rattle `3237c1496bb7566637d2bacf51c67d8c984d4e56`, Bash
process substitution can pass two empty streams to diff even if both
producers failed. This matters when comparing the original claim with
the cached specification. A successful comparison must require successful
extraction of both lists.

The offline regression ran the comparison from the frozen script and
from a scratch copy with [the proposed patch](candidate.patch) applied.
Both accepted equal listings and rejected a changed claim and an axiom.
When sort succeeded once and then failed, the old comparison returned
success and the patched comparison stopped. Both extractions also halted
before diff on complete output followed by exit 27. All ten cases ran on Linux amd64. These synthetic inputs test control flow only.
They establish no false acceptance by either kernel.

The change uses two files in the already private recheck workspace.
Run `go test -count=1 ./01-recheck ./10-recheck-failures` from experiments.
The [candidate profile](../candidate/) applies this change in a separate
checkout. The [driver tests](../10-recheck-failures/) exercise both
extractions through the publication decision. The real dual-kernel
recheck remains a separate requirement.

The failure scenario comes from [Rishi Jindal's change in
rattlelang](https://github.com/rattlelang/rattle/commit/eb7b1d6930d766c59d5d03c401fbb6a3e289d3e5),
also [adopted by Guizo](https://github.com/guizo-lang/guizo/commit/9e0dd12bb3672a75c9dda541236cf1e362061f92).
The patch modifies Apache-2.0 code by Anthropic PBC. See the root
[license](../../LICENSE) and [notices](../../NOTICE).
