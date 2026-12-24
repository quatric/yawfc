// Sake tables of games that other revivals already serve, read from the games' code so this server has the
// reference definition too. Hand-written and documented tables win over these.

package sake

import (
	"strconv"
	"wwfc/database"
)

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

// Fossil Fighters Champions (gamename dental2ds): one Team Plaza record per player, searched by team_rank,
// player_level and group1/group2, sorted by update_time, and rated. Names and types are the ones the game writes
// (USA overlay 7). It does not write battle_win, battle_lose and battle_draw when it creates a record but reads
// them back, so they start at 0.
var fossilFightersTeams = SakeTable{Rateable: RateableYes, OwnerType: OwnerTypeProfile, Fields: fossilFightersFields()}

func fossilFightersFields() map[string]SakeFieldDefinition {
	text := SakeFieldDefinition{Type: database.SakeFieldTypeUnicodeString}
	number := SakeFieldDefinition{Type: database.SakeFieldTypeInt}
	counter := SakeFieldDefinition{Type: database.SakeFieldTypeInt, Default: "0"}
	fields := map[string]SakeFieldDefinition{
		"player_name": text, "player_level": number, "player_symbol": number, "team_name": text,
		"formation": number, "team_rank": number, "group1": number, "group2": number,
		"update_time": {Type: database.SakeFieldTypeDateAndTime},
		"battle_win":  counter, "battle_lose": counter, "battle_draw": counter,
	}
	for i := 1; i <= 4; i++ {
		fields["ai_"+strconv.Itoa(i)] = number
	}
	// The five vivosaurs of the team.
	for i := 1; i <= 5; i++ {
		n := strconv.Itoa(i)
		fields["rev_id_"+n] = number
		fields["rev"+n+"_name"] = text
		for _, name := range []string{"rank", "bp", "head_id", "head_pt", "body_id", "body_pt",
			"arm_id", "arm_pt", "leg_id", "leg_pt", "after_id", "after_pt"} {
			fields["rev"+n+"_"+name] = number
		}
	}
	return fields
}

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

	"dental2ds/tbl_main":    fossilFightersTeams, // Super Kaseki Horider (Japan)
	"dental2ds/tbl_main_na": fossilFightersTeams, // Fossil Fighters Champions (USA)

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
