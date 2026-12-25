package sake

import (
	"strings"
	"testing"
	"wwfc/database"
)

// The read lists White 2 sends to a record it has only just created.
func TestPokemonBWNewRecordReads(t *testing.T) {
	table := GetTable("syachi2ds", "PlayerStats_v1")
	binary := database.SakeField{Type: database.SakeFieldTypeBinaryData, Value: "AAAA"}
	number := database.SakeField{Type: database.SakeFieldTypeInt, Value: "7"}
	record := database.SakeRecord{RecordId: 1, OwnerId: 7, Fields: map[string]database.SakeField{
		"MYSTATUS": binary, "LAST_LOGIN_DATETIME": binary, "INITIAL_PROFILE_ID": number, "NOW_PROFILE_ID": number,
	}}

	full := []string{
		"ARENA_ELO_RATING_1V1_DOUBLE", "ARENA_ELO_RATING_1V1_ROTATE", "ARENA_ELO_RATING_1V1_SHOOTER",
		"ARENA_ELO_RATING_1V1_SINGLE", "ARENA_ELO_RATING_1V1_TRIPLE", "CHEATS_COUNTER", "COMPLETE_MATCHES_COUNTER",
		"DISCONNECTS_COUNTER", "NUM_DOUBLE_LOSE_COUNTER", "NUM_DOUBLE_WIN_COUNTER", "NUM_ROTATE_LOSE_COUNTER",
		"NUM_ROTATE_WIN_COUNTER", "NUM_SHOOTER_LOSE_COUNTER", "NUM_SHOOTER_WIN_COUNTER", "NUM_SINGLE_LOSE_COUNTER",
		"NUM_SINGLE_WIN_COUNTER", "NUM_TRIPLE_LOSE_COUNTER", "NUM_TRIPLE_WIN_COUNTER", "RECORD_SAVE_IDX", "recordid",
	}
	cup := []string{
		"ARENA_ELO_RATING_1V1_WIFICUP", "CHEATS_WIFICUP_COUNTER", "DISCONNECTS_WIFICUP_COUNTER",
		"NUM_WIFICUP_LOSE_COUNTER", "NUM_WIFICUP_WIN_COUNTER", "RECORD_SAVE_IDX", "recordid", "WIFICUP_POKEMON_PARTY",
	}
	slots := append([]string{"WIFICUP_POKEMON_PARTY", "LAST_LOGIN_DATETIME", "recordid"}, pokemonBWRecordSlots...)

	for _, fields := range [][]string{full, cup, slots, {"recordid"}, {"LAST_LOGIN_DATETIME"}} {
		request := StorageRequestCommon{Fields: ArrayOfString{String: fields}}
		response, result := fillResponseValues("test", 7, table, []database.SakeRecord{record}, request)
		if result != ResultSuccess || len(response.ArrayOfRecordValue) != 1 {
			t.Fatalf("record dropped for %v: %v", fields, result)
		}
		if got := len(response.ArrayOfRecordValue[0].RecordValues); got != len(fields) {
			t.Fatalf("got %d values for %v", got, fields)
		}
	}
}

// The writes White 2 makes must pass validation.
func TestPokemonBWWrites(t *testing.T) {
	table := GetTable("syachi2ds", "PlayerStats_v1")
	for name, field := range map[string]database.SakeField{
		"RECORD_SAVE_IDX":              {Type: database.SakeFieldTypeByte, Value: "5"},
		"ARENA_ELO_RATING_1V1_WIFICUP": {Type: database.SakeFieldTypeInt, Value: "1500"},
		"WIFICUP_POKEMON_PARTY":        {Type: database.SakeFieldTypeBinaryData, Value: strings.Repeat("AAAA", 444)},
	} {
		if result := table.CheckValidField(name, field); result != ResultSuccess {
			t.Errorf("%s: %v", name, result)
		}
	}
}
