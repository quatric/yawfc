#!/usr/bin/env python3
"""Copy pmdungeon's old SQLite database into its PostgreSQL schema.

Start the new pmdungeon once first so the schema exists, stop writing to the old database, then:

    pmd_sqlite_to_postgres.py pelipper.db | psql -v ON_ERROR_STOP=1 pmdungeon

It replaces every table's contents in one transaction. To check the copy, export each table from PostgreSQL as
{"table": [row, ...]} with the query printed by --export-query, and compare it:

    psql -Atc "$(pmd_sqlite_to_postgres.py --export-query pelipper.db)" pmdungeon > copy.json
    pmd_sqlite_to_postgres.py --verify copy.json pelipper.db
"""
import argparse
import json
import sqlite3
import sys


def quote_name(name):
    return '"%s"' % name.replace('"', '""')


def literal(value):
    if value is None:
        return "NULL"
    if isinstance(value, int):
        return str(value)
    if isinstance(value, bytes):
        return "'\\x%s'::bytea" % value.hex()
    if isinstance(value, str) and "\0" not in value:
        return "'%s'" % value.replace("'", "''")
    raise ValueError("PostgreSQL can't store this value: %s" % type(value).__name__)


def tables(db):
    query = "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name"
    return [name for (name,) in db.execute(query)]


def rows(db, table):
    cursor = db.execute("SELECT * FROM " + quote_name(table))
    columns = [d[0] for d in cursor.description]
    return columns, cursor.fetchall()


def dump(db, out):
    out.write("SET standard_conforming_strings = on;\nBEGIN;\nSET search_path = pmdungeon;\n")
    for table in tables(db):
        columns, values = rows(db, table)
        out.write("DELETE FROM %s;\n" % quote_name(table))
        names = ", ".join(quote_name(c) for c in columns)
        for row in values:
            out.write("INSERT INTO %s (%s) VALUES (%s);\n" % (quote_name(table), names, ", ".join(map(literal, row))))
    out.write("COMMIT;\n")


def export_query(db):
    parts = ["'%s', (SELECT coalesce(json_agg(t), '[]') FROM pmdungeon.%s t)" % (t, quote_name(t)) for t in tables(db)]
    return "SELECT json_build_object(%s)" % ", ".join(parts)


def canonical(row):
    # json_agg writes bytea as \x followed by hex.
    return json.dumps({k: "\\x" + v.hex() if isinstance(v, bytes) else v for k, v in row.items()}, sort_keys=True)


def verify(db, copy):
    same = True
    for table in tables(db):
        columns, values = rows(db, table)
        old = sorted(canonical(dict(zip(columns, row))) for row in values)
        new = sorted(canonical(row) for row in copy.get(table, []))
        ok = old == new
        same &= ok
        print("%-16s old %4d  new %4d  %s" % (table, len(old), len(new), "identical" if ok else "DIFFERENT"))
    return same


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("database")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--export-query", action="store_true")
    mode.add_argument("--verify", metavar="copy.json")
    args = parser.parse_args()
    db = sqlite3.connect("file:%s?mode=ro" % args.database, uri=True)
    db.execute("BEGIN")  # one consistent view across the tables
    if args.export_query:
        print(export_query(db))
    elif args.verify:
        with open(args.verify) as f:
            sys.exit(0 if verify(db, json.load(f)) else 1)
    else:
        dump(db, sys.stdout)


if __name__ == "__main__":
    main()
