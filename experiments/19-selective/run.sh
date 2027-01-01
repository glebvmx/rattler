#!/bin/bash
set -euo pipefail
: "${WORK:?use a new absolute output directory}" "${CACHE:?use a private Bazel repository cache}"
mkdir "$WORK"
sha256sum -c - <<<"7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c  $(command -v bazel)"
startup=(--batch --nosystem_rc --nohome_rc --output_user_root="$WORK/out")
options=(--repository_disable_download --repository_cache="$CACHE" --lockfile_mode=error --jobs=6 --define checked=off)
pool='set(//compiler:lemmas_test //tools/float-constants/tests:listed_test)'
input='//compiler/antt:specs/Panics.antt'
bazel "${startup[@]}" cquery "${options[@]}" \
  "let pool = $pool in \$pool intersect rdeps(deps(\$pool), $input)" \
  --output=label > "$WORK/selection"
cat "$WORK/selection"
mapfile -t results < "$WORK/selection"
test "${#results[@]}" = 1
[[ ${results[0]} =~ ^(//compiler:lemmas_test)[[:space:]]\([0-9a-f]+\)$ ]]
target=${BASH_REMATCH[1]}
bazel "${startup[@]}" test "${options[@]}" --nocache_test_results \
  --build_event_json_file="$WORK/events.jsonl" "$target"
