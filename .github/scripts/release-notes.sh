#!/bin/sh
# Prints the CHANGELOG.md section for a version (without the leading "v").
set -eu

version="${1:?usage: release-notes.sh <version>}"

notes=$(awk -v heading="## [$version]" '
	index($0, heading) == 1 { found = 1; next }
	found && /^## \[/ { exit }
	found { print }
' CHANGELOG.md | sed '/./,$!d')

if [ -z "$notes" ]; then
	echo "release-notes: no CHANGELOG.md section for $version" >&2
	exit 1
fi
printf '%s\n' "$notes"
