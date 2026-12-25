"""Differential test: replay the same requests against the Python reference and wwfc's pmdungeon.

Usage: replay.py <py_port> <wwfc_port> <py_db> <wwfc_db_url> <capture_dir> [count]

Both servers must run with the same PMD_DETERMINISTIC seed on identical copies of a database.
Requests are built from recorded game payloads (capture/*_in.bin) plus NAS, download, rewire and
page requests. Every response (status and body) and the final databases must match.
"""

import base64
import glob
import hashlib
import http.client
import os
import random
import sqlite3
import subprocess
import sys
import tempfile

SALT = b"zjzrhOVXZKLHNspYpGoR"
CHECKMASK = 0x20556356
PY, GO = int(sys.argv[1]), int(sys.argv[2])
PYDB, GO_DB, CAPDIR = sys.argv[3], sys.argv[4], sys.argv[5]
COUNT = int(sys.argv[6]) if len(sys.argv) > 6 else 3000
R = random.Random(1)
mismatches = []
stats = {}


def call(port, method, path, body=None, headers=None):
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=30)
    try:
        # wwfc picks the game services by host
        c.request(method, path, body=body, headers={"Host": "naswii.pokewii.net", **(headers or {})})
        r = c.getresponse()
        return r.status, r.read()
    except (http.client.RemoteDisconnected, ConnectionResetError, http.client.IncompleteRead):
        return "ERR", b""
    finally:
        c.close()


def both(label, method, path, body=None, headers=None):
    a = call(PY, method, path, body, headers)
    b = call(GO, method, path, body, headers)
    stats[(label.split(" ")[0] + " " + label.split(" ")[-1], a[0])] = (
        stats.get((label.split(" ")[0] + " " + label.split(" ")[-1], a[0]), 0) + 1
    )
    if a[0] == b[0] == 501:  # Python's built-in error page for unsupported methods
        return a
    if a != b:
        mismatches.append((label, method, path, body, a, b))
        print("MISMATCH", label, method, path[:120], "\n  py:", a[0], a[1][:300], "\n  go:", b[0], b[1][:300])
    return a


def q(sql):
    con = sqlite3.connect(PYDB)
    try:
        return [r[0] for r in con.execute(sql)]
    finally:
        con.close()


def dwc(v):
    if isinstance(v, str):
        v = v.encode()
    return base64.b64encode(v).decode().translate(str.maketrans("+/=", "-_*"))


def form(**kw):
    return "&".join("%s=%s" % (k, dwc(v)) for k, v in kw.items())


FORM = {"Content-Type": "application/x-www-form-urlencoded"}

# Recorded payloads per endpoint
corpus = {}
for f in glob.glob(os.path.join(CAPDIR, "*_in.bin")):
    name = os.path.basename(f).rsplit("_", 2)[0]  # _rescue_rescueList_asp
    parts = name.strip("_").split("_")
    ep = "/" + "/".join(parts[:-1]) + "." + parts[-1]
    corpus.setdefault(ep, []).append(open(f, "rb").read())
for ep in corpus:
    R.shuffle(corpus[ep])
    corpus[ep] = corpus[ep][:200]
# No team trading was captured live: synthesise payloads (256-byte team data, list limit+method).
corpus.setdefault("/team/teamRegist.asp", [R.randbytes(256) for _ in range(20)] + [R.randbytes(40)])
corpus.setdefault("/team/teamExist.asp", [b""])
corpus.setdefault("/team/teamEntry.asp", [b""])
corpus.setdefault(
    "/team/teamList.asp", [R.randrange(30).to_bytes(8, "big") + R.choice([0, 1]).to_bytes(4, "big") for _ in range(20)]
)
print({k: len(v) for k, v in corpus.items()})


def rnd64():
    return R.getrandbits(63 if R.random() < 0.9 else 64)


def pick(lst, extra):
    return R.choice(lst) if lst and R.random() < 0.85 else extra


def select_for(ep):
    if ep.startswith("/team/team") and ("Exist" in ep or "Entry" in ep):
        return pick(q("SELECT tid FROM teamdata"), rnd64())
    if ep == "/team/teamList.asp":
        return R.choice([0, 0x800000000 | R.randrange(12), R.getrandbits(32)])
    if ep == "/team/teamRegist.asp":
        return (R.randrange(20) << 32) | R.choice([0, 1])
    if ep in ("/rescue/rescueExist.asp", "/rescue/rescueEntry.asp", "/rescue/rescueComplete.asp"):
        return pick(q("SELECT rid FROM rescuerequest"), rnd64())
    if ep in ("/rescue/rescueCheck.asp", "/rescue/rescueThanks.asp"):
        return pick(q("SELECT rid FROM rescueaok"), rnd64())
    if ep == "/rescue/rescueReceive.asp":
        return pick(q("SELECT rid FROM rescuethanks"), rnd64())
    if ep == "/common/setProfile.asp":
        return (R.getrandbits(32) << 32) | R.choice([0, 1, 2, 3, 4, 5, 8])
    return rnd64()


def mutate(ep, data):
    data = bytearray(data)
    if ep == "/common/setProfile.asp" and len(data) >= 0x54:
        data[0x52:0x54] = R.choice([b"\xff\xff", b"\x00\x00", data[0x52:0x54], R.randbytes(2)])
        if R.random() < 0.2:
            data[0x3B] ^= 1
    if R.random() < 0.03 and data:
        data = data[: R.randrange(len(data))]  # truncated payload
    return bytes(data)


def web(ep, pid, data, sel, hack="pokedngnwii", tamper=None):
    base = "/%s/web%s" % (hack, ep)
    st, token = both("token " + ep, "GET", "%s?pid=%d" % (base, pid))
    if st != 200:
        return
    h = hashlib.sha1(SALT + token).hexdigest()
    payload = pid.to_bytes(4, "big") + sel.to_bytes(8, "big") + data
    body = pid.to_bytes(4, "little") + len(payload).to_bytes(4, "little") + payload
    chk = (sum(body) ^ CHECKMASK) & 0xFFFFFFFF
    if tamper == "checksum":
        chk ^= 1
    if tamper == "hash":
        h = "0" * 40
    enc = base64.b64encode(chk.to_bytes(4, "big") + body).decode().translate(str.maketrans("+/", "-_"))
    both("web " + ep, "GET", "%s?pid=%d&hash=%s&data=%s" % (base, pid, h, enc))


def nas(i):
    gps = [(g, u) for g, u in zip(q("SELECT gbsr FROM globalprofile"), q("SELECT userid FROM globalprofile"))]
    kind = R.random()
    gamecd = R.choice(["C2SE", "YFYE", "YFTP", "WPAE", "WPFJ", "WPHE", "RMCE"])
    names = q("SELECT devname FROM profilechange")
    teams = q("SELECT team FROM profilechange")
    dev = R.choice(["Wii", "Larry", "テスト", names[0] if names else "x"])
    team = R.choice(["TEAM", "Pelipper", teams[0] if teams else "y"])
    fields = dict(action="login", gamecd=gamecd, devname=dev.encode("utf-16-be"), ingamesn=team.encode("utf-16-be"))
    if kind < 0.4 and gps:
        g, u = R.choice(gps)
        fields.update(gsbrcd=g, userid=str(u))
    elif kind < 0.6:
        fields.update(action="acctcreate", userid=str(R.getrandbits(40)))
    elif kind < 0.7:
        fields.update(action="acctcreate")
    elif kind < 0.85:
        fields.update(gsbrcd="".join(R.choice("abcdef0123") for _ in range(11)), userid=str(R.getrandbits(42)))
    elif kind < 0.9:
        fields = dict(action=R.choice(["SVCLOC", "svcloc", "nope"]), gamecd=gamecd)
    else:
        del fields["gamecd"]
        fields.update(gsbrcd="abc")
    if R.random() < 0.3:
        fields.pop("devname", None)
    both("nas", "POST", "/ac", form(**fields), FORM)


def misc(i):
    k = R.randrange(10)
    if k == 0:
        both("index", "GET", "/")
    elif k == 1:
        both("pages", "GET", R.choice(["/favicon.ico", "/friend", "/rewire", "/nope", "/x/y"]))
    elif k == 2:
        code = "%04d-%04d-%04d" % (R.randrange(10000), R.randrange(10000), R.randrange(10000))
        if R.random() < 0.2:
            code = R.choice(["abc", "1234-5678-90ab", "1234567890123"])
        body = "devname=%s&team=%s&code=%s" % (
            R.choice(["Wii", "Larry", "%3Cb%3E", "D%C3%A9v"]),
            R.choice(["TEAM", "Pelipper", "A+%26+B"]),
            code,
        )
        if R.random() < 0.1:
            body = "devname=x"
        both("rewire", "POST", "/rewire", body, FORM)
    elif k == 3:
        words = "\t".join(R.choice(["hello", "pelipper", "テスト"]) for _ in range(R.randrange(1, 5)))
        both("pr", "POST", "/pr", form(words=words.encode("utf-16-be"), wenc="UTF-16BE"), FORM)
    elif k == 4:
        act = R.choice(["count", "list", "contents", "bad"])
        f = dict(passwd=R.choice(["harness", "harness3", "nope"]), action=act, gamecd="WPAE")
        if R.random() < 0.5:
            f["attr1"] = R.choice(["english", "french", "klingon"])
        if act == "contents":
            f["contents"] = "wpaj_%d" % R.randrange(100)
        both("download", "POST", "/download", form(**f), FORM)
    elif k == 5:
        pid = R.choice(q("SELECT pid FROM profile"))
        ep = R.choice(list(corpus))
        web(ep, pid, R.choice(corpus[ep]), select_for(ep), tamper=R.choice(["hash", "checksum"]))
    elif k == 6:
        both(
            "web-misc",
            "GET",
            R.choice(
                [
                    "/pokedngnwii/web/team/teamList.asp",
                    "/pokedngnwii/web/x.asp?pid=1",
                    "/pokedngnwii/web/x.asp?pid=abc",
                    "/pokedngnwii/web/x.asp?pid=%d&hash=zz" % R.choice(q("SELECT pid FROM profile")),
                ]
            ),
        )
    elif k == 7:
        pid = R.choice(q("SELECT pid FROM profile"))
        web("/unknown/thing.asp", pid, b"\0" * 16, 0)
    elif k == 8:
        pid = R.choice(q("SELECT pid FROM profile"))
        web(
            "/team/teamList.asp",
            pid,
            R.choice(corpus.get("/team/teamList.asp", [b"\0" * 12])),
            0,
            hack=R.choice(["pokedngnwii", "hack"]),
        )
    else:
        both("method", R.choice(["PUT", "HEAD"]), "/")


for i in range(COUNT):
    r = R.random()
    if r < 0.6 and corpus:
        ep = R.choice(list(corpus))
        pid = R.choice(q("SELECT pid FROM profile"))
        web(ep, pid, mutate(ep, R.choice(corpus[ep])), select_for(ep))
    elif r < 0.8:
        nas(i)
    else:
        misc(i)
    if i % 500 == 0:
        print("progress", i, "mismatches", len(mismatches), flush=True)


# The final databases must match too; the migration tool knows how to compare them.
CONVERT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "../../tools/pmd_sqlite_to_postgres.py")


def convert(*args):
    return subprocess.run([sys.executable, CONVERT, PYDB, *args], capture_output=True, text=True)


with tempfile.NamedTemporaryFile("w") as copy:
    query = convert("--export-query").stdout
    copy.write(subprocess.run(["psql", "-Atc", query, GO_DB], capture_output=True, text=True, check=True).stdout)
    copy.flush()
    verified = convert("--verify", copy.name)
print(verified.stdout + verified.stderr)
dbdiff = verified.returncode
for k in sorted(stats, key=str):
    print("  %-45s %s %d" % (k[0], k[1], stats[k]))
print("RESULT requests=%d response_mismatches=%d db_mismatch=%d" % (COUNT, len(mismatches), dbdiff))
sys.exit(1 if mismatches or dbdiff else 0)
