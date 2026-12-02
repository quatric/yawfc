package sake

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/database"
)

func isBandBros(name string) bool {
	return strings.EqualFold(name, "bandbrosds") || strings.EqualFold(name, "bandbrosEUds")
}

var bandBrosSerialRe = regexp.MustCompile(`serialid\s*=\s*(-?\d+)`)

// defaultBandBrosInfo is the bbdx_info record for the console named in the search filter. The documented fields
// (serialid, stat, message) have unknown defaults, so stat is 1 and message is empty.
func defaultBandBrosInfo(gameID int, owner int32, filter string) database.SakeRecord {
	serial := "0"
	if m := bandBrosSerialRe.FindStringSubmatch(filter); m != nil {
		serial = m[1]
	}
	return database.SakeRecord{GameId: gameID, OwnerId: owner, TableId: "bbdx_info", Fields: map[string]database.SakeField{
		"serialid": {Type: database.SakeFieldTypeInt, Value: serial},
		"stat":     {Type: database.SakeFieldTypeInt, Value: "1"}, // 0 makes the game report a communication error
		"message":  {Type: database.SakeFieldTypeUnicodeString, Value: ""},
	}}
}

var bandBrosSongRe = regexp.MustCompile(`^S(\d{10})(_PR)?\.bin$`)

// BandBrosSongFile returns the uploaded song for a DLS1 file name S<record id>[_PR].bin. The original backend
// mirrored every uploaded song to DLS1 under its bbdx_scores record id; the preview (_PR) is the same file.
func BandBrosSongFile(name string) ([]byte, bool) {
	m := bandBrosSongRe.FindStringSubmatch(name)
	if m == nil {
		return nil, false
	}
	id, err := strconv.ParseInt(m[1], 10, 32)
	if err != nil {
		return nil, false
	}
	records, err := db.GetSakeRecords(common.GetGameIDOrPanic("bandbrosEUds"), nil, "bbdx_scores", []int32{int32(id)}, nil, "")
	if err != nil || len(records) == 0 {
		return nil, false
	}
	fileID := strings.TrimSpace(records[0].Fields["filestore"].Value)
	if _, err := strconv.ParseUint(fileID, 10, 32); err != nil {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Join(mvdkFileDir, fileID))
	return data, err == nil
}
