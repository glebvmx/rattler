# Partial views through AsMutSlice

This [caller](src/lib.rt) uses the [RND-08 contract](../candidate.patch)
in a disposable source tree. `Window` lends only its payload. Its ghost
relation connects both ends of the loan and preserves a separate guard.
The direct borrow returns the view to the caller. The forwarded borrow
selects the implementation for `&mut Window` and changes the payload from
`[3, 9]` to `[9, 9]`.

`Empty` uses the default relation. It may reset its guard even though it
exposes no bytes. A dynamic caller uses `first_mut` to handle an empty view
or read back a byte after writing it. Its result is either `None` or
`Some(byte)`. The [dynamic trait rules](../../../rattle/compiler/proving/statements/README.md#a-traits-methods)
give it no fixed length or guarantee about the owner's fields.
`CallsEnd` is the termination obligation for an arbitrary dynamic receiver.
Both concrete callers must discharge this obligation.

## Offline check

Start in the disposable Rattle module after applying the patch and
verifying the compiler and repository cache as in the
[original comparison](../README.md#isolated-comparison). Keep the
original caller and its negative control. Reuse the same output root
`$out/root`, experiment directory `$exp` and offline cache `$CACHE`.
Run this additional check in Bash.

```bash
set -euo pipefail
views=tests/library/sequences/rnd08views
test ! -e "$views"
cp -R "$exp/views" "$views"
check=(bazel --batch --nosystem_rc --nohome_rc --output_user_root="$out/root"
       build --repository_cache="$CACHE" --repository_disable_download
       --lockfile_mode=error --define checked=off --color=no --curses=no
       "//$views:rnd08views")
"${check[@]}" >"$out/views.log" 2>&1
test -s "bazel-bin/$views/rnd08views.theorem"
cmp build/rattle bazel-bin/rattle
for name in forward default dispatch implementation; do
  log="$out/views-$name.log"
  cat "$exp/views/src/lib.rt" "$exp/views-negative/$name.rt" > "$views/src/lib.rt"
  if "${check[@]}" >"$log" 2>&1; then exit 1; else test "$?" -eq 1; fi
  grep -F "Checking the theorem of //$views:rnd08views failed" "$log"
  grep -F 'goal returns' "$log"
done
cp "$exp/views/src/lib.rt" "$views/src/lib.rt"
```

Inspect each refusal before counting it. A missing input, syntax error,
unrelated goal, crash or resource limit invalidates the comparison.
Reject new axioms and proof exclusions.

| Additional source | False claim to reject |
| --- | --- |
| [forward](../views-negative/forward.rt) | The copied payload still equals `[3, 9]`. |
| [default](../views-negative/default.rt) | Calling `Empty.as_mut` preserves guard 7. |
| [dispatch](../views-negative/dispatch.rt) | Every dynamic view has length 2. |
| [implementation](../views-negative/implementation.rt) | `Broken` preserves the guard while writing zero to it. |

These are library proof obligations. They do not test execution of a
compiled binary or every downstream implementation. Retain the
[compatibility checks](../../../VERIFICATION.md#compatibility).
