-- Minis March Again! (mvsdk25ds, Sake game id 2448) server-owned rows. Safe to re-run.
-- tblRegionInfo: same "region = <its region>" lookup and allowed_regions/min_ratings use as Mini-Land Mayhem
-- (seed_mlm.sql), so it gets the same values.
-- shortcut: every region sees every other region's maps (mask 127 = regions 1-7).
DELETE FROM sake_records WHERE game_id = 2448 AND table_id = 'tblRegionInfo' AND owner_id = 0;
INSERT INTO sake_records (game_id, table_id, owner_id, fields)
SELECT 2448, 'tblRegionInfo', 0, jsonb_build_object(
	'region',          jsonb_build_object('type', 0, 'value', r::text),
	'allowed_regions', jsonb_build_object('type', 2, 'value', (x'8000007F'::int)::text),
	'min_ratings',     jsonb_build_object('type', 2, 'value', '1'))
FROM generate_series(1, 7) AS r;

-- March of the Minis' six Nintendo courses (1374 tblMapInfo, files mvdk-files/1001..1006) are also listed in Minis March Again!,
-- sharing the same level files and the 1-byte stat file placeholder.
INSERT INTO sake_records (game_id, table_id, record_id, owner_id, fields)
SELECT 2448, 'tblMapInfo', record_id, 0,
	(fields - 'mapid.create_time') || '{"kit":{"type":0,"value":"0"},"region":{"type":0,"value":"1"},"private":{"type":6,"value":"0"},
	"high_score":{"type":1,"value":"0"},"author_name":{"type":5,"value":"Nintendo"},"num_ratings":{"type":2,"value":"0"},
	"average_rating":{"type":3,"value":"0"},"stat_fileid":{"type":2,"value":"578218092"}}'::jsonb
FROM sake_records WHERE game_id = 1374 AND table_id = 'tblMapInfo' AND owner_id = 0
ON CONFLICT DO NOTHING;

-- The game reads one tblNintendoMap row, nintendo_name plus map1..map20 (record ids of tblMapInfo rows; 0 = unused).
DELETE FROM sake_records WHERE game_id = 2448 AND table_id = 'tblNintendoMap' AND owner_id = 0;
INSERT INTO sake_records (game_id, table_id, owner_id, fields)
SELECT 2448, 'tblNintendoMap', 0, jsonb_build_object('nintendo_name', jsonb_build_object('type', 5, 'value', 'Nintendo'))
	|| (SELECT jsonb_object_agg('map' || n, jsonb_build_object('type', 2, 'value',
		COALESCE((SELECT record_id::text FROM (SELECT record_id, row_number() OVER (ORDER BY record_id) AS rn
			FROM sake_records WHERE game_id = 2448 AND table_id = 'tblMapInfo' AND owner_id = 0) c WHERE rn = n), '0')))
		FROM generate_series(1, 20) AS n);
