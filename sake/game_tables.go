// Sake tables of games that other revivals already serve, read from the games' code so this server has the
// reference definition too. Hand-written and documented tables win over these.

package sake

import "wwfc/database"

func intFields(names ...string) map[string]database.SakeFieldType {
	m := make(map[string]database.SakeFieldType, len(names))
	for _, n := range names {
		m[n] = database.SakeFieldTypeInt
	}
	return m
}

// Pokémon Black/White and Black 2/White 2 (Wi-Fi Battle Match, overlay "wifibattlematch_net.c"). One record per
// player in PlayerStats_v1. The game writes MYSTATUS (32-byte binary), LAST_LOGIN_DATETIME (6-byte binary),
// INITIAL_PROFILE_ID/NOW_PROFILE_ID (int), RECORD_DATA_01..06 and RECORD_SAVE_IDX; the counters and ARENA_ELO_RATING_* values
// are kept by the original server (GameSpy Competition) and read back as 32-bit values. The game also reads
// WIFICUP_POKEMON_PARTY, whose type is not confirmed.
var pokemonBWStats = SakeTable{
	Rateable:      RateableNo,
	OwnerType:     OwnerTypeProfile,
	LimitPerOwner: 1,
	Fields: map[string]SakeFieldDefinition{
		"MYSTATUS":            {Type: database.SakeFieldTypeBinaryData},
		"LAST_LOGIN_DATETIME": {Type: database.SakeFieldTypeBinaryData},
		"INITIAL_PROFILE_ID":  {Type: database.SakeFieldTypeInt},
		"NOW_PROFILE_ID":      {Type: database.SakeFieldTypeInt},
		"RECORD_SAVE_IDX":     {Type: database.SakeFieldTypeByte},
		// battle records, 80 bytes, written one slot at a time together with RECORD_SAVE_IDX
		"RECORD_DATA_01": {Type: database.SakeFieldTypeBinaryData},
		"RECORD_DATA_02": {Type: database.SakeFieldTypeBinaryData},
		"RECORD_DATA_03": {Type: database.SakeFieldTypeBinaryData},
		"RECORD_DATA_04": {Type: database.SakeFieldTypeBinaryData},
		"RECORD_DATA_05": {Type: database.SakeFieldTypeBinaryData},
		"RECORD_DATA_06": {Type: database.SakeFieldTypeBinaryData},
	},
	MissingFieldTypes: intFields(
		"INITIAL_PROFILE_ID", "NOW_PROFILE_ID", "COMPLETE_MATCHES_COUNTER",
		"CHEATS_COUNTER", "CHEATS_WIFICUP_COUNTER", "DISCONNECTS_COUNTER", "DISCONNECTS_WIFICUP_COUNTER",
		"NUM_SINGLE_WIN_COUNTER", "NUM_SINGLE_LOSE_COUNTER", "NUM_DOUBLE_WIN_COUNTER", "NUM_DOUBLE_LOSE_COUNTER",
		"NUM_TRIPLE_WIN_COUNTER", "NUM_TRIPLE_LOSE_COUNTER", "NUM_ROTATE_WIN_COUNTER", "NUM_ROTATE_LOSE_COUNTER",
		"NUM_SHOOTER_WIN_COUNTER", "NUM_SHOOTER_LOSE_COUNTER", "NUM_WIFICUP_WIN_COUNTER", "NUM_WIFICUP_LOSE_COUNTER",
		"ARENA_ELO_RATING_1V1_SINGLE", "ARENA_ELO_RATING_1V1_DOUBLE", "ARENA_ELO_RATING_1V1_TRIPLE",
		"ARENA_ELO_RATING_1V1_ROTATE", "ARENA_ELO_RATING_1V1_SHOOTER", "ARENA_ELO_RATING_1V1_WIFICUP",
	),
}

// Super Smash Bros. Brawl (SBS): after a file upload the game creates a record holding the Sake file id in one int
// field, "data", in watching, submit or collection depending on what was sent (main.dol, RegisterFileIdToSake).
var brawlFileTable = SakeTable{
	Rateable:  RateableNo,
	OwnerType: OwnerTypeProfile,
	Fields:    map[string]SakeFieldDefinition{"data": {Type: database.SakeFieldTypeInt}},
}

// Fossil Fighters Champions (gamename dwctest): one team record per player, searched by team_rank, player_level
// and group1/group2 and sorted by update_time, and rated (overlay 7). Fields written: player_name, player_level,
// player_symbol, team_name, formation, ai_1..4, team_rank, group1, group2, rev_id_1..5, and per vivosaur 1..5
// revN_name, revN_rank, revN_bp, revN_{head,body,arm,leg}_{id,pt}, revN_after_id, revN_after_pt, plus
// battle_win, battle_lose, battle_draw and update_time. Field types are not confirmed, so none are enforced.
var fossilFightersTeams = SakeTable{Rateable: RateableYes, OwnerType: OwnerTypeProfile}

// WarioWare: D.I.Y. (madeinoreds): Nintendo's distributed games/records/comics (box) and contest entries
// (contest), read only. Records have m_no, m_type, m_index, m_enable, m_header and the file m_file_id (the game
// reads m_file_id.size/.downloads/.create_time). Field types are not confirmed, so none are enforced.
var warioWareDIYContent = SakeTable{
	Rateable:         RateableNo,
	OwnerType:        OwnerTypeBackend,
	PublicPermCreate: PermissionDenied,
	OwnerPermUpdate:  PermissionDenied,
	OwnerPermDelete:  PermissionDenied,
}

var gameTables = map[string]SakeTable{
	"syachi2ds/PlayerStats_v1": pokemonBWStats,

	"smashbrosxwii/watching":   brawlFileTable,
	"smashbrosxwii/submit":     brawlFileTable,
	"smashbrosxwii/collection": brawlFileTable,

	"dwctest/tbl_main":    fossilFightersTeams, // Super Kaseki Horider (Japan)
	"dwctest/tbl_main_na": fossilFightersTeams, // Fossil Fighters Champions (USA)

	"madeinoreds/box":        warioWareDIYContent, // Japan
	"madeinoreds/contest":    warioWareDIYContent,
	"madeinoreds/box_us_eu":  warioWareDIYContent, // USA and Europe
	"madeinoreds/contest_us": warioWareDIYContent,
	"madeinoreds/contest_eu": warioWareDIYContent,
}

func init() {
	for k, t := range gameTables {
		if _, ok := TableDefinitions[k]; !ok {
			TableDefinitions[k] = t
		}
	}
}
