#!/usr/bin/env python3
"""Generate site/src/data/wiimmfi-games.js, the Wiimmfi games shown on the compatibility list.

Inputs
  --wiimmfi  a saved copy of https://wiimmfi.de/game (the "General Wiimmfi Statistics" page): game IDs and statuses
  --wiitdb   wiitdb.xml from https://www.gametdb.com/wiitdb.zip
  --dstdb    dstdb.xml from https://www.gametdb.com/dstdb.zip
  --games    site/src/data/games.js, the hand-kept list (its `ids` are the games YAWFC already lists)

Rules
  * An ID that GameTDB does not have for that platform is a region the game never came out in; it is dropped.
  * A game whose ID prefix is already in games.js is left to that entry.
  * Region names are the ones GameTDB prints in its titles: Europe, Japan, Korea and USA.
  * Wiimmfi's "Testing" is shown as "Unconfirmed".
  * IDs that share their first three characters are one game; its regions are the ones GameTDB has.
"""
import argparse
import collections
import html
import json
import re
import subprocess
import xml.etree.ElementTree as ET

REGION = {'NTSC-U': 'USA', 'PAL': 'Europe', 'PAL-R': 'Europe', 'NTSC-J': 'Japan', 'NTSC-K': 'Korea'}
REGION_ORDER = ['USA', 'Europe', 'Japan', 'Korea']  # which regional title to show first
PLATFORM = {'NDS': 'DS', 'DSiWare': 'DSiWare', 'Wii': 'Wii', 'WiiWare': 'WiiWare', 'Mix': 'Mix'}
# Wiimmfi's status class -> (our status, note)
STATUS = {
    'gmode-5': ('working', None),
    'gmode-4': ('working', "Online statistics don't work"),
    'gmode-3': ('working', 'Some issues'),
    'gmode-2': ('partial', None),
    'gmode-1': ('unconfirmed', None),
}

# Wiimmfi's own remarks that do not belong on our list: a request for feedback, and advice to change the DNS to RiiConnect24's
# (our players use YAWFC's DNS)
NOTE_SKIP = re.compile(r'^Needs feedback\.?$|\bDNS \(\d+\.\d+\.\d+\.\d+\)')


def load_gametdb(path, kinds_skip=('GameCube', 'Homebrew', 'CUSTOM')):
    by_id = collections.defaultdict(list)
    for g in ET.parse(path).getroot().findall('game'):
        kind = g.findtext('type') or ''
        if kind in kinds_skip:
            continue
        region = REGION.get(g.findtext('region') or '')
        if not region:
            continue
        title = g.findtext("locale[@lang='EN']/title") or g.findtext('locale/title') or g.get('name')
        by_id[g.findtext('id')[:4]].append({'region': region, 'title': title.strip(), 'kind': kind})
    return by_id


def parse_wiimmfi(path):
    s = open(path, encoding='utf-8', errors='replace').read()
    start = s.find('<table id="game"')
    table = s[start:s.find('</table>', start)]
    rows = []
    for r in re.findall(r'<tr class="tr\d">(.*?)</tr>', table, flags=re.S):
        tds = re.findall(r'<td[^>]*>(.*?)</td>', r, flags=re.S)
        if len(tds) < 3:
            continue
        img = re.search(r'/images/([A-Za-z]+)-34x16', tds[1])
        mode = re.search(r'class="(gmode-\d+)"', tds[2])
        # the "i" icon in front of a name links the game's community or info page
        href = re.search(r'<a href="([^"]+)"', tds[1]) if 'game-info' in tds[1] else None
        # whatever Wiimmfi writes under the status (everything after the status link)
        extra = re.sub(r'<a [^>]*>.*?</a>', '', tds[2], count=1, flags=re.S)
        extra = html.unescape(re.sub(r'\s+', ' ', re.sub('<[^>]+>', ' ', extra))).strip()
        rows.append({
            'id': re.sub('<[^>]+>', '', tds[0]).strip(),
            'platform': img.group(1) if img else '',
            'name': html.unescape(re.sub('<[^>]+>', '', tds[1])).strip(),
            'mode': mode.group(1) if mode else '',
            'link': html.unescape(href.group(1)) if href else None,
            'text': extra,
        })
    return rows


def js_str(s):
    return "'" + s.replace('\\', '\\\\').replace("'", "\\'") + "'"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--wiimmfi', required=True)
    ap.add_argument('--wiitdb', required=True)
    ap.add_argument('--dstdb', required=True)
    ap.add_argument('--games', default='site/src/data/games.js')
    ap.add_argument('--out', default='site/src/data/wiimmfi-games.js')
    a = ap.parse_args()

    ours = json.loads(subprocess.check_output(
        ['node', '--input-type=module', '-e', "import('./%s').then(m=>console.log(JSON.stringify(m.games)))" % a.games.split('/')[-1]],
        cwd='/'.join(a.games.split('/')[:-1]) or '.'))
    ours_prefixes = {p for g in ours for p in g.get('ids', [])}

    wii, ds = load_gametdb(a.wiitdb), load_gametdb(a.dstdb)
    rows = parse_wiimmfi(a.wiimmfi)

    stats = collections.Counter()
    games = collections.OrderedDict()  # (platform, id3, status, note) -> {regions, titles}
    for r in rows:
        if r['platform'] not in PLATFORM or r['mode'] not in STATUS:
            stats['unreadable row'] += 1
            continue
        if r['id'][:3] in ours_prefixes:
            stats['already listed by us'] += 1
            continue
        dbs = {'NDS': [ds], 'DSiWare': [ds], 'Wii': [wii], 'WiiWare': [wii], 'Mix': [ds, wii]}[r['platform']]
        entries = [e for db in dbs for e in db.get(r['id'], [])]
        if not entries:
            stats['not in GameTDB (a region the game never had)'] += 1
            continue
        status, note = STATUS[r['mode']]
        text = '' if NOTE_SKIP.search(r['text']) else r['text']
        if text:
            note = f'{note.rstrip(".")}. {text}' if note else text
        key = (r['platform'], r['id'][:3], status, note, r['link'])
        g = games.setdefault(key, {'regions': set(), 'titles': {}})
        for e in entries:
            g['regions'].add(e['region'])
            g['titles'].setdefault(e['region'], e['title'])
        stats['kept ID'] += 1

    out = []
    for (platform, _id3, status, note, link), g in games.items():
        title = next(g['titles'][reg] for reg in REGION_ORDER if reg in g['titles'])
        out.append({'name': title, 'platform': PLATFORM[platform], 'status': status, 'note': note, 'link': link,
                    'regions': sorted(g['regions'])})
    out.sort(key=lambda x: (x['name'].lower(), x['platform']))

    lines = ["// Generated by tools/gen_site_games.py from Wiimmfi's game list and GameTDB; do not edit by hand.",
             "export const wiimmfiGames = ["]
    for g in out:
        parts = ['name: ' + js_str(g['name']), 'platform: ' + js_str(g['platform']), "server: 'wiimmfi'", 'status: ' + js_str(g['status'])]
        if g['note']:
            parts.append('note: ' + js_str(g['note']))
        if g['link']:
            parts.append('link: ' + js_str(g['link']))
        parts.append('regions: [' + ', '.join(js_str(x) for x in g['regions']) + ']')
        lines.append('  { ' + ', '.join(parts) + ' },')
    lines.append('];')
    open(a.out, 'w', encoding='utf-8').write('\n'.join(lines) + '\n')

    print('games written:', len(out))
    for k, v in stats.items():
        print(f'  {k}: {v}')
    print('  by status:', dict(collections.Counter(g['status'] for g in out)))
    print('  by platform:', dict(collections.Counter(g['platform'] for g in out)))


if __name__ == '__main__':
    main()
