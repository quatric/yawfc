package database

import (
	"testing"
	"wwfc/filter"
)

// Filter shapes Mini-Land Mayhem (playgroundds) builds, taken from its overlay 0 format strings.
var mlmFilters = []string{
	"region = 1",
	"(language = 1)",
	"(name_searchable = 'MARIO')",
	"(approval_flag & 3 = 1)",
	"(approval_flag & 3 = 1) and (POWER(2, region - 1) & 7 != 0)",
	"(approval_flag & 3 = 1) and (POWER(2, region - 1) & 7 != 0) and (kit = 2)",
	"(approval_flag & 3 = 1) and (POWER(2, region - 1) & 7 != 0) and (num_ratings >= 5) and (stat_fileid > 12345678901)",
	"(approval_flag & 3 = 1) and (shape = 2) and (POWER(2, region - 1) & 7 != 0)",
	"(approval_flag & 3 = 1) and (ownerid != 5) and (region = 1)",
	"(expired = 1) and (region = 1)",
	"(approval_flag & 3 = 1) and (region = 1) and (contest_expiration = 1234)",
	"(POWER(2, region - 1) & 7 != 0)",
	"(ownerid=1) or (ownerid=2) or (ownerid=3)",
	"recordid = 5",
	// Minis March Again (mvsdk25ds)
	"(approval_flag & 3 = 1) and (ownerid != 5) and (POWER(2, region - 1) & 7 != 0)",
	"(approval_flag & 3 = 1) and (ownerid != 5) and (POWER(2, region - 1) & 7 != 0) and (num_ratings >= 5)",
	"(approval_flag & 3 = 1) and (ownerid != 5) and (POWER(2, region - 1) & 7 != 0) and (kit = 2)",
	"mapid = 7",
	// Metal Torrent (gokuidsi): ranking per game type, "%s%03d"
	"gametype = 001",
	"gametype = 012",
}

func TestMLMFilters(t *testing.T) {
	for _, f := range mlmFilters {
		tree, err := filter.Parse(f)
		if err != nil {
			t.Errorf("parse %q: %v", f, err)
			continue
		}
		var sql string
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = nil
					t.Errorf("sql %q: panic %v", f, r)
				}
			}()
			sql, err = createSqlFilter(nil, tree)
		}()
		if err != nil {
			t.Errorf("sql %q: %v", f, err)
			continue
		}
		t.Logf("%s\n    -> %s", f, sql)
	}
}
