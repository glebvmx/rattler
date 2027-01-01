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
inputs='set(//tests/config:checked.sh //tests/language/lexical:src/main.rt //tests/language/patterns:src/main.rt)'
pool=(
  //tests/config:checked_test
  //tests/language/lexical:lexical_test
  //tests/language/lexical:lexical.baseline_test
  //tests/language/lexical:lexical_interpreter_test
  //tests/language/patterns:patterns_test
  //tests/language/patterns:patterns.baseline_test
  //tests/language/patterns:patterns_interpreter_test
  //tests/language/tags:tags_test
  //tests/files/same_file:run_test
  //compiler:lemmas_test
)
query=
for label in "${pool[@]}"; do
  query+="${query:+ union }somepath($label, $inputs)"
done
bazel "${startup[@]}" cquery "${options[@]}" --output=jsonproto "$query" \
  > "$WORK/paths.json" 2> "$WORK/query.log" || { cat "$WORK/query.log"; exit 1; }
cat "$WORK/query.log"
if grep -q 'WARNING:' "$WORK/query.log"; then exit 1; fi
go run "$here/selective.go" "$WORK/paths.json" > "$WORK/selected"
diff -u - "$WORK/selected" <<'EXPECTED'
//tests/config:checked_test
//tests/language/lexical:lexical.baseline_test
//tests/language/lexical:lexical_interpreter_test
//tests/language/lexical:lexical_test
//tests/language/patterns:patterns.baseline_test
//tests/language/patterns:patterns_interpreter_test
//tests/language/patterns:patterns_test
EXPECTED
mapfile -t selected < "$WORK/selected"
test ! -e "$WORK/events.jsonl"
bazel "${startup[@]}" test "${options[@]}" --build_event_json_file="$WORK/events.jsonl" "${selected[@]}"
cmp build/rattle bazel-bin/rattle
go run "$here/selective.go" "$WORK/paths.json" "$WORK/events.jsonl"
