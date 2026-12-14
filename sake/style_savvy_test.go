package sake

import (
	"testing"
	"wwfc/database"
)

// Style Savvy creates its mannequin records empty and later lists them with GetMyRecords("recordid",
// "num_ratings"). A record missing a requested field is dropped, so without a default for num_ratings the
// game saw no mannequins and could not load the shop ("unable to obtain data").
func TestStyleSavvyMannequinListed(t *testing.T) {
	for _, tableID := range []string{"EUNewMannequin", "USNewMannequin", "NewMannequin"} {
		table := GetTable("girlsds", tableID)
		if table == nil {
			t.Fatalf("%s: no table", tableID)
		}
		rec := database.SakeRecord{GameId: 1607, TableId: tableID, RecordId: 665846155, OwnerId: 7, Fields: map[string]database.SakeField{}}
		req := StorageRequestCommon{}
		req.Fields.String = []string{"recordid", "num_ratings"}

		resp, result := fillResponseValues("test", 7, table, []database.SakeRecord{rec}, req)
		if result != ResultSuccess || len(resp.ArrayOfRecordValue) != 1 || len(resp.ArrayOfRecordValue[0].RecordValues) != 2 {
			t.Errorf("%s: got %d rows (%v), want 1 row of 2 values", tableID, len(resp.ArrayOfRecordValue), result)
		}
	}
}
