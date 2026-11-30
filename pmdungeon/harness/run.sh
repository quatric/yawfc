#!/bin/sh
# Differential run: run.sh <pelipper-test checkout> <pmdungeon binary> [requests]
# Copies the checkout's database twice, starts the deterministic Python reference and the Go
# port side by side on localhost, and replays requests against both.
set -e
SRC=$1 BIN=$2 N=${3:-3000} H=$(cd "$(dirname "$0")" && pwd) W=$(mktemp -d)
cp -a "$SRC" "$W/py" && rm -rf "$W/py/capture" && mkdir "$W/py/capture" "$W/go"
sqlite3 "$W/py/database/pelipper.db" "INSERT OR REPLACE INTO wmgamelist VALUES ('harness','pokedngnwii','1,2,3',2,0),('harness3','pokedngnwii','1',3,0);"
cp "$W/py/database/pelipper.db" "$W/go/pelipper.db"
(cd "$W/py" && PMD_DETERMINISTIC=42 exec python3 "$H/ref.py" 18080) >"$W/py.log" 2>&1 &
PYPID=$!
(cd "$W/go" && PMD_DETERMINISTIC=42 exec "$BIN" -http 127.0.0.1:18081 -db pelipper.db) >"$W/go.log" 2>&1 &
GOPID=$!
trap 'kill $PYPID $GOPID 2>/dev/null' EXIT
sleep 3
python3 "$H/replay.py" 18080 18081 "$W/py/database/pelipper.db" "$W/go/pelipper.db" "$SRC/capture" "$N"
