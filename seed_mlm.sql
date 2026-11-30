-- Mini-Land Mayhem (playgroundds, Sake game id 2999) server-owned rows. Safe to re-run.
-- tblRegionInfo: the game asks for "region = <its region>" on entering WFC and uses
--   allowed_regions as a bitmask in "POWER(2, region - 1) & allowed_regions != 0" map searches,
--   min_ratings as the rating-count threshold for the Top Rated list.
--   Bit 31 of allowed_regions is a separate flag the game tests (overlay 0, 0x20b7900): clear =
--   "The public level upload service has been discontinued". Set it to allow public uploads.
-- shortcut: every region sees every other region's maps (mask 127 = regions 1-7).
DELETE FROM sake_records WHERE game_id = 2999 AND table_id = 'tblRegionInfo' AND owner_id = 0;
INSERT INTO sake_records (game_id, table_id, owner_id, fields)
SELECT 2999, 'tblRegionInfo', 0, jsonb_build_object(
	'region',          jsonb_build_object('type', 0, 'value', r::text),
	'allowed_regions', jsonb_build_object('type', 2, 'value', (x'8000007F'::int)::text),
	'min_ratings',     jsonb_build_object('type', 2, 'value', '1'))
FROM generate_series(1, 7) AS r;

-- tblNewsfeed: the game asks for "language = <its language>" (US English = 65537), newest 4 by recordid,
-- and shows news_title followed by news_content on the Challenge Center's "Construction Zone News" board.
-- shortcut: only US English (65537) is known; add rows for other language codes once seen in requests.
DELETE FROM sake_records WHERE game_id = 2999 AND table_id = 'tblNewsfeed' AND owner_id = 0;
INSERT INTO sake_records (game_id, table_id, owner_id, fields) VALUES (2999, 'tblNewsfeed', 0, jsonb_build_object(
	'language',     jsonb_build_object('type', 2, 'value', '65537'),
	'news_title',   jsonb_build_object('type', 5, 'value', 'Welcome to YAWFC'),
	'news_content', jsonb_build_object('type', 5, 'value', '')));
