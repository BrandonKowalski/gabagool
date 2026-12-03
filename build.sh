#!/bin/sh
set -eu
cd "$(dirname "$0")"
OUT="${1:-dist}"
PAK="$OUT/Gabagool Test.pak"
docker buildx build --platform linux/arm64 --load -t retro-console-arm64 -f Dockerfile .
mkdir -p "$PAK"
docker rm -f extract >/dev/null 2>&1 || true
docker create --name extract retro-console-arm64 >/dev/null
docker cp extract:/build/gabagool-test "$PAK/gabagool-test"
docker rm extract >/dev/null
cp examples/testapp/pak/launch.sh "$PAK/launch.sh"
chmod +x "$PAK/launch.sh"
echo "Built $PAK"
