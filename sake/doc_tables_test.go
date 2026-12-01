package sake

import (
	"testing"
	"wwfc/database"
)

func TestDocTablesMerged(t *testing.T) {
	// documented table added, with its documented permissions
	eur := GetTable("mmvdkds", "tblNintendoMapEur")
	if eur == nil || eur.OwnerType != OwnerTypeBackend || eur.AllowsPublicCreate() {
		t.Fatalf("tblNintendoMapEur: %+v", eur)
	}
	// a hand-written definition is not replaced
	if g := GetTable("guinnesswrds", "RecordTable"); g == nil || g.Rateable != RateableUnknown {
		t.Fatalf("guinnesswrds/RecordTable replaced: %+v", g)
	}
}

func TestGameTablesMerged(t *testing.T) {
	if b := GetTable("smashbrosxwii", "submit"); b == nil || b.Fields["data"].Type != database.SakeFieldTypeInt {
		t.Fatalf("smashbrosxwii/submit: %+v", b)
	}
	if w := GetTable("madeinoreds", "box_us_eu"); w == nil || w.AllowsPublicCreate() {
		t.Fatalf("madeinoreds/box_us_eu: %+v", w)
	}
	p := GetTable("syachi2ds", "PlayerStats_v1")
	if p == nil || p.CheckValidField("RECORD_SAVE_IDX", database.SakeField{Type: database.SakeFieldTypeInt, Value: "1"}) != ResultFieldTypeInvalid {
		t.Fatalf("syachi2ds/PlayerStats_v1 should reject an int RECORD_SAVE_IDX: %+v", p)
	}
}
