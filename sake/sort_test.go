package sake

import (
	"testing"
	"wwfc/database"
)

func TestSortRecordsMultiKey(t *testing.T) {
	rec := func(id int32, rating, created string) database.SakeRecord {
		return database.SakeRecord{RecordId: id, Fields: map[string]database.SakeField{
			"average_rating":        {Value: rating},
			"filestore.create_time": {Value: created},
		}}
	}
	rs := []database.SakeRecord{rec(1, "3", "2026-01-01"), rec(2, "5", "2026-01-02"), rec(3, "5", "2026-01-03")}
	sortRecords(rs, "average_rating DESC, filestore.create_time DESC")
	if rs[0].RecordId != 3 || rs[1].RecordId != 2 || rs[2].RecordId != 1 {
		t.Errorf("got %d %d %d", rs[0].RecordId, rs[1].RecordId, rs[2].RecordId)
	}
}

func TestSortRecordsSigns(t *testing.T) {
	rs := []database.SakeRecord{{RecordId: 2}, {RecordId: 1}, {RecordId: 3}}
	sortRecords(rs, "+ recordid")
	if rs[0].RecordId != 1 || rs[2].RecordId != 3 {
		t.Errorf("+ recordid: %v", rs)
	}
	sortRecords(rs, "-recordid")
	if rs[0].RecordId != 3 || rs[2].RecordId != 1 {
		t.Errorf("-recordid: %v", rs)
	}
}
