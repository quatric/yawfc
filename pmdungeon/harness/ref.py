"""Run the original Pelipper Test HTTP handler deterministically, as the reference for replay.py.

Usage (from a Pelipper Test checkout): PMD_DETERMINISTIC=<seed> python3 ref.py <port>
randrange/choice use the same LCG as the Go server, time is frozen, and Sentry, Discord and
e-mail are disabled.
"""

import datetime as _dt
import gc
import os
import random
import sys
import time
import types

sys.path.insert(0, os.getcwd())
sys.modules["sentry_sdk"] = types.SimpleNamespace(init=lambda **kw: None)

_state = [int(os.environ["PMD_DETERMINISTIC"])]


def randrange(n):
    _state[0] = (_state[0] * 6364136223846793005 + 1442695040888963407) & (2**64 - 1)
    return _state[0] % n


random.randrange = randrange
random.choice = lambda seq: seq[randrange(len(seq))]
time.time = lambda: 1700000000.0

import structure.constants as C  # noqa: E402

C.DISCORD_TOKEN = None
C.EMAIL_ACCOUNT = None

import handlers.httphandler as H  # noqa: E402
from structure.database import Connection as Database  # noqa: E402

# SQL leaves rows with equal sort values in no order; break ties by key, as pmdungeon does.
_get_elements = Database.get_elements


def get_elements(self, cls, conditions=None, ordering=None, limit=None, include=None, mutual=None):
    if ordering:
        ordering = list(ordering) + list(cls.key)
    return _get_elements(self, cls, conditions, ordering, limit, include, mutual)


Database.get_elements = get_elements


class FrozenDateTime(_dt.datetime):
    @classmethod
    def utcnow(cls):
        return _dt.datetime(2023, 11, 14, 22, 13, 20)


H.datetime = FrozenDateTime

from http.server import HTTPServer  # noqa: E402
from socketserver import ThreadingMixIn  # noqa: E402


class Server(ThreadingMixIn, HTTPServer):
    daemon_threads = True

    def shutdown_request(self, request):
        # A handler that raised leaves its SQLite transaction open until its traceback is collected, which locks
        # every later request out. Collect it before the client sees the connection close.
        gc.collect()
        super().shutdown_request(request)


Server(("127.0.0.1", int(sys.argv[1])), H.CustomHandler).serve_forever()
