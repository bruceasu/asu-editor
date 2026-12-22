#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
arch=${1:-amd64}
case "$arch" in
    amd64) ;;
    *) printf 'Usage: sh tools/package-linux.sh [amd64] [output-directory]\n' >&2; exit 2 ;;
esac

output=${2:-"$root/dist"}
mkdir -p -- "$output"
output=$(CDPATH='' cd -- "$output" && pwd -P)
name="asu-editor-linux-$arch"
archive="$output/$name.tar.gz"
if [ -e "$archive" ] || [ -L "$archive" ]; then
    printf 'Package already exists: %s\n' "$archive" >&2
    exit 1
fi

version=${ASU_EDITOR_VERSION:-}
flags='-s -w'
if [ -n "$version" ]; then
    case "$version" in
        [!A-Za-z0-9]*|*[!A-Za-z0-9.+-]*) printf 'Invalid ASU_EDITOR_VERSION\n' >&2; exit 2 ;;
    esac
    flags="$flags -X asu-editor/internal/web.releaseVersion=$version"
fi

stage=$(mktemp -d "$output/.asu-linux-package.XXXXXXXX")
case "$stage" in
    "$output"/.asu-linux-package.*) ;;
    *) printf 'Unexpected staging path: %s\n' "$stage" >&2; exit 1 ;;
esac
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM

package="$stage/$name"
mkdir -- "$package"
cd -- "$root"
GOOS= GOARCH= CGO_ENABLED= go run ./tools/pack-assets "$package/languages"
GOOS= GOARCH= CGO_ENABLED= go run ./tools/linux-plugins "$arch" "$package/plugins"
for client in psql mysql sqlite3 redis-cli mongosh git; do
    mkdir -p -- "$package/plugins/$client"
    cp -- "plugins/$client/plugin.json" "$package/plugins/$client/"
done
exporter="$package/plugins/md2html"
mermaid_source=${ASU_MERMAID_TOOLS_SOURCE:-"$root/../mermaid-tools/go"}
mkdir -p -- "$exporter"
cp -- plugins/md2html/plugin.json "$exporter/"
if [ -f "$mermaid_source/go.mod" ]; then
    mkdir -p -- "$exporter/linux-$arch"
    (cd -- "$mermaid_source" && GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o "$exporter/linux-$arch/md2html" ./cmd/md2html)
else
    printf 'mermaid-tools/go source is unavailable. The package uses an installed md2html for export.\n' >&2
fi
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -tags compressed -trimpath -ldflags "$flags" -o "$package/asu-editor" ./cmd/asu-editor
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o "$package/plugins/asu-plugin-tool" ./cmd/asu-plugin-tool
chmod 755 "$package/asu-editor"
chmod 755 "$package/plugins/asu-plugin-tool"
cp -R -- config.example.toml COPYRIGHT.md README.md docs licenses "$package/"
GOOS= GOARCH= CGO_ENABLED= go run ./tools/pack-linux-archive "$package" "$stage/$name.tar.gz"

mv -nT -- "$stage/$name.tar.gz" "$archive"
if [ -e "$stage/$name.tar.gz" ]; then
    printf 'Package already exists: %s\n' "$archive" >&2
    exit 1
fi
printf '%s\n' "$archive"
