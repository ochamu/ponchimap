#!/bin/sh
# Usage: scripts/check-samples.sh [path to the ponchimap binary]
set -eu
repo=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "${work:?}"' EXIT

if [ "$#" -eq 1 ]; then
	tool=$1
elif [ "$#" -eq 0 ]; then
	tool="$work/ponchimap"
	(cd "$repo" && go build -o "$tool" ./cmd/ponchimap)
else
	echo "usage: scripts/check-samples.sh [path to the ponchimap binary]" >&2
	exit 2
fi

set -- "$repo"/testdata/samples/*/
if [ "$#" -lt 5 ]; then
	echo "check-samples: expected at least 5 sample directories" >&2
	exit 1
fi
for dir in "$@"; do
	name=$(basename "$dir")
	out="$work/$name"
	"$tool" render --model "${dir}model.json" --view "${dir}view.yaml" \
		--output "$out" --report "$out/report.md" --html "$out/report.html"
	for file in overview.svg overview.png report.md report.html; do
		if [ ! -s "$out/$file" ]; then
			echo "check-samples: $name/$file is missing or empty" >&2
			exit 1
		fi
	done
done

for name in order-service long-labels-and-mismatches; do
	if ! cmp -s "$work/$name/overview.png" "$repo/docs/images/$name.png"; then
		echo "check-samples: $name differs from docs/images/$name.png" >&2
		exit 1
	fi
done
echo "check-samples: rendered $# samples and matched both published figures"
