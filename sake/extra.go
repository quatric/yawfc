package sake

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// Sake operations beyond the original Create/Update/GetMy/Search set,
// needed by DS titles such as Mario vs. Donkey Kong.

type DeleteRecordResponse struct {
	DeleteRecordResult Result
}

type GetSpecificRecordsResponse struct {
	GetSpecificRecordsResult Result
	Values                   ArrayOfArrayOfRecordValue `xml:"values"`
}

type GetRandomRecordsResponse struct {
	GetRandomRecordsResult Result
	Values                 ArrayOfArrayOfRecordValue `xml:"values"`
}

type GetRecordCountResponse struct {
	GetRecordCountResult Result
	Count                int32 `xml:"count"`
}

type GetRecordLimitResponse struct {
	GetRecordLimitResult Result
	LimitPerOwner        int32 `xml:"limitPerOwner"`
	NumOwned             int32 `xml:"numOwned"`
}

type RateRecordResponse struct {
	RateRecordResult Result
	NumRatings       int32   `xml:"numRatings"`
	AverageRating    float32 `xml:"averageRating"`
}

// publicTable looks up the table and reports whether it may be read by this request.
func readableTable(moduleName string, gameInfo common.GameInfo, tableID string) (*SakeTable, Result) {
	if tableID == "" {
		logging.Error(moduleName, "No table ID provided")
		return nil, ResultTableNotFound
	}
	table := GetTable(gameInfo.Name, tableID)
	if table != nil && table.Reserved {
		logging.Error(moduleName, "Attempt to access reserved table", aurora.Cyan(tableID))
		return nil, ResultTableNotFound
	}
	return table, ResultSuccess
}

func deleteRecord(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result) StorageResponseBody {
		return StorageResponseBody{DeleteRecordResponse: &DeleteRecordResponse{DeleteRecordResult: r}}
	}

	table, result := readableTable(moduleName, gameInfo, request.TableID)
	if result != ResultSuccess {
		return respond(result)
	}
	if !table.AllowsOwnerDelete() {
		return respond(ResultNoPermission)
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, nil, request.TableID, []int32{request.RecordID}, nil, "")
	if err != nil {
		logging.Error(moduleName, "Failed to look up record:", err)
		return respond(ResultDatabaseUnavailable)
	}
	if len(records) == 0 {
		return respond(ResultRecordNotFound)
	}
	if records[0].OwnerId != int32(profileId) {
		return respond(ResultNotOwned)
	}

	if _, err := db.DeleteSakeRecord(gameInfo.GameID, request.TableID, request.RecordID, int32(profileId)); err != nil {
		logging.Error(moduleName, "Failed to delete record:", err)
		return respond(ResultDatabaseUnavailable)
	}

	logging.Info(moduleName, "Deleted record", aurora.Cyan(request.RecordID), "in table", aurora.Cyan(request.TableID), "for profile", aurora.Cyan(profileId))
	return respond(ResultSuccess)
}

func getSpecificRecords(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result, v ArrayOfArrayOfRecordValue) StorageResponseBody {
		return StorageResponseBody{GetSpecificRecordsResponse: &GetSpecificRecordsResponse{GetSpecificRecordsResult: r, Values: v}}
	}

	table, result := readableTable(moduleName, gameInfo, request.TableID)
	if result != ResultSuccess {
		return respond(result, ArrayOfArrayOfRecordValue{})
	}
	if len(request.Fields.String) == 0 {
		return respond("BadNumFields", ArrayOfArrayOfRecordValue{})
	}
	if len(request.RecordIDs.Int) == 0 {
		return respond(ResultSuccess, ArrayOfArrayOfRecordValue{})
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, nil, request.TableID, request.RecordIDs.Int, request.Fields.String, "")
	if err != nil {
		logging.Error(moduleName, "Failed to get sake records from the database:", err)
		return respond(ResultDatabaseUnavailable, ArrayOfArrayOfRecordValue{})
	}
	records = visibleRecords(table, profileId, records)

	values, result := fillResponseValues(moduleName, profileId, table, records, request)
	logging.Info(moduleName, "Returning", aurora.Cyan(len(records)), "specific records from table", aurora.Cyan(request.TableID))
	return respond(result, values)
}

func getRandomRecords(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result, v ArrayOfArrayOfRecordValue) StorageResponseBody {
		return StorageResponseBody{GetRandomRecordsResponse: &GetRandomRecordsResponse{GetRandomRecordsResult: r, Values: v}}
	}

	table, result := readableTable(moduleName, gameInfo, request.TableID)
	if result != ResultSuccess {
		return respond(result, ArrayOfArrayOfRecordValue{})
	}
	if len(request.Fields.String) == 0 {
		return respond("BadNumFields", ArrayOfArrayOfRecordValue{})
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, nil, request.TableID, nil, request.Fields.String, "")
	if err != nil {
		logging.Error(moduleName, "Failed to get sake records from the database:", err)
		return respond(ResultDatabaseUnavailable, ArrayOfArrayOfRecordValue{})
	}
	records = visibleRecords(table, profileId, records)

	rand.Shuffle(len(records), func(i, j int) { records[i], records[j] = records[j], records[i] })
	if request.Max > 0 && len(records) > int(request.Max) {
		records = records[:request.Max]
	}

	values, result := fillResponseValues(moduleName, profileId, table, records, request)
	logging.Info(moduleName, "Returning", aurora.Cyan(len(records)), "random records from table", aurora.Cyan(request.TableID))
	return respond(result, values)
}

func getRecordCount(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result, n int) StorageResponseBody {
		return StorageResponseBody{GetRecordCountResponse: &GetRecordCountResponse{GetRecordCountResult: r, Count: int32(n)}}
	}

	table, result := readableTable(moduleName, gameInfo, request.TableID)
	if result != ResultSuccess {
		return respond(result, 0)
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, nil, request.TableID, nil, nil, request.Filter)
	if err != nil {
		logging.Error(moduleName, "Failed to count sake records:", err)
		return respond(ResultDatabaseUnavailable, 0)
	}
	records = visibleRecords(table, profileId, records)

	return respond(ResultSuccess, len(records))
}

func getRecordLimit(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result, limit, owned int) StorageResponseBody {
		return StorageResponseBody{GetRecordLimitResponse: &GetRecordLimitResponse{GetRecordLimitResult: r, LimitPerOwner: int32(limit), NumOwned: int32(owned)}}
	}

	table, result := readableTable(moduleName, gameInfo, request.TableID)
	if result != ResultSuccess {
		return respond(result, 0, 0)
	}

	limit := MaxSakeRecordsPerProfile
	if table != nil && table.LimitPerOwner > 0 {
		limit = table.LimitPerOwner
	}

	owned, err := db.GetSakeRecords(gameInfo.GameID, []int32{int32(profileId)}, request.TableID, nil, nil, "")
	if err != nil {
		logging.Error(moduleName, "Failed to count owned sake records:", err)
		return respond(ResultDatabaseUnavailable, 0, 0)
	}

	return respond(ResultSuccess, limit, len(owned))
}

func rateRecord(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	respond := func(r Result, n int, avg float64) StorageResponseBody {
		return StorageResponseBody{RateRecordResponse: &RateRecordResponse{RateRecordResult: r, NumRatings: int32(n), AverageRating: float32(avg)}}
	}

	if _, result := readableTable(moduleName, gameInfo, request.TableID); result != ResultSuccess {
		return respond(result, 0, 0)
	}
	// Rating a level-list view row rates the level itself.
	tableID := database.SakeRatingTable(gameInfo.GameID, request.TableID)
	table, result := readableTable(moduleName, gameInfo, tableID)
	if result != ResultSuccess {
		return respond(result, 0, 0)
	}
	if table == nil || table.Rateable != RateableYes {
		return respond(ResultNotRateable, 0, 0)
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, nil, tableID, []int32{request.RecordID}, nil, "")
	if err != nil {
		logging.Error(moduleName, "Failed to look up record:", err)
		return respond(ResultDatabaseUnavailable, 0, 0)
	}
	if len(records) == 0 {
		return respond(ResultRecordNotFound, 0, 0)
	}

	n, avg, err := db.RateSakeRecord(gameInfo.GameID, tableID, request.RecordID, int32(profileId), request.Rating)
	if err == database.ErrSakeAlreadyRated {
		return respond(ResultAlreadyRated, 0, 0)
	}
	if err != nil {
		logging.Error(moduleName, "Failed to rate record:", err)
		return respond(ResultDatabaseUnavailable, 0, 0)
	}

	logging.Info(moduleName, "Profile", aurora.Cyan(profileId), "rated record", aurora.Cyan(request.RecordID), "with", aurora.Cyan(request.Rating))
	return respond(ResultSuccess, n, avg)
}

// visibleRecords drops other owners' records when the table is not publicly readable.
func visibleRecords(table *SakeTable, profileId uint32, records []database.SakeRecord) []database.SakeRecord {
	if table.AllowsPublicRead() {
		return records
	}
	var out []database.SakeRecord
	for _, r := range records {
		if r.OwnerId == int32(profileId) {
			out = append(out, r)
		}
	}
	return out
}

// sortRecords orders records by a Sake sort expression: "field [asc|desc][, field [asc|desc]...]".
// Integers/floats compare numerically, everything else (strings, timestamps) lexically.
func sortRecords(records []database.SakeRecord, expr string) {
	type key struct {
		field string
		desc  bool
	}
	var keys []key
	for _, part := range strings.Split(expr, ",") {
		p := strings.Fields(part)
		// "+ field" and "- field" (or "+field") are ascending and descending.
		desc := false
		if len(p) > 0 && (p[0][0] == '+' || p[0][0] == '-') {
			desc = p[0][0] == '-'
			if p[0] = p[0][1:]; p[0] == "" {
				p = p[1:]
			}
		}
		if len(p) > 0 {
			keys = append(keys, key{p[0], desc || len(p) > 1 && strings.EqualFold(p[1], "desc")})
		}
	}
	if len(keys) == 0 {
		return
	}

	value := func(r database.SakeRecord, field string) (string, bool) {
		switch field {
		case "ownerid":
			return strconv.Itoa(int(r.OwnerId)), true
		case "recordid":
			return strconv.Itoa(int(r.RecordId)), true
		}
		if f, ok := r.Fields[field]; ok {
			return f.Value, true
		}
		for name, f := range r.Fields { // field names are case-insensitive
			if strings.EqualFold(name, field) {
				return f.Value, true
			}
		}
		return "", false
	}

	// cmp returns <0, 0 or >0; records missing the field sort last regardless of direction.
	cmp := func(a, b database.SakeRecord, k key) int {
		av, aok := value(a, k.field)
		bv, bok := value(b, k.field)
		if !aok || !bok {
			switch {
			case aok:
				return -1
			case bok:
				return 1
			}
			return 0
		}
		c := strings.Compare(av, bv)
		if af, err := strconv.ParseFloat(av, 64); err == nil {
			if bf, err := strconv.ParseFloat(bv, 64); err == nil {
				c = 0
				if af < bf {
					c = -1
				} else if af > bf {
					c = 1
				}
			}
		}
		if k.desc {
			c = -c
		}
		return c
	}

	sort.SliceStable(records, func(l, r int) bool {
		for _, k := range keys {
			if c := cmp(records[l], records[r], k); c != 0 {
				return c < 0
			}
		}
		return false
	})
}
