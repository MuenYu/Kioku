#!/bin/sh
# Makes a GIF of each test of the last headless end-to-end run, two seconds a
# screenshot, in artifacts/gifs/. Attach those that show the change to the pull request:
#
#   go test -count=1 -tags e2e ./e2e
#   scripts/evidence-gifs.sh
#   gh pr edit <number> --body-file <file> --attach artifacts/gifs/<test>.gif
#
# gh uploads the file to GitHub, and points a reference such as
# ![What it shows](artifacts/gifs/<test>.gif) in the body at it. What is attached is
# public: tests must only show made-up data.
set -eu
cd "$(dirname "$0")/.."

shots=artifacts/headless
[ -d "$shots" ] || { echo "no $shots/: run the end-to-end tests first" >&2; exit 1; }

rm -rf artifacts/gifs
mkdir -p artifacts/gifs
for test in "$shots"/*/; do
	gif=artifacts/gifs/$(basename "$test").gif
	ffmpeg -loglevel error -y -framerate 1/2 -pattern_type glob -i "$test*.png" \
		-vf "scale=1040:-1:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse" "$gif"
	echo "$gif"
done
