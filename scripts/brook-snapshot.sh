#!/usr/bin/env bash
# Freeze the Astro "Brook" pages (journal, styleguide, 404) as theme templates:
# each is the built page, unchanged, as the template's whole "shell". The files
# they load are in theme/static/_astro. Usage: scripts/brook-snapshot.sh <astro dist>
# html/template drops HTML and JS comments when serving, so served pages differ
# from the Astro build only by comments.
set -euo pipefail
dist=${1:?usage: scripts/brook-snapshot.sh <astro dist folder>}
out="$(cd "$(dirname "$0")/.." && pwd)/theme/templates"
for pair in journal:journal/index.html styleguide:styleguide/index.html 404:404.html; do
	name=${pair%%:*}
	src="$dist/${pair#*:}"
	[[ -f $src ]] || { echo "ERROR: $src not found" >&2; exit 1; }
	if grep -q '{{' "$src"; then
		echo "ERROR: $src contains {{, which a Go template would read as an action" >&2
		exit 1
	fi
	{
		printf '{{/* Frozen from the Astro build (%s) by scripts/brook-snapshot.sh. */}}\n' "${pair#*:}"
		printf '{{define "shell"}}'
		cat "$src"
		printf '{{end}}\n'
	} >"$out/$name.html.tmp"
	mv "$out/$name.html.tmp" "$out/$name.html"
	echo "wrote $out/$name.html"
done
