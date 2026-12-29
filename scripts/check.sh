#!/bin/sh
# Everything CI checks apart from the end-to-end tests and the build.
set -eu
cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "Run gofmt -w on:"
	echo "$unformatted"
	exit 1
fi
go mod tidy -diff
go vet -tags e2e ./...
go tool mygo vet . # mistakes in native UI that go vet does not know
go tool mygo i18n check -generated # locales/
go test ./...
