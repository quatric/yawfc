// Sake tables from the community Sake documentation (sake-documentation_v2.txt).

package sake

import "wwfc/database"

// docTables are the Sake tables documented from the original servers for games without a hand-written
// definition in TableDefinitions. Permissions and field types are copied as documented: unsure types (marked
// "?") only fill in fields a record lacks on reads and are never used to reject a write; undocumented
// permissions keep the defaults. Hand-written definitions always win.
var docTables = map[string]SakeTable{
	"bandbrosds/bbdx_info": {
		Fields: map[string]SakeFieldDefinition{
			"message":  {Type: database.SakeFieldTypeUnicodeString},
			"serialid": {Type: database.SakeFieldTypeInt},
			"stat":     {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"message":  database.SakeFieldTypeUnicodeString,
			"serialid": database.SakeFieldTypeInt,
			"stat":     database.SakeFieldTypeInt,
		},
	},
	"bandbrosds/bbdx_player": {
		Fields: map[string]SakeFieldDefinition{
			"stat": {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"stat": database.SakeFieldTypeInt,
		},
	},
	"bandbrosds/bbdx_search": {
		Fields: map[string]SakeFieldDefinition{
			"artist_name":           {Type: database.SakeFieldTypeAsciiString},
			"average_rating":        {Type: database.SakeFieldTypeFloat},
			"creator_name":          {Type: database.SakeFieldTypeAsciiString},
			"filestore":             {Type: database.SakeFieldTypeInt},
			"filestore.create_time": {Type: database.SakeFieldTypeDateAndTime},
			"is_lyric":              {Type: database.SakeFieldTypeBoolean},
			"num_ratings":           {Type: database.SakeFieldTypeInt},
			"serialid":              {Type: database.SakeFieldTypeInt},
			"song_code":             {Type: database.SakeFieldTypeAsciiString},
			"song_name":             {Type: database.SakeFieldTypeAsciiString},
			"sum_ratings":           {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"artist_name":           database.SakeFieldTypeAsciiString,
			"average_rating":        database.SakeFieldTypeFloat,
			"creator_name":          database.SakeFieldTypeAsciiString,
			"filestore":             database.SakeFieldTypeInt,
			"filestore.create_time": database.SakeFieldTypeDateAndTime,
			"is_lyric":              database.SakeFieldTypeBoolean,
			"num_ratings":           database.SakeFieldTypeInt,
			"serialid":              database.SakeFieldTypeInt,
			"song_code":             database.SakeFieldTypeAsciiString,
			"song_name":             database.SakeFieldTypeAsciiString,
			"sum_ratings":           database.SakeFieldTypeInt,
		},
	},
	"bandbrosEUds/bbdx_info": {
		Fields: map[string]SakeFieldDefinition{
			"message":  {Type: database.SakeFieldTypeUnicodeString},
			"serialid": {Type: database.SakeFieldTypeInt},
			"stat":     {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"message":  database.SakeFieldTypeUnicodeString,
			"serialid": database.SakeFieldTypeInt,
			"stat":     database.SakeFieldTypeInt,
		},
	},
	"bandbrosEUds/bbdx_player": {
		Fields: map[string]SakeFieldDefinition{
			"stat": {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"stat": database.SakeFieldTypeInt,
		},
	},
	"dental2ds/tbl_main": {
		Fields: map[string]SakeFieldDefinition{
			"player_name": {Type: database.SakeFieldTypeUnicodeString},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"player_name": database.SakeFieldTypeUnicodeString,
		},
	},
	"dental2ds/tbl_main_na": {
		Fields: map[string]SakeFieldDefinition{
			"player_name": {Type: database.SakeFieldTypeUnicodeString},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"player_name": database.SakeFieldTypeUnicodeString,
		},
	},
	"girlsds/EUNewMannequin": {
		// Created empty; the game lists them with GetMyRecords("recordid", "num_ratings"), and a record
		// missing a requested field is dropped, which left the game with no mannequins.
		MissingFieldTypes: map[string]database.SakeFieldType{"num_ratings": database.SakeFieldTypeInt},
	},
	"girlsds/EUNewShop": {
		Fields: map[string]SakeFieldDefinition{
			"EUbg":                       {Type: database.SakeFieldTypeByte},
			"EUcenter_mannequin_color":   {Type: database.SakeFieldTypeByte},
			"EUcenter_mannequin_costume": {Type: database.SakeFieldTypeBinaryData},
			"EUcenter_mannequin_id":      {Type: database.SakeFieldTypeInt},
			"EUdisplay":                  {Type: database.SakeFieldTypeByte},
			"EUdisplay_owner":            {Type: database.SakeFieldTypeBoolean},
			"EUhash":                     {Type: database.SakeFieldTypeBinaryData},
			"EUlast_modified":            {Type: database.SakeFieldTypeInt},
			"EUleft_mannequin_color":     {Type: database.SakeFieldTypeByte},
			"EUleft_mannequin_costume":   {Type: database.SakeFieldTypeBinaryData},
			"EUleft_mannequin_id":        {Type: database.SakeFieldTypeInt},
			"EUopne_flag":                {Type: database.SakeFieldTypeBoolean},
			"EUowner_face":               {Type: database.SakeFieldTypeBinaryData},
			"EUowner_name":               {Type: database.SakeFieldTypeUnicodeString},
			"EUright_mannequin_color":    {Type: database.SakeFieldTypeByte},
			"EUright_mannequin_costume":  {Type: database.SakeFieldTypeBinaryData},
			"EUright_mannequin_id":       {Type: database.SakeFieldTypeInt},
			"EUshop_name":                {Type: database.SakeFieldTypeUnicodeString},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"EUbg":                       database.SakeFieldTypeByte,
			"EUcenter_mannequin_color":   database.SakeFieldTypeByte,
			"EUcenter_mannequin_costume": database.SakeFieldTypeBinaryData,
			"EUcenter_mannequin_id":      database.SakeFieldTypeInt,
			"EUdisplay":                  database.SakeFieldTypeByte,
			"EUdisplay_owner":            database.SakeFieldTypeBoolean,
			"EUhash":                     database.SakeFieldTypeBinaryData,
			"EUlast_modified":            database.SakeFieldTypeInt,
			"EUleft_mannequin_color":     database.SakeFieldTypeByte,
			"EUleft_mannequin_costume":   database.SakeFieldTypeBinaryData,
			"EUleft_mannequin_id":        database.SakeFieldTypeInt,
			"EUopne_flag":                database.SakeFieldTypeBoolean,
			"EUowner_face":               database.SakeFieldTypeBinaryData,
			"EUowner_name":               database.SakeFieldTypeUnicodeString,
			"EUright_mannequin_color":    database.SakeFieldTypeByte,
			"EUright_mannequin_costume":  database.SakeFieldTypeBinaryData,
			"EUright_mannequin_id":       database.SakeFieldTypeInt,
			"EUshop_name":                database.SakeFieldTypeUnicodeString,
		},
	},
	"girlsds/NewMannequin": {
		// Created empty; the game lists them with GetMyRecords("recordid", "num_ratings"), and a record
		// missing a requested field is dropped, which left the game with no mannequins.
		MissingFieldTypes: map[string]database.SakeFieldType{"num_ratings": database.SakeFieldTypeInt},
	},
	"girlsds/NewShop": {},
	"girlsds/USNewMannequin": {
		// Created empty; the game lists them with GetMyRecords("recordid", "num_ratings"), and a record
		// missing a requested field is dropped, which left the game with no mannequins.
		MissingFieldTypes: map[string]database.SakeFieldType{"num_ratings": database.SakeFieldTypeInt},
	},
	"girlsds/USNewShop": {},
	"girlskoreads/Mannequin": {
		// Created empty; the game lists them with GetMyRecords("recordid", "num_ratings"), and a record
		// missing a requested field is dropped, which left the game with no mannequins.
		MissingFieldTypes: map[string]database.SakeFieldType{"num_ratings": database.SakeFieldTypeInt},
	},
	"girlskoreads/Shop": {},
	"guinnesswrds/ProfileNames": {
		Rateable:         RateableNo,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		Fields: map[string]SakeFieldDefinition{
			"Country":   {Type: database.SakeFieldTypeByte},
			"OwnerName": {Type: database.SakeFieldTypeUnicodeString},
			"Region":    {Type: database.SakeFieldTypeByte},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"Country":   database.SakeFieldTypeByte,
			"OwnerName": database.SakeFieldTypeUnicodeString,
			"Region":    database.SakeFieldTypeByte,
		},
	},
	"guinnesswrwii/ProfileNames": {
		Rateable:         RateableNo,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		Fields: map[string]SakeFieldDefinition{
			"Country":   {Type: database.SakeFieldTypeByte},
			"OwnerName": {Type: database.SakeFieldTypeUnicodeString},
			"Region":    {Type: database.SakeFieldTypeByte},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"Country":   database.SakeFieldTypeByte,
			"OwnerName": database.SakeFieldTypeUnicodeString,
			"Region":    database.SakeFieldTypeByte,
		},
	},
	"guinnesswrwii/RecordTable": {
		Rateable:         RateableNo,
		PublicPermCreate: PermissionAllowed,
		PublicPermRead:   PermissionAllowed,
		Fields: map[string]SakeFieldDefinition{
			"AvatarModel": {Type: database.SakeFieldTypeByte},
			"AvatarName":  {Type: database.SakeFieldTypeUnicodeString},
			"AvatarParts": {Type: database.SakeFieldTypeBinaryData},
			"Country":     {Type: database.SakeFieldTypeByte},
			"DateTimeSet": {Type: database.SakeFieldTypeDateAndTime, Default: "{CURRENT_TIMESTAMP}"},
			"GameID":      {Type: database.SakeFieldTypeByte},
			"OwnerName":   {Type: database.SakeFieldTypeUnicodeString},
			"Region":      {Type: database.SakeFieldTypeByte},
			"Score":       {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"AvatarModel": database.SakeFieldTypeByte,
			"AvatarName":  database.SakeFieldTypeUnicodeString,
			"AvatarParts": database.SakeFieldTypeBinaryData,
			"Country":     database.SakeFieldTypeByte,
			"DateTimeSet": database.SakeFieldTypeDateAndTime,
			"GameID":      database.SakeFieldTypeByte,
			"OwnerName":   database.SakeFieldTypeUnicodeString,
			"Region":      database.SakeFieldTypeByte,
			"Score":       database.SakeFieldTypeInt,
		},
	},
	"imagineartds/artwork": {
		MissingFieldTypes: map[string]database.SakeFieldType{
			"ds_hash_key": database.SakeFieldTypeAsciiString,
			"image":       database.SakeFieldTypeInt,
			"private":     database.SakeFieldTypeBoolean,
		},
	},
	"imagineartds/stats": {
		MissingFieldTypes: map[string]database.SakeFieldType{
			"ds_hash_key": database.SakeFieldTypeAsciiString,
		},
	},
	"imaginejdds/jewelry": {
		Fields: map[string]SakeFieldDefinition{
			"boutique_color_theme_id": {Type: database.SakeFieldTypeInt},
			"boutique_name":           {Type: database.SakeFieldTypeAsciiString, Default: "{EMPTY}"},
			"coins_total_value":       {Type: database.SakeFieldTypeInt},
			"ds_hash_key":             {Type: database.SakeFieldTypeAsciiString},
			"has_letters_numbers":     {Type: database.SakeFieldTypeBoolean},
			"jewelry_image":           {Type: database.SakeFieldTypeInt},
			"materials":               {Type: database.SakeFieldTypeBinaryData},
			"pattern_id":              {Type: database.SakeFieldTypeInt},
			"private":                 {Type: database.SakeFieldTypeBoolean, Default: "true"},
			"time_to_create":          {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"boutique_color_theme_id": database.SakeFieldTypeInt,
			"boutique_name":           database.SakeFieldTypeAsciiString,
			"coins_total_value":       database.SakeFieldTypeInt,
			"ds_hash_key":             database.SakeFieldTypeAsciiString,
			"has_letters_numbers":     database.SakeFieldTypeBoolean,
			"jewelry_image":           database.SakeFieldTypeInt,
			"materials":               database.SakeFieldTypeBinaryData,
			"pattern_id":              database.SakeFieldTypeInt,
			"private":                 database.SakeFieldTypeBoolean,
			"time_to_create":          database.SakeFieldTypeInt,
		},
	},
	"imaginejdds/stats": {
		Fields: map[string]SakeFieldDefinition{
			"current_level":                   {Type: database.SakeFieldTypeInt, Default: "1"},
			"ds_hash_key":                     {Type: database.SakeFieldTypeAsciiString},
			"number_customers_encountered":    {Type: database.SakeFieldTypeInt, Default: "0"},
			"number_regular_customers_served": {Type: database.SakeFieldTypeInt, Default: "0"},
			"number_star_customers_served":    {Type: database.SakeFieldTypeInt, Default: "0"},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"current_level":                   database.SakeFieldTypeInt,
			"ds_hash_key":                     database.SakeFieldTypeAsciiString,
			"number_customers_encountered":    database.SakeFieldTypeInt,
			"number_regular_customers_served": database.SakeFieldTypeInt,
			"number_star_customers_served":    database.SakeFieldTypeInt,
		},
	},
	"imaginejdds/unlocks": {
		Fields: map[string]SakeFieldDefinition{
			"ds_hash_key": {Type: database.SakeFieldTypeAsciiString},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"ds_hash_key": database.SakeFieldTypeAsciiString,
		},
	},
	"Jyotrainwii/JyoshikiData": {},
	"mmvdkds/tblNintendoMapEur": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeBackend,
		PublicPermCreate: PermissionDenied,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionDenied,
		OwnerPermDelete:  PermissionDenied,
		Fields: map[string]SakeFieldDefinition{
			"map1":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map2":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map3":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map4":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map5":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map6":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map7":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map8":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"nintendo_name": {Type: database.SakeFieldTypeUnicodeString, Default: "NINTENDO"},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"map1":          database.SakeFieldTypeInt,
			"map2":          database.SakeFieldTypeInt,
			"map3":          database.SakeFieldTypeInt,
			"map4":          database.SakeFieldTypeInt,
			"map5":          database.SakeFieldTypeInt,
			"map6":          database.SakeFieldTypeInt,
			"map7":          database.SakeFieldTypeInt,
			"map8":          database.SakeFieldTypeInt,
			"nintendo_name": database.SakeFieldTypeUnicodeString,
		},
	},
	"mmvdkds/tblNintendoMapJap": {
		Rateable:         RateableNo,
		OwnerType:        OwnerTypeBackend,
		PublicPermCreate: PermissionDenied,
		PublicPermRead:   PermissionAllowed,
		OwnerPermUpdate:  PermissionDenied,
		OwnerPermDelete:  PermissionDenied,
		Fields: map[string]SakeFieldDefinition{
			"map1":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map2":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map3":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map4":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map5":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map6":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map7":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"map8":          {Type: database.SakeFieldTypeInt, Default: "0"},
			"nintendo_name": {Type: database.SakeFieldTypeUnicodeString, Default: "NINTENDO"},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"map1":          database.SakeFieldTypeInt,
			"map2":          database.SakeFieldTypeInt,
			"map3":          database.SakeFieldTypeInt,
			"map4":          database.SakeFieldTypeInt,
			"map5":          database.SakeFieldTypeInt,
			"map6":          database.SakeFieldTypeInt,
			"map7":          database.SakeFieldTypeInt,
			"map8":          database.SakeFieldTypeInt,
			"nintendo_name": database.SakeFieldTypeUnicodeString,
		},
	},
	"petz09ds/petzinfo": {
		MissingFieldTypes: map[string]database.SakeFieldType{
			"ds_hash_key": database.SakeFieldTypeAsciiString,
		},
	},
	"petz09ds/pictures": {},
	"slclothingds/clothing": {
		Fields: map[string]SakeFieldDefinition{
			"clothing_data":     {Type: database.SakeFieldTypeBinaryData},
			"ds_hash_key":       {Type: database.SakeFieldTypeAsciiString},
			"garment_color":     {Type: database.SakeFieldTypeInt},
			"garment_type":      {Type: database.SakeFieldTypeByte},
			"garment_variation": {Type: database.SakeFieldTypeShort},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"clothing_data":     database.SakeFieldTypeBinaryData,
			"ds_hash_key":       database.SakeFieldTypeAsciiString,
			"garment_color":     database.SakeFieldTypeInt,
			"garment_type":      database.SakeFieldTypeByte,
			"garment_variation": database.SakeFieldTypeShort,
		},
	},
	"trkmaniawii/custom": {
		MissingFieldTypes: map[string]database.SakeFieldType{
			"date":        database.SakeFieldTypeInt,
			"isValidated": database.SakeFieldTypeBoolean,
			"name":        database.SakeFieldTypeAsciiString,
			"trackFile":   database.SakeFieldTypeInt,
		},
	},
	"trkmaniawii/customDLC": {
		MissingFieldTypes: map[string]database.SakeFieldType{
			"date":        database.SakeFieldTypeInt,
			"isDLC":       database.SakeFieldTypeBoolean,
			"isValidated": database.SakeFieldTypeBoolean,
			"name":        database.SakeFieldTypeAsciiString,
			"trackFile":   database.SakeFieldTypeInt,
		},
	},
	"trkmaniawii/player": {
		Fields: map[string]SakeFieldDefinition{
			"avatar": {Type: database.SakeFieldTypeInt, Default: "0"},
			"count":  {Type: database.SakeFieldTypeInt, Default: "0"},
			"ladder": {Type: database.SakeFieldTypeInt, Default: "0"},
			"loses":  {Type: database.SakeFieldTypeInt, Default: "0"},
			"mii":    {Type: database.SakeFieldTypeInt, Default: "0"},
			"name":   {Type: database.SakeFieldTypeAsciiString, Default: "{EMPTY}"},
			"row":    {Type: database.SakeFieldTypeInt},
			"wins":   {Type: database.SakeFieldTypeInt, Default: "0"},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"avatar": database.SakeFieldTypeInt,
			"count":  database.SakeFieldTypeInt,
			"ladder": database.SakeFieldTypeInt,
			"loses":  database.SakeFieldTypeInt,
			"mii":    database.SakeFieldTypeInt,
			"name":   database.SakeFieldTypeAsciiString,
			"row":    database.SakeFieldTypeInt,
			"wins":   database.SakeFieldTypeInt,
		},
	},
	"trkmaniawii/solo": {
		Fields: map[string]SakeFieldDefinition{
			"date":      {Type: database.SakeFieldTypeInt},
			"ghostid":   {Type: database.SakeFieldTypeInt},
			"ghostsize": {Type: database.SakeFieldTypeInt},
			"ghosttime": {Type: database.SakeFieldTypeFloat},
			"time":      {Type: database.SakeFieldTypeFloat},
			"trackid":   {Type: database.SakeFieldTypeInt},
		},
		MissingFieldTypes: map[string]database.SakeFieldType{
			"date":      database.SakeFieldTypeInt,
			"ghostid":   database.SakeFieldTypeInt,
			"ghostsize": database.SakeFieldTypeInt,
			"ghosttime": database.SakeFieldTypeFloat,
			"time":      database.SakeFieldTypeFloat,
			"trackid":   database.SakeFieldTypeInt,
		},
	},
}

func init() {
	for k, t := range docTables {
		if _, ok := TableDefinitions[k]; !ok {
			TableDefinitions[k] = t
		}
	}
}
