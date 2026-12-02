package sake

import (
	"regexp"
	"strings"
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
