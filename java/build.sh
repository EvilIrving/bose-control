#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
SDK="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
PLAT="$(ls -d "$SDK"/platforms/android-* | sort -V | tail -1)/android.jar"
D8="$(ls -d "$SDK"/build-tools/* | sort -V | tail -1)/d8"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

javac --release 8 -encoding UTF-8 -classpath "$PLAT" -d "$TMP" "$DIR/BoseBtView.java"
"$D8" --min-api 28 --lib "$PLAT" --output "$TMP/BoseBtView.jar" $(find "$TMP" -name '*.class')
mv "$TMP/BoseBtView.jar" "$DIR/BoseBtView.jar"
ls -lh "$DIR/BoseBtView.jar"
