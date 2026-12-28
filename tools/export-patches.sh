#!/bin/bash
# Write our kernel commits to patches/ and list them in docs/patches.md.
# They are the ones after the 20 patches of angler-mainline.
set -eu
cd "$(dirname "$0")/.."
k=build/linux-7.4; base=$(git -C $k log --format=%H --grep='^angler-mainline-end$' -1)
[ -n "$base" ] || base=$(cat build/patch-base)
n=$(git -C $k rev-list --count "$base..HEAD")
rm -f patches/*
git -C $k format-patch -q -N "-$n" -o "$PWD/patches" --zero-commit --no-signature
{
    echo "# Patches"
    echo "They go on top of Linux 7.4 and the 20 patches of [angler-mainline](https://github.com/theshubhamp/angler-mainline). \`tools/get-source.sh\` applies all of them."
    printf '\n| Patch | By | What it does |\n| --- | --- | --- |\n'
    paste -d'\t' <(cd patches; ls) <(git -C $k log --reverse --format='%an%x09%s' "-$n") | while IFS=$'\t' read -r f who what; do
        [ "$who" = youngharold ] && who="this project"
        echo "| [${f:0:4}](../patches/$f) | $who | $what |"
    done
} >docs/patches.md
echo "$n patches exported"
