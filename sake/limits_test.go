package sake

import (
	"strings"
	"testing"
)

func TestRequestLimits(t *testing.T) {
	ok := StorageRequestCommon{TableID: "bbdx_scores", Fields: ArrayOfString{[]string{"ownerid", "filestore.create_time"}}}
	if r := checkRequestLimits(ok); r != ResultSuccess {
		t.Fatal(r)
	}
	for name, request := range map[string]StorageRequestCommon{
		"table name": {TableID: "a b"},
		"fields":     {Fields: ArrayOfString{make([]string, maxRequestedFields+1)}},
		"ids":        {RecordIDs: ArrayOfInt{make([]int32, maxRequestedIDs+1)}},
		"sort":       {Sort: strings.Repeat("a", maxSortLength+1)},
	} {
		if checkRequestLimits(request) == ResultSuccess {
			t.Error(name, "accepted")
		}
	}
}
