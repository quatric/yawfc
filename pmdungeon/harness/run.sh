#!/bin/sh
# Differential run: run.sh <pelipper-test checkout> [requests]
# Starts a throwaway PostgreSQL and a wwfc built from this tree, copies the checkout's database into both sides,
# runs the deterministic Python reference beside it and replays requests against the two.
set -e
export LC_ALL="${LC_ALL:-en_US.UTF-8}"
SRC=$1 N=${2:-3000} H=$(cd "$(dirname "$0")" && pwd)
ROOT=$H/../.. W=$(mktemp -d "${TMPDIR:-/tmp}/pmd.XXXXXX") PGPORT=${PGPORT:-55432}
URL=postgres://wwfc:wwfc@127.0.0.1:$PGPORT/wwfc
cleanup() {
	kill $PYPID $GOPID 2>/dev/null || true
	pkill -f "$W/go/wwfc" 2>/dev/null || true
	pg_ctl -D "$W/pg" -m immediate stop >/dev/null 2>&1 || true
	[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"
}
trap cleanup EXIT

initdb -D "$W/pg" -U wwfc -A trust >/dev/null
pg_ctl -D "$W/pg" -o "-p $PGPORT -c listen_addresses=127.0.0.1 -c unix_socket_directories=''" -l "$W/pg.log" -w start >/dev/null
createdb -h 127.0.0.1 -p "$PGPORT" -U wwfc wwfc
createuser -h 127.0.0.1 -p "$PGPORT" -U wwfc wiilink # schema.sql grants to it
psql -q -v ON_ERROR_STOP=1 "$URL" -f "$ROOT/schema.sql" >/dev/null

mkdir "$W/go"
(cd "$ROOT" && go build -o "$W/go/wwfc" .)
cp "$ROOT/game_list.tsv" "$W/go/"
sed -e "s|<nasPort>80</nasPort>|<nasPort>18081</nasPort>|" -e "s|<port>81</port>|<port>18082</port>|" -e "s|<username>username</username>|<username>wwfc</username>|" \
	-e "s|<password>password</password>|<password>wwfc</password>|" \
	-e "s|<databaseAddress>127.0.0.1</databaseAddress>|<databaseAddress>127.0.0.1:$PGPORT</databaseAddress>|" \
	-e "s|<payloadServerAddress>127.0.0.1:29997</payloadServerAddress>|<payloadServerAddress></payloadServerAddress>|" \
	"$ROOT/config_example.xml" >"$W/go/config.xml"

cp -a "$SRC" "$W/py" && rm -rf "$W/py/capture" && mkdir "$W/py/capture"
# The deliberate differences, all security fixes made here after the port: rewiring a profile with a blank gbsr must
# not delete every other such profile; the index page's rescue cards escape what players typed (as Go's
# html.EscapeString does); and a request for an unknown page still uses up its one-time hash.
python3 - "$W/py/handlers/httphandler.py" <<'PY'
import re, sys

path = sys.argv[1]
src = open(path).read()
src, n = re.subn(
    r'GlobalProfile, \{"gbsr": gprofile\._gbsr\}',
    'GlobalProfile, {"gbsr": gprofile._gbsr, "userid": gprofile.userid} if gprofile._gbsr else {"profileid": gprofile.profileid}',
    src,
)
assert n == 1, "the reference's rewire delete has changed"
src, n = re.subn(
    r"card = rescue_template\.format\(\*\*params\)",
    'card = rescue_template.format(**{k: str(v).replace("&", "&amp;").replace("\'", "&#39;").replace("<", "&lt;").replace(">", "&gt;").replace(chr(34), "&#34;") for k, v in params.items()})',
    src,
)
assert n == 1, "the reference's rescue cards have changed"
src, n = re.subn(
    r"( +)self\.send_response\(204\)\n",
    lambda m: m[1] + "db.update_elements([prf])\n" + m[0],
    src,
)
assert n == 1, "the reference's unknown-page reply has changed"
open(path, "w").write(src)
PY
sqlite3 "$W/py/database/pelipper.db" "INSERT OR REPLACE INTO wmgamelist VALUES ('harness','pokedngnwii','1,2,3',2,0),('harness3','pokedngnwii','1',3,0);"

(cd "$W/go" && PMD_DETERMINISTIC=42 exec ./wwfc) >"$W/go.log" 2>&1 &
GOPID=$!
i=0
until curl -fs -H "Host: naswii.pokewii.net" http://127.0.0.1:18081/ >/dev/null 2>&1; do
	i=$((i + 1))
	[ $i -lt 60 ] || { tail -20 "$W/go.log"; exit 1; }
	sleep 1
done
python3 "$ROOT/tools/pmd_sqlite_to_postgres.py" "$W/py/database/pelipper.db" | psql -q -v ON_ERROR_STOP=1 "$URL" >/dev/null

(cd "$W/py" && PMD_DETERMINISTIC=42 exec python3 "$H/ref.py" 18080) >"$W/py.log" 2>&1 &
PYPID=$!
sleep 3
kill -0 $PYPID 2>/dev/null || { tail -20 "$W/py.log"; exit 1; }
python3 -u "$H/replay.py" 18080 18081 "$W/py/database/pelipper.db" "$URL" "$SRC/capture" "$N"
