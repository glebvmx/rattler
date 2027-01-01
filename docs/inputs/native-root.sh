#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Run as an unprivileged user in a fresh directory. See ROOT.md.
set -euo pipefail
export LC_ALL=C
umask 022
test "$(id -u)" -ne 0
inputs=$(dirname "$(realpath "$0")")
test -d "${1:?pass the extracted packages directory}/usr/bin"
mkdir probe
cp -a "$1/." probe/
cp "$inputs/native-tools.tsv" pins.tsv

# Recheck the disposable copy against the public extraction record.
(
    cd ./probe
    find . -type f -print0 | sort -z | xargs -0 -r sha256sum > ../files
    find . -type l -printf '%p -> %l\n' | sort > ../links
    find . -mindepth 1 -printf '%p\t%y\t%m\n' | sort > ../modes
)
sha256sum --strict -c - <<'PINS'
f3ecf5190d7285e7645360befda80b1df87f4bdbccd26ba5fbd48b800e605ce3  files
744777adb2eecdcb8b73c36e6d2e0d8ff8402c5a06b233affe0da0b9cc65658e  links
7c12f4ba26952e1af68a7183f1289b0eae91ffc55b3d69cea11b20908a54e22f  modes
a32a5de9ee6cc1c196ca78a94b8a2798bdcd4d15e517e327198e790cfed7968a  pins.tsv
PINS

# Keep each read-only mount private to its own process. No host /proc or /dev.
inside() {
    env -i PATH=/usr/bin:/bin LC_ALL=C unshare -Urnm bash -euc '
        mount --bind probe probe
        mount -o remount,bind,ro,nodev,nosuid probe
        exec /usr/sbin/chroot probe "$@"
    ' bash "$@"
}

probe_tools() {
    inside /bin/bash -euc '
        read -r header
        while read -r tool expected; do
            if ! path=$(type -P "$tool"); then
                echo "$tool missing"
                continue
            fi
            sum=$(sha256sum "$path")
            if [[ ${sum%% *} != "$expected" ]]; then
                echo "$tool mismatch"
                continue
            fi
            flag=--version
            if [[ $tool == awk ]]; then flag="-Wversion"; fi
            "$path" "$flag" >&2
            echo "$tool ok"
        done
    ' < pins.tsv > "$1.tsv" 2> "$1.versions"
    cat "$1.tsv"
    awk -v missing="$2" -v wrong="$3" -v expected="$4" '
        $2 == "missing" {m = m $1 " "}
        $2 == "mismatch" {w = w $1 " "}
        $2 == "ok" {ok++}
        END {exit !(NR == 11 && m == missing && w == wrong && ok == expected)}
    ' "$1.tsv"
}

probe_tools bare 'awk cc ' '' 9
for name in awk cc c++ sh; do
    test ! -e "probe/usr/bin/$name"
    test ! -L "probe/usr/bin/$name"
done
ln -s mawk probe/usr/bin/awk
ln -s bash probe/usr/bin/cc
probe_tools redirected '' 'cc ' 10
ln -sfn gcc probe/usr/bin/cc
probe_tools linked '' '' 11

# sh and c++ are outside the eleven pins. Exercise them separately.
ln -s bash probe/usr/bin/sh
ln -s g++ probe/usr/bin/c++
inside /bin/sh -ec '
    test "$(cc -dumpmachine)" = x86_64-linux-gnu
    test "$(c++ -dumpmachine)" = x86_64-linux-gnu
    test "$(awk "BEGIN {print 41+1}")" = 42
'
echo PASS
