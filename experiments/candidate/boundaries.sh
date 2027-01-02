#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Run from a reviewed experiments tree inside the isolated RC2 sandbox.
set -euo pipefail
exp=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
printf '%s  %s\n' 5aacba8b1d612a1d63e918c7bc3a2c0ed9b844bd33f535764a06f308b32da1aa "${RATTLE:?}" | sha256sum --strict -c -
(
  cd "${LIB:?}"
  sha256sum --strict -c - <<'SUMS'
505ad28446bb6c192e2282a4f78f3a5525f8a9b7caf70e791c9754d2d5dd1f7c  core/core.rtm
26f3d3373cfa0e175aad21cd4acc5756525886a0028ab6872e8ff8510950092b  core/core.rti
6cc6e0cd2c70190fcc0dad3f1671766ec4ffd90e5614ef51692e5a91f5d3ffec  core/core.rtc
782577c9ae05e648803e247f7d881972a4631ef1cc915859b641b94084def08c  std/std.rti
5e8d4453b7f2f9190eba7c7e629bd80d2f46c9456dac9623f6887399e22a6bf2  std/std.rtc
SUMS
)
mir=("$RATTLE" mir --crate-name probe --interface "$LIB/core/core.rti")
printf 4 >digit
cat > include.rt <<'RT'
// include_str!("absent")
fn main() -> u8 {
    let _ = r#"include_str!("absent")"#;
    include_str /* gap */ !("digit").as_bytes()[0]
}
RT
"${mir[@]}" --output first.rtm include.rt
test -s first.rtm
mv digit present
rc=0
"${mir[@]}" --output lost.rtm include.rt 2>lost.err || rc=$?
test "$rc" = 1 && test ! -e lost.rtm || exit 1
grep -Fq 'error: `include_str!` needs a UTF-8 file' lost.err
grep -Fxq 'found 1 error' lost.err
promotion() {
  local rc=0
  printf '%s\n' '#![dialect(Rust)]' "fn take(x: &'static [$2]) -> usize { x.len() }" \
    'fn probe() { take(&[]); }' >case.rt
  "$RATTLE" object --baseline --crate-name app --output /dev/null \
    --interface "$LIB/core/core.rti" --interface "$LIB/std/std.rti" \
    --codegen-interface "$LIB/core/core.rtc" --codegen-interface "$LIB/std/std.rtc" \
    case.rt 2>case.err || rc=$?
  echo "$2 -> $rc"
  test "$rc" = "$1" || { cat case.err >&2; exit 1; }
  if ((rc)); then
    grep -Fxq "error: a borrowed value doesn't live long enough" case.err
    grep -Fq 'case.rt:3:' case.err
    grep -Fxq 'found 1 error' case.err
  fi
}
promotion 0 "fn(u8) -> &'static str"
promotion 0 "fn() -> fn(u8) -> &'static str"
promotion 0 "for<'a> fn(&'a u8) -> &'a u8"
promotion 1 "fn(&'static u8)"
promotion 1 "fn(u8, (&'static u8, u8))"
promotion 1 "fn() -> fn(&'static u8)"
promotion 1 "fn(fn() -> &'static u8)"
promotion 1 "for<'a> fn(&'a u8, &'static u8) -> &'a u8"
guard=$exp/17-guard-lets/positive.rt
"${mir[@]}" --output guard.rtm --max-guarded-alternatives 2 "$guard"
"$RATTLE" interpret --crate-name probe --output result "$LIB/core/core.rtm" guard.rtm
printf 'returned 0\n' | cmp - result
rc=0
"${mir[@]}" --output limit.rtm --max-guarded-alternatives 1 "$guard" 2>limit.err || rc=$?
test "$rc" = 1
test ! -e limit.rtm
grep -Fx 'error: this pattern has a guard, and more alternatives than `--max-guarded-alternatives` allows' limit.err
grep -Fxq 'found 1 error' limit.err
echo 'RC2 boundaries passed'
