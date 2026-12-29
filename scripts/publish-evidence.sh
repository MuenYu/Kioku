#!/bin/sh
# Publishes the screenshots of the last headless end-to-end run for a pull request and
# prints the Markdown that shows them.
#
#   go test -count=1 -tags e2e ./e2e
#   scripts/publish-evidence.sh <name>     # e.g. the branch's topic
#
# They go to the branch "evidence", which shares no history with main, so that
# images never weigh on the repository's clones of main. Each screenshot is
# public: tests must only show made-up data.
set -eu
cd "$(dirname "$0")/.."

name=${1:?usage: scripts/publish-evidence.sh <name>}
case $name in *[!a-z0-9-]*) echo "use lower-case letters, digits and hyphens" >&2; exit 1 ;; esac
shots=artifacts/headless
[ -d "$shots" ] || { echo "no $shots/: run the end-to-end tests first" >&2; exit 1; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The screenshots, and one GIF for each test, two seconds a screenshot.
for test in "$shots"/*/; do
	mkdir -p "$work/files/$name/$(basename "$test")"
	cp "$test"*.png "$work/files/$name/$(basename "$test")/"
	ffmpeg -loglevel error -y -framerate 1/2 -pattern_type glob -i "$test*.png" \
		-vf "scale=1040:-1:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse" \
		"$work/files/$name/$(basename "$test").gif"
done

# Commit to the branch through an index of its own: the work tree stays as is.
export GIT_INDEX_FILE="$work/index"
parent=
if git fetch -q origin evidence 2>/dev/null; then
	parent=$(git rev-parse FETCH_HEAD)
	git read-tree "$parent"
	git rm -rq --cached --ignore-unmatch "$name"
fi
git_dir=$(git rev-parse --absolute-git-dir)
(cd "$work/files" && git --git-dir="$git_dir" --work-tree=. add -f "$name")
# Public commits must not carry the address in the git configuration, which may be
# a personal one: use the one GitHub gives each account for this.
GIT_AUTHOR_NAME=$(gh api user --jq .login)
GIT_AUTHOR_EMAIL=$(gh api user --jq '"\(.id)+\(.login)@users.noreply.github.com"')
export GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
commit=$(git commit-tree "$(git write-tree)" ${parent:+-p "$parent"} -m "docs: evidence for $name")
git push -q origin "$commit:refs/heads/evidence"

# Links name the commit, so they outlive later runs.
repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
base="https://raw.githubusercontent.com/$repo/$commit/$name"
for test in "$shots"/*/; do
	test=$(basename "$test")
	echo "![$test]($base/$test.gif)"
	for shot in "$shots/$test"/*.png; do
		echo "  $base/$test/$(basename "$shot")"
	done
done
