#!/bin/sh
cd "$(dirname "$0")" || exit 1
mkdir -p logs
export NITRATES=1
./gabagool-test -log "$PWD/logs/gabagool-test.log" > "$PWD/logs/stdout.log" 2>&1
