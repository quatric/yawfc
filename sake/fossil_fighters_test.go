package sake

import (
	"encoding/xml"
	"strconv"
	"testing"
	"wwfc/database"
)

// The game creates a team record with every field but the three battle counters, far more than the old limit of 64.
func TestFossilFightersTeamRecord(t *testing.T) {
	for _, id := range []string{"tbl_main", "tbl_main_na"} {
		table := GetTable("dental2ds", id)
		if table == nil {
			t.Fatalf("no table for dental2ds/%s", id)
		}

		var request StorageRequestCommon
		for name, def := range table.Fields {
			if def.Default != "" {
				continue
			}
			tag, value := "intValue", "1"
			switch def.Type {
			case database.SakeFieldTypeUnicodeString:
				tag, value = "unicodeStringValue", "Rex"
			case database.SakeFieldTypeDateAndTime:
				tag, value = "dateAndTimeValue", "2026-12-24T12:00:00.000"
			}
			field := RecordField{Name: name}
			field.Value.Value = CommonValue{XMLName: xml.Name{Local: tag}, Value: value}
			request.Values.RecordFields = append(request.Values.RecordFields, field)
		}
		if n := len(request.Values.RecordFields); n != 83 {
			t.Fatalf("the game writes 83 fields on create, the table has %d", n)
		}

		fields, result := getInputFields("TEST", request, table, true)
		if result != ResultSuccess {
			t.Fatalf("%s: create refused: %v", id, result)
		}
		if len(fields) != 88 { // 86, plus the two rating fields
			t.Errorf("%s: record has %d fields, want 88", id, len(fields))
		}
		for _, name := range []string{"battle_win", "battle_lose", "battle_draw"} {
			if fields[name].Value != "0" {
				t.Errorf("%s: %s = %q, want 0", id, name, fields[name].Value)
			}
		}
		for i := 1; i <= 5; i++ {
			if fields["rev"+strconv.Itoa(i)+"_name"].Type != database.SakeFieldTypeUnicodeString {
				t.Errorf("%s: rev%d_name is not a Unicode string", id, i)
			}
		}
	}
}
