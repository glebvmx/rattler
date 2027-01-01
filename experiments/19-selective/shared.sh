#!/bin/bash
set -euo pipefail
: "${WORK:?new absolute output directory}" "${CACHE:?private repository cache}"
[[ $WORK = /* && $CACHE = /* ]]
here=$(cd "$(dirname "$0")" && pwd)
mkdir "$WORK"
sha256sum --strict -c - <<EOF
7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c  $(command -v bazel)
d1f3a4fe775e090cf5aea9930d5a35e694679372661772f3e90e0321d9f6937f  build/rattle
EOF
startup=(--batch --nosystem_rc --nohome_rc --output_user_root="$WORK/out")
options=(--repository_disable_download --repository_cache="$CACHE" --lockfile_mode=error --jobs=6 --define checked=off --nocache_test_results)

root=//tests/language/futures
pool=("$root/tasks:no_allocator_test")
for name in app returned sizes matches; do
  for suffix in _test .baseline_test _interpreter_test; do
    pool+=("$root/$name:$name$suffix")
  done
done

# A nonempty source witness distinguishes no matches from lost query output.
query_paths() {
  local input=$1 format=$2 stage=$3 query label
  query=$input
  for label in "${pool[@]}"; do
    query+=" union somepath($label, $input)"
  done
  bazel "${startup[@]}" cquery "${options[@]}" --output="$format" "$query" \
    > "$WORK/$stage" 2> "$WORK/$stage.log" || { cat "$WORK/$stage.log"; return 1; }
  cat "$WORK/$stage.log"
  if grep -q 'WARNING:' "$WORK/$stage.log"; then return 1; fi
}

control=//tests/language/tags:src/main.rt
query_paths "$control" label control
printf '%s (null)\n' "$control" | diff -u - "$WORK/control"

query_paths "$root/tasks:src/lib.rt" jsonproto paths.json
go run "$here/selective.go" "$WORK/paths.json" > "$WORK/selected"
diff -u - "$WORK/selected" <<'EXPECTED'
//tests/language/futures/app:app.baseline_test
//tests/language/futures/app:app_interpreter_test
//tests/language/futures/app:app_test
//tests/language/futures/returned:returned.baseline_test
//tests/language/futures/returned:returned_interpreter_test
//tests/language/futures/returned:returned_test
//tests/language/futures/sizes:sizes.baseline_test
//tests/language/futures/sizes:sizes_interpreter_test
//tests/language/futures/sizes:sizes_test
//tests/language/futures/tasks:no_allocator_test
EXPECTED
mapfile -t selected < "$WORK/selected"
bazel "${startup[@]}" test "${options[@]}" --build_event_json_file="$WORK/events.jsonl" "${selected[@]}"
cmp build/rattle bazel-bin/rattle
go run "$here/selective.go" "$WORK/paths.json" "$WORK/events.jsonl"
