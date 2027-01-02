# RND-02. List the typing caches of unsliced libraries

In the frozen Rattle tree, the verdict of a sliced library covers typing.
The arena and bump libraries have separate typing caches that the original
script omits. It also aborts if the compiler logic glob has no matches.

The [candidate](candidate.patch) keeps the checked Linux logic mandatory
and uses the explicit sliced attribute of the frozen library BUILD files.
This assumes one library per package and literal attributes as in
`3237c1496bb7566637d2bacf51c67d8c984d4e56`. A future rule with computed
attributes or multiple targets in a file will require Bazel metadata.
Recheck reads only caches that exist. A listing alone cannot demonstrate
a successful proof.

The offline Linux test applies the patch in a temporary tree. It checks
the order of contracts, theorem, typing where required, and verdict for
arena, bump, core, alloc and std against both scripts. It also checks
absent compiler logic and missing checked Linux logic. Run from
`experiments` with `go test -count=1 ./02-caches`.

The issue is described in
[OpenRattle](https://github.com/openrattleorg/rattle/commit/9dec06896709daf11f85987f04a316662f858aa0)
and [Guizo](https://github.com/guizo-lang/guizo/commit/a6142f3365d6c745ee6f7b9f1f8ddac4464c17d9).
The patch modifies Apache-2.0 code by Anthropic PBC. See the root
[license](../../LICENSE) and [notices](../../NOTICE).

The [combined profile](../candidate/) uses a [separate graph-based
patch](graph/) in place of the literal attribute experiment above.
Do not apply both cache patches to the same tree.
