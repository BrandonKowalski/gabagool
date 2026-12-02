#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
OUT="${1:-dist}"
PAK="$OUT/Gabagool Test.pak"
IMAGE=gabagool-testapp-arm64
docker buildx build --platform linux/arm64 --load -t "$IMAGE" - <<'DOCKERFILE'
FROM --platform=linux/arm64 golang:1.24-bullseye
RUN printf 'deb http://archive.debian.org/debian bullseye main\ndeb http://archive.debian.org/debian bullseye-updates main\ndeb http://archive.debian.org/debian-security bullseye-security main\n' > /etc/apt/sources.list \
 && apt-get -o Acquire::Check-Valid-Until=false update \
 && apt-get install -y libsdl2-dev libsdl2-ttf-dev libsdl2-image-dev libsdl2-gfx-dev
DOCKERFILE
mkdir -p "$PAK"
docker run --rm --platform linux/arm64 -v "$PWD:/src" -v gabagool-gomod:/go/pkg/mod -w /src "$IMAGE" \
  go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$PAK/gabagool-test" ./examples/testapp
cp examples/testapp/pak/launch.sh "$PAK/launch.sh"
chmod +x "$PAK/launch.sh"
echo "Built $PAK"
