package sake

import "testing"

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
