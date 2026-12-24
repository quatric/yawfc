package sake

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
	"wwfc/database"
)

const (
	MaxSakeRecordsPerProfile = 96
	MaxSakeFieldsPerRecord   = 128 // Fossil Fighters Champions' team records have 86
	MaxSakeFieldValueLength  = 4096
)

const DateAndTimeFormat = "2006-01-02T15:04:05.000"

const (
	RateableUnknown = iota
	RateableYes
	RateableNo
)

type Rateable byte

const (
	OwnerTypeProfile = iota
	OwnerTypeBackend
)

type OwnerType byte

const (
	PermissionDefault = iota
	PermissionAllowed
	PermissionDenied
)

type Permission byte

type SakeFieldDefinition struct {
	// Type of the field.
	Type database.SakeFieldType
	// If empty, no default value will be set.
	// "{EMPTY}" can be used to set an empty string default value.
	// "{CURRENT_TIMESTAMP}" can be used to set the current timestamp as the default value (only for DateAndTime type).
	Default string
	// If zero, the default field length limit will be used.
	LengthLimit int

	// Optional function for custom validation.
	IsValidFunc func(value string) bool
	// Optional function for custom filtering. This function receives the value from the client AFTER validation, before inserting into the database.
	FilterFromClientFunc func(value string, isOwner bool) (string, Result)
	// Optional function for custom filtering. This function receives the value from the database before sending to the client.
	FilterFromDatabaseFunc func(value string, isOwner bool) (string, Result)
}

type SakeTable struct {
	// Determines whether the 'average_rating', 'my_rating', 'num_ratings', 'sum_ratings' fields are automatically added.
	Rateable Rateable
	// Defaults to profile-owned records if not specified.
	OwnerType OwnerType
	// Defaults to allowed if OwnerType is OwnerTypeProfile, denied otherwise.
	PublicPermCreate Permission
	// Defaults to allowed.
	PublicPermRead Permission
	// Defaults to allowed.
	OwnerPermUpdate Permission
	// Defaults to allowed.
	OwnerPermDelete Permission
	// Override the default maximum number of records per owner.
	LimitPerOwner int
	// If true, fields not specified in this table definition will be rejected.
	Hardened bool
	// If true, Sake will return a NoPermission error for requests that don't have a custom handler
	Reserved bool
	// Custom handler for SearchForRecords. Returns an array of response Sake records.
	SearchForRecordsHandler func(string, StorageRequestCommon) ([]database.SakeRecord, bool)
	// Field definitions for this table. The key is the field name.
	Fields map[string]SakeFieldDefinition
	// Types used only to answer requested fields a record doesn't have with a zero value,
	// instead of dropping the record. Never used to validate writes.
	MissingFieldTypes map[string]database.SakeFieldType
}

var TableDefinitions = map[string]SakeTable{
	// Mario vs. Donkey Kong: Mini-Land Mayhem. Tables, fields and access patterns from overlay 0.
	"playgroundds/tblPlayerInfo":         mlmTable(OwnerTypeProfile, 1),
	"playgroundds/tblMapInfo":            mlmMapTable(),
	"playgroundds/tblApproval":           mlmTable(OwnerTypeProfile, 0),
	"playgroundds/tblFavorites":          mlmTable(OwnerTypeProfile, 0),
	"playgroundds/tblOffensiveMap":       mlmTable(OwnerTypeProfile, 0),
	"playgroundds/tblContestSubmissions": mlmTable(OwnerTypeProfile, 0),
	"playgroundds/tblContestNotify":      mlmTable(OwnerTypeProfile, 0),
	// Server-curated content, seeded by hand.
	"playgroundds/tblRegionInfo":      mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblNewsfeed":        mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblContestInfo":     mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblContestHistory":  mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblContestWinners":  mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblNintendoMapInfo": mlmTable(OwnerTypeBackend, 0),
	// Read-only views built in database/sake.go (sakeVirtualTables).
	"playgroundds/tblJoinMapPlayerInfo":   mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblJoinPlayerFavorites": mlmTable(OwnerTypeBackend, 0),
	"playgroundds/tblJoinPlayerAllStats":  mlmTable(OwnerTypeBackend, 0),

	// Mario vs. Donkey Kong: Minis March Again! (DSiWare). Tables and fields from the ROM's Sake strings.
	"mvsdk25ds/tblPlayerInfo":   mlmTable(OwnerTypeProfile, 1),
	"mvsdk25ds/tblMapInfo":      mlmMapTable(),
	"mvsdk25ds/tblApproval":     mlmTable(OwnerTypeProfile, 0),
	"mvsdk25ds/tblOffensiveMap": mlmTable(OwnerTypeProfile, 0),
	"mvsdk25ds/tblRegionInfo":   mlmTable(OwnerTypeBackend, 0),
	"mvsdk25ds/tblNintendoMap":  mlmTable(OwnerTypeBackend, 0),

	// Jam with the Band (EU). Uploaded songs live in bbdx_scores; bbdx_search is the read-only list view of them.
	"bandbrosEUds/bbdx_scores": {Rateable: RateableYes},
	"bandbrosEUds/bbdx_search": {OwnerType: OwnerTypeBackend, PublicPermCreate: PermissionDenied, OwnerPermUpdate: PermissionDenied, OwnerPermDelete: PermissionDenied},

	// Jam with the Band (US/JP) uses the same tables.
	"bandbrosds/bbdx_scores": {Rateable: RateableYes},
	"bandbrosds/bbdx_search": {OwnerType: OwnerTypeBackend, PublicPermCreate: PermissionDenied, OwnerPermUpdate: PermissionDenied, OwnerPermDelete: PermissionDenied},

	// Metal Torrent (DSiWare, secure Sake: needs a NoSSL-patched ROM). Online rankings: one table,
	// written with gametype and score (score + 0x80000000, so signed order is score order),
	// read per game type. Other fields the game asks for are accepted and default to 0.
	"gokuidsi/topscore": {
		Rateable:          RateableNo,
		OwnerType:         OwnerTypeProfile,
		PublicPermCreate:  PermissionAllowed,
		PublicPermRead:    PermissionAllowed,
		OwnerPermUpdate:   PermissionAllowed,
		OwnerPermDelete:   PermissionAllowed,
		MissingFieldTypes: map[string]database.SakeFieldType{"gametype": database.SakeFieldTypeInt, "score": database.SakeFieldTypeInt},
	},

	// Spectrobes: Origins (Wii). One record per player: nickname, best dig time per stage (DIG_TIME_S000 to S027),
	// battle time and up to 10 screenshots (file fields screen_shot_00 to 09, uploaded to the file server).
	// Fields from the game's strings; types of the ones it reads back are only known to be numbers or a name.
	"spectro2wii/PlayInfo": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
		LimitPerOwner:    1,
		// the game's Data blob is 3564 bytes (4752 base64 characters), over the default 4096 limit
		Fields:            map[string]SakeFieldDefinition{"Data": {Type: database.SakeFieldTypeBinaryData, LengthLimit: 8192}},
		MissingFieldTypes: spectrobesFields(),
	},

	// Mario vs. Donkey Kong 2: Nintendo's curated levels. Seeded by the server (backend-owned),
	// readable by everyone, never created/changed/deleted by players.
	"mmvdkds/tblNintendoMap": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeBackend,
		PublicPermCreate: PermissionDenied,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionDenied,
		OwnerPermDelete:  PermissionDenied,
	},

	// Per-player level/stats data. Field set is not fully known yet, so unknown fields are accepted.
	"mmvdkds/tblPlayerInfo": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
		LimitPerOwner:    1,
	},

	// Player-uploaded custom levels (mapid, map_name, crc, ...). Field set is not fully
	// known yet, so unknown fields are accepted, same as tblPlayerInfo above. Missing
	// this definition entirely (table == nil) crashed CreateRecord with a nil map panic.
	"mmvdkds/tblMapInfo": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
	},

	"micchannelwii/userinfo": {
		Rateable:         RateableYes,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
		Fields: map[string]SakeFieldDefinition{
			"wiiid": {
				Type: database.SakeFieldTypeInt64,
			},
			"username": {
				Type: database.SakeFieldTypeBinaryData,
			},
			"friendkey": {
				Type: database.SakeFieldTypeInt64,
			},
		},
	},

	"mariokartwii/FriendInfo": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
		LimitPerOwner:    1,
		Hardened:         false, // To allow modding extra fields
		Fields: map[string]SakeFieldDefinition{
			"info": {
				Type:                   database.SakeFieldTypeBinaryData,
				FilterFromDatabaseFunc: filterMarioKartWiiFriendInfo,
			},
		},
	},
	"mariokartwii/GhostData": {
		Rateable:                RateableNo,
		OwnerType:               OwnerTypeProfile,
		PublicPermCreate:        PermissionAllowed,
		PublicPermRead:          PermissionAllowed,
		OwnerPermUpdate:         PermissionAllowed,
		OwnerPermDelete:         PermissionAllowed,
		Hardened:                true,
		Reserved:                true,
		SearchForRecordsHandler: getMarioKartWiiGhostDataRecord,
		Fields: map[string]SakeFieldDefinition{
			"fileid": {
				Type: database.SakeFieldTypeInt,
			},
			"profile": {
				Type: database.SakeFieldTypeInt,
			},
			"course": {
				Type: database.SakeFieldTypeInt,
			},
			"region": {
				Type: database.SakeFieldTypeInt,
			},
			"time": {
				Type: database.SakeFieldTypeInt,
			},
		},
	},
	"mariokartwii/StoredGhostData": {
		Rateable:                RateableNo,
		OwnerType:               OwnerTypeProfile,
		PublicPermCreate:        PermissionAllowed,
		PublicPermRead:          PermissionAllowed,
		OwnerPermUpdate:         PermissionAllowed,
		OwnerPermDelete:         PermissionAllowed,
		Hardened:                true,
		Reserved:                true,
		SearchForRecordsHandler: getMarioKartWiiStoredGhostDataRecord,
		Fields: map[string]SakeFieldDefinition{
			"fileid": {
				Type: database.SakeFieldTypeInt,
			},
			"profile": {
				Type: database.SakeFieldTypeInt,
			},
			"course": {
				Type: database.SakeFieldTypeInt,
			},
			"region": {
				Type: database.SakeFieldTypeInt,
			},
			"time": {
				Type: database.SakeFieldTypeInt,
			},
		},
	},

	"guinnesswrds/RecordTable": {
		Rateable:         RateableUnknown,
		OwnerType:        OwnerTypeProfile,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionAllowed,
		OwnerPermDelete:  PermissionAllowed,
		Fields: map[string]SakeFieldDefinition{
			"Score": {
				Type: database.SakeFieldTypeInt,
			},
			"GameID": {
				Type: database.SakeFieldTypeByte,
			},
			"Region": {
				Type: database.SakeFieldTypeByte,
			},
			"Country": {
				Type: database.SakeFieldTypeByte,
			},
			"OwnerName": {
				Type: database.SakeFieldTypeUnicodeString,
			},
			"AvatarName": {
				Type: database.SakeFieldTypeUnicodeString,
			},
			"AvatarModel": {
				Type: database.SakeFieldTypeByte,
			},
			"AvatarParts": {
				Type: database.SakeFieldTypeBinaryData,
			},
			"DateTimeSet": {
				Type:    database.SakeFieldTypeDateAndTime,
				Default: "{CURRENT_TIMESTAMP}",
			},
		},
	},
}

// Field types Mini-Land Mayhem uses, from the types it writes (player_name unicode, name_searchable ascii,
// region byte, mapN int) and from how it reads each value (ldrsh = short, ldrb = byte, 8-byte = int64,
// pointer+size = binary, float math = float).
var mlmFieldTypes = func() map[string]database.SakeFieldType {
	t := map[string]database.SakeFieldType{
		"region": database.SakeFieldTypeByte, "my_rating": database.SakeFieldTypeByte,
		"high_score":         database.SakeFieldTypeShort,
		"name_searchable":    database.SakeFieldTypeAsciiString,
		"contest_expiration": database.SakeFieldTypeInt64, "submit_expiration": database.SakeFieldTypeInt64,
		"map_data": database.SakeFieldTypeBinaryData, "rules_data": database.SakeFieldTypeBinaryData,
		"mapid.create_time": database.SakeFieldTypeDateAndTime,
	}
	for _, f := range []string{"player_name", "map_name", "author_name", "news_title", "news_content", "nintendo_name"} {
		t[f] = database.SakeFieldTypeUnicodeString
	}
	for _, f := range []string{"average_rating", "contest_average_rating", "cum_average_rating", "lifetime_average_rating"} {
		t[f] = database.SakeFieldTypeFloat
	}
	for _, f := range []string{"num_fans", "num_ratings", "kit", "shape", "time", "private", "approval_recordid",
		"approval_flag", "stat_fileid", "stat_fileid.downloads", "map_recordid", "num_contestwins", "favoriteid",
		"winnerid", "offensiveid", "submissionid", "allowed_regions", "min_ratings", "language", "enabled",
		"expired", "new", "contest_num_ratings", "cum_downloads", "cum_num_ratings", "lifetime_downloads",
		"lifetime_num_ratings", "mapid", "crc"} {
		t[f] = database.SakeFieldTypeInt
	}
	for i := 1; i <= 20; i++ {
		t["map"+strconv.Itoa(i)] = database.SakeFieldTypeInt
	}
	return t
}()

// Level tables take ratings through RateRecord, which keeps num_ratings/average_rating itself.
func mlmMapTable() SakeTable {
	t := mlmTable(OwnerTypeProfile, 0)
	t.Rateable = RateableYes
	return t
}

func mlmTable(owner OwnerType, limitPerOwner int) SakeTable {
	perm := Permission(PermissionAllowed)
	if owner == OwnerTypeBackend {
		perm = PermissionDenied
	}
	return SakeTable{
		Rateable:          RateableNo,
		OwnerType:         owner,
		PublicPermCreate:  perm,
		PublicPermRead:    PermissionAllowed,
		OwnerPermUpdate:   perm,
		OwnerPermDelete:   perm,
		LimitPerOwner:     limitPerOwner,
		MissingFieldTypes: mlmFieldTypes,
	}
}

func GetTable(gameName string, tableId string) *SakeTable {
	tableDef, exists := TableDefinitions[gameName+"/"+tableId]
	if !exists {
		return nil
	}
	return &tableDef
}

func (t *SakeTable) AllowsPublicCreate() bool {
	if t == nil {
		return true
	}
	if t.PublicPermCreate == PermissionDefault {
		return t.OwnerType == OwnerTypeProfile
	}
	return t.PublicPermCreate == PermissionAllowed
}

func (t *SakeTable) AllowsPublicRead() bool {
	if t == nil {
		return true
	}
	return t.PublicPermRead == PermissionAllowed || t.PublicPermRead == PermissionDefault
}

func (t *SakeTable) AllowsOwnerUpdate() bool {
	if t == nil {
		return true
	}
	return t.OwnerPermUpdate == PermissionAllowed || t.OwnerPermUpdate == PermissionDefault
}

func (t *SakeTable) AllowsOwnerDelete() bool {
	if t == nil {
		return true
	}
	return t.OwnerPermDelete == PermissionAllowed || t.OwnerPermDelete == PermissionDefault
}

func (t *SakeTable) GetDefaultFields() map[string]database.SakeField {
	if t == nil {
		return nil
	}
	defaultFields := make(map[string]database.SakeField)
	for fieldName, fieldDef := range t.Fields {
		if fieldDef.Default != "" {
			value := fieldDef.Default
			if value == "{CURRENT_TIMESTAMP}" && fieldDef.Type == database.SakeFieldTypeDateAndTime {
				value = time.Now().UTC().Format(DateAndTimeFormat)
			} else if value == "{EMPTY}" {
				value = ""
			}

			defaultFields[fieldName] = database.SakeField{
				Type:  fieldDef.Type,
				Value: value,
			}
		}
	}
	if t.Rateable == RateableYes {
		defaultFields["average_rating"] = database.SakeField{
			Type:  database.SakeFieldTypeFloat,
			Value: "0",
		}
		defaultFields["num_ratings"] = database.SakeField{
			Type:  database.SakeFieldTypeInt,
			Value: "0",
		}
	}

	return defaultFields
}

func (t *SakeTable) CheckValidField(fieldName string, field database.SakeField) Result {
	lengthLimit := MaxSakeFieldValueLength
	var verifyFunc func(value string) bool
	if t != nil && len(t.Fields) != 0 {
		fieldDef, exists := t.Fields[fieldName]
		if !exists {
			if t.Hardened {
				return ResultFieldNotFound
			}
		} else if fieldDef.Type != field.Type {
			return ResultFieldTypeInvalid
		}
		if fieldDef.LengthLimit > 0 {
			lengthLimit = fieldDef.LengthLimit
		}
		verifyFunc = fieldDef.IsValidFunc
	}
	if len(field.Value) > lengthLimit {
		return ResultFieldTypeInvalid
	}

	// These values may not be written to
	if fieldName == "average_rating" || fieldName == "my_rating" || fieldName == "num_ratings" || fieldName == "sum_ratings" {
		return ResultFieldNotFound
	}

	switch field.Type {
	case database.SakeFieldTypeByte:
		if len(field.Value) == 0 || len(field.Value) > 3 {
			return ResultFieldTypeInvalid
		}
		if parsed, err := strconv.ParseUint(field.Value, 10, 8); err != nil || strconv.FormatUint(parsed, 10) != field.Value {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeShort:
		if len(field.Value) == 0 || len(field.Value) > 6 {
			return ResultFieldTypeInvalid
		}
		if parsed, err := strconv.ParseInt(field.Value, 10, 16); err != nil || strconv.FormatInt(parsed, 10) != field.Value {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeInt:
		if len(field.Value) == 0 || len(field.Value) > 11 {
			return ResultFieldTypeInvalid
		}
		if parsed, err := strconv.ParseInt(field.Value, 10, 32); err != nil || strconv.FormatInt(parsed, 10) != field.Value {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeInt64:
		if len(field.Value) == 0 || len(field.Value) > 20 {
			return ResultFieldTypeInvalid
		}
		if parsed, err := strconv.ParseInt(field.Value, 10, 64); err != nil || strconv.FormatInt(parsed, 10) != field.Value {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeFloat:
		if len(field.Value) == 0 || len(field.Value) > 24 {
			return ResultFieldTypeInvalid
		}
		_, err := strconv.ParseFloat(field.Value, 32)
		if err != nil {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeBoolean:
		if field.Value != "true" && field.Value != "false" && field.Value != "1" && field.Value != "0" {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeDateAndTime:
		if len(field.Value) == 0 || len(field.Value) > 24 {
			return ResultFieldTypeInvalid
		}
		_, err := time.Parse(DateAndTimeFormat, field.Value)
		if err != nil {
			return ResultFieldTypeInvalid
		}

	case database.SakeFieldTypeBinaryData:
		if len(field.Value) == 0 {
			return ResultSuccess
		}
		binaryData, err := base64.StdEncoding.Strict().DecodeString(field.Value)
		if err != nil {
			return ResultFieldTypeInvalid
		}
		if len(binaryData) > lengthLimit {
			return ResultFieldTypeInvalid
		}
	}

	if verifyFunc != nil && !verifyFunc(field.Value) {
		return ResultFieldTypeInvalid
	}
	return ResultSuccess
}

func (t *SakeTable) FilterFieldFromClient(fieldName string, value string) (string, Result) {
	if t == nil || t.Fields == nil {
		return value, ResultSuccess
	}
	fieldDef, exists := t.Fields[fieldName]
	if !exists {
		return value, ResultSuccess
	}
	if fieldDef.FilterFromClientFunc == nil {
		return value, ResultSuccess
	}
	return fieldDef.FilterFromClientFunc(value, true)
}

func (t *SakeTable) FilterFieldFromDatabase(fieldName string, value string, isOwner bool) (string, Result) {
	if t == nil || t.Fields == nil {
		return value, ResultSuccess
	}
	fieldDef, exists := t.Fields[fieldName]
	if !exists {
		return value, ResultSuccess
	}
	if fieldDef.FilterFromDatabaseFunc == nil {
		return value, ResultSuccess
	}
	if t.OwnerType != OwnerTypeProfile {
		isOwner = false
	}
	return fieldDef.FilterFromDatabaseFunc(value, isOwner)
}

func spectrobesFields() map[string]database.SakeFieldType {
	f := map[string]database.SakeFieldType{
		"NICKNAME":    database.SakeFieldTypeUnicodeString,
		"BATTLE_TIME": database.SakeFieldTypeInt,
		"Data":        database.SakeFieldTypeBinaryData, // what the game's CreateRecord actually sends (observed)
	}
	for i := 0; i < 28; i++ {
		f[fmt.Sprintf("DIG_TIME_S%03d", i)] = database.SakeFieldTypeInt
	}
	for i := 0; i < 10; i++ {
		f[fmt.Sprintf("screen_shot_%02d", i)] = database.SakeFieldTypeInt
	}
	return f
}
