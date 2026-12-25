#!/usr/bin/env python3
"""Write the homepage's stats.json (counts only, no addresses). Run on the web host as root, e.g. from cron:

    site_stats.py /var/www/yawfc/stats.json

clients  = distinct IPs that made a profile or were sent on to another revival ("Forwarding" in the NAS log).
           The log rotates, so each run adds hashed (salted SHA-256) IPs to a state file and counts that file.
profiles = rows in the users table.
logins   = sum of users.login_count (successful GPCM logins since the column was added).
active_24h = profiles whose last_login is within the last 24 hours.
"""

import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from datetime import datetime, timezone

BOX = os.environ.get("WFC_CONTAINER", "wfc")
STATE = os.environ.get("STATE_DIR", "/var/lib/yawfc-stats")
ANSI = re.compile(r"\x1b\[[0-9;]*m")
FORWARD = re.compile(r"\[NAS:(\[?[0-9a-fA-F:.]+\]?):\d+\]: Forwarding ")


def run(*cmd):
    return subprocess.run(["incus", "exec", BOX, "--", *cmd], check=True, capture_output=True).stdout.decode(
        "utf-8", "replace"
    )


def psql(sql):
    return run("su", "postgres", "-c", f'cd /tmp && psql -At -d wwfc -c "{sql}"')


def main(out):
    os.umask(0o077)
    os.makedirs(STATE, exist_ok=True)
    salt_path = os.path.join(STATE, "salt")
    if not os.path.exists(salt_path) or not os.path.getsize(salt_path):
        with open(salt_path, "w") as f:
            f.write(os.urandom(32).hex())
    salt = open(salt_path).read().strip()

    ips = set()
    for line in run("journalctl", "-u", "wwfc.service", "--no-pager", "-o", "cat").splitlines():
        m = FORWARD.search(ANSI.sub("", line))
        if m:
            ips.add(m.group(1).strip("[]"))
    for line in psql("select distinct last_ip_address from users where length(last_ip_address)>0").splitlines():
        addr = line.strip()
        if addr.startswith("["):
            addr = addr[1:].split("]", 1)[0]
        elif addr.count(":") == 1:
            addr = addr.rsplit(":", 1)[0]
        if addr:
            ips.add(addr)

    clients_path = os.path.join(STATE, "clients")
    seen = set()
    if os.path.exists(clients_path):
        with open(clients_path) as f:
            seen = set(f.read().split())
    seen |= {hashlib.sha256((salt + ip).encode()).hexdigest() for ip in ips if ip}
    cfd, ctmp = tempfile.mkstemp(dir=STATE, prefix="clients.")
    try:
        with os.fdopen(cfd, "w") as f:
            f.write("\n".join(sorted(seen)) + "\n")
        os.replace(ctmp, clients_path)
    except Exception:
        os.unlink(ctmp)
        raise

    stats = {
        "clients": len(seen),
        "profiles": int(psql("select count(*) from users").strip()),
        "logins": int(psql("select coalesce(sum(login_count),0) from users").strip() or 0),
        "active_24h": int(
            psql("select count(*) from users where last_login > now() at time zone 'utc' - interval '24 hours'").strip()
        ),
        "updated": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
    }
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(os.path.abspath(out)), prefix="stats.")
    try:
        with os.fdopen(fd, "w") as f:
            json.dump(stats, f, separators=(",", ":"))
            f.write("\n")
        os.chmod(tmp, 0o644)
        os.replace(tmp, out)
    except Exception:
        os.unlink(tmp)
        raise


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: site_stats.py OUTPUT.json")
    main(sys.argv[1])
