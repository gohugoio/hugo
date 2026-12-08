#!/usr/bin/env bash
# Regenerates Go and JS stemmers from the pinned Snowball release.
set -euo pipefail

TAG=v3.1.0
COMMIT=77e07c9c19b89266632b47a4321b33f2106135bb

DIR="$(cd "$(dirname "$0")" && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

git clone --quiet --depth 1 --branch "$TAG" https://github.com/snowballstem/snowball "$TMP/snowball"
actual=$(git -C "$TMP/snowball" rev-parse HEAD)
if [ "$actual" != "$COMMIT" ]; then
	echo "snowball $TAG is $actual, expected $COMMIT" >&2
	exit 1
fi

make -C "$TMP/snowball" snowball

RT="$DIR/runtime"
LANGS_DIR="$DIR/lang"
JS_DIR="$DIR/../client/snowball"

rm -rf "$RT" "$LANGS_DIR" "$JS_DIR"
mkdir -p "$RT" "$LANGS_DIR" "$JS_DIR"
echo 'checks = ["none"]' > "$LANGS_DIR/staticcheck.conf"

for f in "$TMP/snowball"/go/*.go; do
	base=$(basename "$f")
	{
		echo "// Code generated from Snowball $TAG; DO NOT EDIT."
		echo ""
		sed 's/^package snowball$/package runtime/' "$f"
	} > "$RT/$base"
done

cp "$TMP/snowball/javascript/base-stemmer.js" "$JS_DIR/base-stemmer.js"

ALGS=(arabic armenian basque catalan czech danish dutch english esperanto estonian finnish french german greek hindi hungarian indonesian irish italian lithuanian nepali norwegian persian polish portuguese romanian russian serbian sesotho spanish swedish tamil turkish yiddish)

for alg in "${ALGS[@]}"; do
	mkdir -p "$LANGS_DIR/$alg"
	"$TMP/snowball/snowball" "$TMP/snowball/algorithms/$alg.sbl" -go -P "$alg" \
		-gor github.com/gohugoio/hugo/search/internal/snowball/runtime \
		-o "$LANGS_DIR/$alg/${alg}_stemmer"
	sed -i.bak '1s|^//! Generated|// Code generated|' "$LANGS_DIR/$alg/${alg}_stemmer.go"
	sed -i.bak '1s|$|; DO NOT EDIT.|' "$LANGS_DIR/$alg/${alg}_stemmer.go"
	rm -f "$LANGS_DIR/$alg/${alg}_stemmer.go.bak"

	"$TMP/snowball/snowball" "$TMP/snowball/algorithms/$alg.sbl" -js -o "$JS_DIR/$alg"
done

gofmt -s -w "$RT" "$LANGS_DIR"
