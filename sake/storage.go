package sake

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/database"
	"wwfc/filter"
	"wwfc/logging"

	"github.com/jackc/pgx/v4"
	"github.com/logrusorgru/aurora/v3"
)

const (
	SOAPEnvNamespace = "http://schemas.xmlsoap.org/soap/envelope/"
	SakeNamespace    = "http://gamespy.net/sake"
)

const (
	ResultSuccess             = Result("Success")             // 4xx51
	ResultDatabaseUnavailable = Result("DatabaseUnavailable") // 4xx58
	ResultLoginTicketInvalid  = Result("LoginTicketInvalid")  // 4xx59
	ResultLoginTicketExpired  = Result("LoginTicketExpired")  // 4xx60
	ResultSecretKeyInvalid    = Result("SecretKeyInvalid")    // 4xx52
	ResultTableNotFound       = Result("TableNotFound")       // 4xx61
	ResultRecordNotFound      = Result("RecordNotFound")      // 4xx62
	ResultFieldNotFound       = Result("FieldNotFound")       // 4xx63
	ResultFieldTypeInvalid    = Result("FieldTypeInvalid")    // 4xx64
	ResultNoPermission        = Result("NoPermission")        // 4xx65
	ResultRecordLimitReached  = Result("RecordLimitReached")  // 4xx66
	ResultAlreadyRated        = Result("AlreadyRated")        // 4xx67
	ResultNotRateable         = Result("NotRateable")         // 4xx68
	ResultNotOwned            = Result("NotOwned")            // 4xx69
	ResultFilterInvalid       = Result("FilterInvalid")       // 4xx70
	ResultSortInvalid         = Result("SortInvalid")         // 4xx71
	ResultTargetFilterInvalid = Result("TargetFilterInvalid") // 4xx80
	ResultUnknownError        = Result("UnknownError")        // 4xx72
	ResultAlreadyReported     = Result("AlreadyReported")     // 4xx72
	ResultNotModerated        = Result("NotModerated")        // 4xx72
	ResultCategoryInvalid     = Result("CategoryInvalid")     // 4xx72
	ResultDuplicateRecord     = Result("DuplicateRecord")     // 4xx72
	ResultServiceDisabled     = Result("ServiceDisabled")     // 4xx53
)

// Sake storage requests are small SOAP documents.
const maxStorageRequestSize = 1 << 20

const (
	maxSakeNameLength  = 64
	maxRequestedFields = 256
	maxRequestedIDs    = 1024
	maxSortLength      = 256
	maxReturnedRecords = 1000
)

type Result string

type StorageRequestEnvelope struct {
	XMLName xml.Name           `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    StorageRequestBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type StorageRequestBody struct {
	Data StorageRequestCommon `xml:",any"`
}

// Combined struct for all of the different operations:
// CreateRecord, UpdateRecord, DeleteRecord, SearchForRecords, GetMyRecords
// GetSpecificRecords, GetRandomRecords, GetRecordCount, RateRecord, GetRecordLimit
type StorageRequestCommon struct {
	XMLName      xml.Name
	GameID       int32         `xml:"gameid"`
	LoginTicket  string        `xml:"loginTicket"`
	SecretKey    string        `xml:"secretKey"`
	TableID      string        `xml:"tableid"`
	RecordID     int32         `xml:"recordid"`
	Fields       ArrayOfString `xml:"fields"`
	Filter       string        `xml:"filter"`
	Sort         string        `xml:"sort"`
	Offset       int32         `xml:"offset"`
	Max          int32         `xml:"max"`
	TargetFilter string        `xml:"targetFilter"`
	Surrounding  int32         `xml:"surrounding"`
	OwnerIDs     ArrayOfInt    `xml:"ownerids"`
	RecordIDs    ArrayOfInt    `xml:"recordids"`
	CacheFlag    bool          `xml:"cacheFlag"`
	Rating       byte          `xml:"rating"`

	Values ArrayOfRecordField `xml:"values"`
}

// Combined struct for all of the different value types:
// ByteValue, ShortValue, IntValue, FloatValue, AsciiStringValue
// UnicodeStringValue, BooleanValue, DateAndTimeValue, BinaryDataValue
// Int64Value
type CommonValue struct {
	XMLName xml.Name
	Value   string `xml:"value"`
}

type StorageResponseEnvelope struct {
	XMLName       xml.Name            `xml:"s:Envelope"`
	NamespaceSoap string              `xml:"xmlns:s,attr"`
	Body          StorageResponseBody `xml:"s:Body"`
}

type StorageResponseBody struct {
	CreateRecordResponse     *CreateRecordResponse     `xml:"http://gamespy.net/sake CreateRecordResponse"`
	UpdateRecordResponse     *UpdateRecordResponse     `xml:"http://gamespy.net/sake UpdateRecordResponse"`
	GetMyRecordsResponse     *GetMyRecordsResponse     `xml:"http://gamespy.net/sake GetMyRecordsResponse"`
	SearchForRecordsResponse *SearchForRecordsResponse `xml:"http://gamespy.net/sake SearchForRecordsResponse"`

	DeleteRecordResponse       *DeleteRecordResponse       `xml:"http://gamespy.net/sake DeleteRecordResponse"`
	GetSpecificRecordsResponse *GetSpecificRecordsResponse `xml:"http://gamespy.net/sake GetSpecificRecordsResponse"`
	GetRandomRecordsResponse   *GetRandomRecordsResponse   `xml:"http://gamespy.net/sake GetRandomRecordsResponse"`
	GetRecordCountResponse     *GetRecordCountResponse     `xml:"http://gamespy.net/sake GetRecordCountResponse"`
	GetRecordLimitResponse     *GetRecordLimitResponse     `xml:"http://gamespy.net/sake GetRecordLimitResponse"`
	RateRecordResponse         *RateRecordResponse         `xml:"http://gamespy.net/sake RateRecordResponse"`
}

type CreateRecordResponse struct {
	CreateRecordResult Result
	RecordID           int32 `xml:"recordid"`
}

type UpdateRecordResponse struct {
	UpdateRecordResult Result
}

type GetMyRecordsResponse struct {
	GetMyRecordsResult Result
	Values             ArrayOfArrayOfRecordValue `xml:"values"`
}

type SearchForRecordsResponse struct {
	SearchForRecordsResult Result
	Values                 ArrayOfArrayOfRecordValue `xml:"values"`
}

type RecordField struct {
	Name  string      `xml:"name"`
	Value RecordValue `xml:"value"`
}

type RecordValue struct {
	Value CommonValue `xml:",any"`
}

type ArrayOfString struct {
	String []string `xml:"string"`
}

type ArrayOfInt struct {
	Int []int32 `xml:"int"`
}

type ArrayOfRecordValue struct {
	RecordValues []RecordValue `xml:"RecordValue"`
}

type ArrayOfArrayOfRecordValue struct {
	ArrayOfRecordValue []ArrayOfRecordValue `xml:"ArrayOfRecordValue"`
}

type ArrayOfRecordField struct {
	RecordFields []RecordField `xml:"RecordField"`
}

var (
	sakeTypeToTag = map[database.SakeFieldType]string{
		database.SakeFieldTypeByte:          "byteValue",
		database.SakeFieldTypeShort:         "shortValue",
		database.SakeFieldTypeInt:           "intValue",
		database.SakeFieldTypeFloat:         "floatValue",
		database.SakeFieldTypeAsciiString:   "asciiStringValue",
		database.SakeFieldTypeUnicodeString: "unicodeStringValue",
		database.SakeFieldTypeBoolean:       "booleanValue",
		database.SakeFieldTypeDateAndTime:   "dateAndTimeValue",
		database.SakeFieldTypeBinaryData:    "binaryDataValue",
		database.SakeFieldTypeInt64:         "int64Value",
	}

	tagToSakeType = common.ReverseMap(sakeTypeToTag).(map[string]database.SakeFieldType)

	storageRequestHandlers = map[string]func(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody{
		SakeNamespace + "/CreateRecord":     createRecord,
		SakeNamespace + "/UpdateRecord":     updateRecord,
		SakeNamespace + "/GetMyRecords":     getMyRecords,
		SakeNamespace + "/SearchForRecords": searchForRecords,

		SakeNamespace + "/DeleteRecord":       deleteRecord,
		SakeNamespace + "/GetSpecificRecords": getSpecificRecords,
		SakeNamespace + "/GetRandomRecords":   getRandomRecords,
		SakeNamespace + "/GetRecordCount":     getRecordCount,
		SakeNamespace + "/GetRecordLimit":     getRecordLimit,
		SakeNamespace + "/RateRecord":         rateRecord,
	}
)

func handleStorageRequest(w http.ResponseWriter, r *http.Request) {
	moduleName := "SAKE:Storage:" + r.RemoteAddr

	headerAction := r.Header.Get("SOAPAction")
	if headerAction == "" {
		logging.Error(moduleName, "No SOAPAction in header")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxStorageRequestSize))
	if err != nil {
		logging.Error(moduleName, "Failed to read request body:", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	started := time.Now()

	// Parse the SOAP request XML
	soap := StorageRequestEnvelope{}
	err = xml.Unmarshal(body, &soap)
	if err != nil {
		logging.Error(moduleName, "Received invalid XML")
		return
	}

	response := StorageResponseEnvelope{
		NamespaceSoap: SOAPEnvNamespace,
	}

	xmlName := soap.Body.Data.XMLName.Space + "/" + soap.Body.Data.XMLName.Local
	if headerAction == xmlName || headerAction == `"`+xmlName+`"` {
		logging.Info(moduleName, "SOAPAction:", aurora.Yellow(soap.Body.Data.XMLName.Local))

		handler, ok := storageRequestHandlers[xmlName]
		if !ok {
			logging.Error(moduleName, "Unsupported SOAPAction:", aurora.Cyan(xmlName))
			http.Error(w, "unsupported SOAPAction", http.StatusInternalServerError)
			return
		}

		profileId, gameInfo, result := getRequestIdentity(moduleName, soap.Body.Data)
		if result != ResultSuccess {
			logging.Error(moduleName, "Failed to get request identity:", aurora.Cyan(result))
			response.Body.setResultTag(xmlName, result)
		} else {
			request := soap.Body.Data
			if result := checkRequestLimits(request); result != ResultSuccess {
				logging.Error(moduleName, "Request over limits:", aurora.Cyan(result))
				response.Body.setResultTag(xmlName, result)
			} else {
				response.Body = handler(moduleName, profileId, gameInfo, request)
				logRequest(moduleName, gameInfo, request)
			}
		}
	} else {
		logging.Error(moduleName, "Invalid SOAPAction or XML request:", aurora.Cyan(headerAction))
	}

	out, err := xml.Marshal(response)
	if err != nil {
		panic(err)
	}

	payload := append([]byte(xml.Header), out...)

	writeStorageAnswer(moduleName, w, payload, started)
}

// A console on weak Wi-Fi needs well over ten seconds for a long list. Only the sending is limited here.
func writeStorageAnswer(moduleName string, w http.ResponseWriter, payload []byte, started time.Time) {
	limit := 20 * time.Second
	if len(payload) > 8<<10 {
		limit = 60 * time.Second
	}
	// Not supported by test recorders; the server's own connections support it.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(limit))

	w.Header().Set("Content-Type", "text/xml")
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	if _, err := w.Write(payload); err != nil {
		logging.Error(moduleName, "Failed to write response:", err)
		return
	}
	logging.Info(moduleName, "Answered", len(payload), "bytes in", time.Since(started).Round(time.Millisecond))
}

func checkRequestLimits(request StorageRequestCommon) Result {
	if request.TableID != "" && !validSakeName(request.TableID) {
		return ResultTableNotFound
	}
	if len(request.Fields.String) > maxRequestedFields {
		return ResultFieldNotFound
	}
	if len(request.OwnerIDs.Int) > maxRequestedIDs || len(request.RecordIDs.Int) > maxRequestedIDs {
		return ResultRecordLimitReached
	}
	if len(request.Filter) > filter.MaxLength {
		return ResultFilterInvalid
	}
	if len(request.Sort) > maxSortLength {
		return ResultSortInvalid
	}
	return ResultSuccess
}

// validSakeName reports whether s can be the name of a table or field.
func validSakeName(s string) bool {
	if s == "" || len(s) > maxSakeNameLength {
		return false
	}
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

// logRequest records the shape of a request, for writing table definitions. It never logs keys or tickets.
func logRequest(moduleName string, gameInfo common.GameInfo, request StorageRequestCommon) {
	names := request.Fields.String
	for _, field := range request.Values.RecordFields {
		names = append(names, field.Name)
	}
	logging.Info(moduleName, aurora.Yellow(request.XMLName.Local), "game", aurora.BrightCyan(gameInfo.Name), "table", fmt.Sprintf("%q", request.TableID),
		"fields", fmt.Sprintf("%.600q", strings.Join(names, ",")), "filter", fmt.Sprintf("%.200q", request.Filter), "sort", fmt.Sprintf("%.80q", request.Sort))
}

func getRequestIdentity(moduleName string, request StorageRequestCommon) (uint32, common.GameInfo, Result) {
	gameInfo := common.GetGameInfoByID(int(request.GameID))
	if gameInfo == nil {
		logging.Error(moduleName, "Invalid game ID:", aurora.Cyan(request.GameID))
		return 0, common.GameInfo{}, ResultDatabaseUnavailable
	}

	// Some DS titles (e.g. Mario vs. Donkey Kong 2) omit the secret key and rely on the login ticket alone.
	if request.SecretKey != "" && gameInfo.SecretKey != request.SecretKey {
		logging.Error(moduleName, "Secret key mismatch for", aurora.BrightCyan(gameInfo.Name))
		return 0, common.GameInfo{}, ResultSecretKeyInvalid
	}

	loginTicket := common.GPCMLoginTicket{}
	if err := loginTicket.Unmarshal(request.LoginTicket, gameInfo.Name); err != nil {
		logging.Error(moduleName, err)
		return 0, common.GameInfo{}, ResultLoginTicketInvalid
	}

	if banned, err := db.IsProfileBanned(loginTicket.ProfileID); err != nil {
		logging.Error(moduleName, "Failed to check ban:", err)
		return 0, common.GameInfo{}, ResultDatabaseUnavailable
	} else if banned {
		logging.Warn(moduleName, "Profile", aurora.Cyan(loginTicket.ProfileID), "is banned")
		return 0, common.GameInfo{}, ResultNoPermission
	}

	return loginTicket.ProfileID, *gameInfo, ResultSuccess
}

func createRecord(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	if reached, err := db.IsMaxSakeRecordsReached(profileId, MaxSakeRecordsPerProfile); err != nil {
		logging.Error(moduleName, "Failed to check max sake records:", err)
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultDatabaseUnavailable,
		}}
	} else if reached {
		logging.Error(moduleName, "Profile", aurora.Cyan(profileId), "has reached the maximum number of sake records")
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultRecordLimitReached,
		}}
	}

	if request.TableID == "" {
		logging.Error(moduleName, "No table ID provided")
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultTableNotFound,
		}}
	}

	table := GetTable(gameInfo.Name, request.TableID)
	if table != nil && table.Reserved {
		// Reserved for special handler
		logging.Error(moduleName, "Attempt to create record in reserved table", aurora.Cyan(request.TableID), "in game", aurora.BrightCyan(gameInfo.Name))
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultNoPermission,
		}}
	}

	if !table.AllowsPublicCreate() {
		logging.Error(moduleName, "Attempt to create record in table that doesn't allow public create", aurora.Cyan(request.TableID), "in game", aurora.BrightCyan(gameInfo.Name))
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultNoPermission,
		}}
	}

	var record database.SakeRecord
	var result Result
	record.Fields, result = getInputFields(moduleName, request, table, true)
	if result != ResultSuccess {
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: result,
		}}
	}

	addGameFileAttributes(gameInfo.Name, record.Fields)
	fillBandBrosNames(gameInfo.Name, request.TableID, record.Fields)

	record.GameId = gameInfo.GameID
	record.TableId = request.TableID
	record.RecordId = 0
	record.OwnerId = int32(profileId)

	// TODO: Limit number of records or fields a user can have
	recordId, err := db.InsertSakeRecord(record)
	if err != nil {
		logging.Error(moduleName, "Failed to insert sake record into the database:", err)
		return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
			CreateRecordResult: ResultDatabaseUnavailable,
		}}
	}

	logging.Info(moduleName, "Created record in table", aurora.Cyan(record.TableId), "with ID", aurora.Cyan(recordId), "for profile", aurora.Cyan(profileId))
	reportMvDKRecord(gameInfo, record.TableId, recordId, record.Fields)
	reportJWTBSong(gameInfo, record.TableId, recordId, record.Fields)

	return StorageResponseBody{CreateRecordResponse: &CreateRecordResponse{
		CreateRecordResult: ResultSuccess,
		RecordID:           recordId,
	}}
}

func getMyRecords(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	if len(request.Fields.String) == 0 {
		// GameSpy client doesn't consider zero fields valid
		return StorageResponseBody{GetMyRecordsResponse: &GetMyRecordsResponse{
			GetMyRecordsResult: "BadNumFields",
		}}
	}
	if request.TableID == "" {
		logging.Error(moduleName, "No table ID provided")
		return StorageResponseBody{GetMyRecordsResponse: &GetMyRecordsResponse{
			GetMyRecordsResult: ResultTableNotFound,
		}}
	}

	table := GetTable(gameInfo.Name, request.TableID)
	if table != nil && table.Reserved {
		logging.Error(moduleName, "Attempt to get my records from reserved table", aurora.Cyan(request.TableID))
		return StorageResponseBody{GetMyRecordsResponse: &GetMyRecordsResponse{
			GetMyRecordsResult: ResultTableNotFound,
		}}
	}

	records, err := db.GetSakeRecords(gameInfo.GameID, []int32{int32(profileId)}, request.TableID, nil, request.Fields.String, request.Filter)
	if err != nil {
		logging.Error(moduleName, "Failed to get sake records from the database:", err)
		if err == pgx.ErrNoRows {
			return StorageResponseBody{GetMyRecordsResponse: &GetMyRecordsResponse{
				GetMyRecordsResult: ResultRecordNotFound,
			}}
		}
		return StorageResponseBody{GetMyRecordsResponse: &GetMyRecordsResponse{
			GetMyRecordsResult: ResultDatabaseUnavailable,
		}}
	}

	// MvDK2 never creates its own tblPlayerInfo record; the original backend provisioned one per player.
	if len(records) == 0 && gameInfo.Name == "mmvdkds" && request.TableID == "tblPlayerInfo" {
		if _, err := db.InsertSakeRecord(defaultMvDKPlayerInfo(gameInfo.GameID, int32(profileId))); err == nil {
			records, _ = db.GetSakeRecords(gameInfo.GameID, []int32{int32(profileId)}, request.TableID, nil, request.Fields.String, request.Filter)
		}
	}

	responseValues, result := fillResponseValues(moduleName, profileId, table, records, request)
	response := GetMyRecordsResponse{
		GetMyRecordsResult: result,
		Values:             responseValues,
	}
	logging.Info(moduleName, "Returning", aurora.Cyan(len(records)), "records from table", aurora.Cyan(request.TableID), "for profile", aurora.Cyan(profileId))

	return StorageResponseBody{GetMyRecordsResponse: &response}
}

func updateRecord(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	if request.TableID == "" {
		logging.Error(moduleName, "No table ID provided")
		return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
			UpdateRecordResult: ResultTableNotFound,
		}}
	}

	table := GetTable(gameInfo.Name, request.TableID)
	if table != nil && table.Reserved {
		// Reserved for special handler
		logging.Error(moduleName, "Attempt to update record in reserved table", aurora.Cyan(request.TableID), "in game", aurora.BrightCyan(gameInfo.Name))
		return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
			UpdateRecordResult: ResultNoPermission,
		}}
	}

	if !table.AllowsOwnerUpdate() {
		logging.Error(moduleName, "Attempt to update record in table that doesn't allow owner update", aurora.Cyan(request.TableID), "in game", aurora.BrightCyan(gameInfo.Name))
		return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
			UpdateRecordResult: ResultNoPermission,
		}}
	}

	var record database.SakeRecord
	var result Result
	record.Fields, result = getInputFields(moduleName, request, table, false)
	if result != ResultSuccess {
		return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
			UpdateRecordResult: result,
		}}
	}

	addGameFileAttributes(gameInfo.Name, record.Fields)

	record.GameId = gameInfo.GameID
	record.TableId = request.TableID
	record.RecordId = int32(request.RecordID)
	record.OwnerId = int32(profileId)

	err := db.UpdateSakeRecord(record, int32(profileId))
	if err != nil {
		logging.Error(moduleName, "Failed to update sake record in the database:", err)
		if err == database.ErrSakeNotOwned {
			return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
				UpdateRecordResult: ResultNotOwned,
			}}
		}
		if err == pgx.ErrNoRows {
			return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
				UpdateRecordResult: ResultRecordNotFound,
			}}
		}
		return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
			UpdateRecordResult: ResultDatabaseUnavailable,
		}}
	}

	logging.Info(moduleName, "Updated record", aurora.Cyan(record.RecordId), "in table", aurora.Cyan(record.TableId), "for profile", aurora.Cyan(profileId))

	return StorageResponseBody{UpdateRecordResponse: &UpdateRecordResponse{
		UpdateRecordResult: ResultSuccess,
	}}
}

func searchForRecords(moduleName string, profileId uint32, gameInfo common.GameInfo, request StorageRequestCommon) StorageResponseBody {
	var records []database.SakeRecord

	if request.TableID == "" {
		logging.Error(moduleName, "No table ID provided")
		return StorageResponseBody{SearchForRecordsResponse: &SearchForRecordsResponse{
			SearchForRecordsResult: ResultTableNotFound,
		}}
	}

	table := GetTable(gameInfo.Name, request.TableID)

	if table != nil && table.SearchForRecordsHandler != nil {
		var ok bool
		records, ok = table.SearchForRecordsHandler(moduleName, request)
		if !ok {
			return StorageResponseBody{SearchForRecordsResponse: &SearchForRecordsResponse{
				SearchForRecordsResult: ResultUnknownError,
			}}
		}
	} else if table != nil && table.Reserved {
		logging.Error(moduleName, "Attempt to search for records in reserved table", aurora.Cyan(request.TableID))
		return StorageResponseBody{SearchForRecordsResponse: &SearchForRecordsResponse{
			SearchForRecordsResult: ResultTableNotFound,
		}}
	} else {
		ownerIds := request.OwnerIDs.Int
		if !table.AllowsPublicRead() {
			ownerIds = []int32{int32(profileId)}
		}

		var err error
		records, err = db.GetSakeRecords(gameInfo.GameID, ownerIds, request.TableID, nil, request.Fields.String, request.Filter)
		if err != nil {
			logging.Error(moduleName, "Failed to get sake records from the database:", err)
			return StorageResponseBody{SearchForRecordsResponse: &SearchForRecordsResponse{
				SearchForRecordsResult: ResultDatabaseUnavailable,
			}}
		}

		// Band Brothers DX never creates its own bbdx_info record; the original backend provisioned one per console.
		if len(records) == 0 && isBandBros(gameInfo.Name) && request.TableID == "bbdx_info" {
			if _, err := db.InsertSakeRecord(defaultBandBrosInfo(gameInfo.GameID, int32(profileId), request.Filter)); err == nil {
				records, _ = db.GetSakeRecords(gameInfo.GameID, ownerIds, request.TableID, nil, request.Fields.String, request.Filter)
			}
		}
	}

	// Sort the records now. TODO: This can be done more effectively in the database query.
	sortRecords(records, request.Sort)

	// Page after sorting: skip offset records, then enforce the maximum
	if request.Offset > 0 {
		records = records[min(int(request.Offset), len(records)):]
	}
	if request.Max > 0 && len(records) > int(request.Max) {
		records = records[:request.Max]
	}

	responseValues, result := fillResponseValues(moduleName, profileId, table, records, request)
	response := SearchForRecordsResponse{
		SearchForRecordsResult: result,
		Values:                 responseValues,
	}
	logging.Info(moduleName, "Found", aurora.Cyan(len(records)), "records in table", aurora.Cyan(request.TableID), "for profile", aurora.Cyan(profileId), "with filter", aurora.Cyan(request.Filter))

	return StorageResponseBody{SearchForRecordsResponse: &response}
}

func getInputFields(moduleName string, request StorageRequestCommon, table *SakeTable, useDefault bool) (map[string]database.SakeField, Result) {
	if len(request.Values.RecordFields) > MaxSakeFieldsPerRecord {
		logging.Error(moduleName, "Too many fields in record:", aurora.Cyan(len(request.Values.RecordFields)))
		return nil, ResultFieldTypeInvalid
	}
	var fields map[string]database.SakeField
	if useDefault {
		fields = table.GetDefaultFields()
	}
	if fields == nil {
		fields = make(map[string]database.SakeField)
	}

	for _, field := range request.Values.RecordFields {
		if !validSakeName(field.Name) {
			logging.Error(moduleName, "Invalid field name", fmt.Sprintf("%.80q", field.Name))
			return nil, ResultFieldNotFound
		}
		value := field.Value.Value.Value
		fieldType, ok := tagToSakeType[field.Value.Value.XMLName.Local]
		if !ok {
			logging.Error(moduleName, "Invalid field type tag:", aurora.Cyan(field.Value.Value.XMLName.Local))
			return nil, ResultFieldTypeInvalid
		}
		// Mini-Land Mayhem's report table has a column of its own called tableid (which kind of record was reported).
		ownTableid := field.Name == "tableid" && request.TableID == "tblOffensiveMap"
		if field.Name == "ownerid" || field.Name == "recordid" || field.Name == "gameid" || (field.Name == "tableid" && !ownTableid) {
			logging.Error(moduleName, "Attempt to set reserved field:", aurora.Cyan(field.Name))
			return nil, ResultNoPermission
		}
		sakeField := database.SakeField{
			Type:  fieldType,
			Value: value,
		}
		if result := table.CheckValidField(field.Name, sakeField); result != ResultSuccess {
			logging.Error(moduleName, "Invalid value for field", aurora.Cyan(field.Name), "of length", len(value))
			return nil, result
		}
		var result Result
		sakeField.Value, result = table.FilterFieldFromClient(field.Name, value)
		if result != ResultSuccess {
			logging.Error(moduleName, "Failed to filter from client value for field", aurora.Cyan(field.Name), ":", aurora.Cyan(result))
			return nil, result
		}
		fields[field.Name] = sakeField
	}
	return fields, ResultSuccess
}

func fillResponseValues(moduleName string, profileId uint32, table *SakeTable, records []database.SakeRecord, request StorageRequestCommon) (ArrayOfArrayOfRecordValue, Result) {
	var response ArrayOfArrayOfRecordValue
	var myRatings map[int32]int16
	if slices.Contains(request.Fields.String, "my_rating") && len(records) > 0 {
		ids := make([]int32, len(records))
		for i, r := range records {
			ids[i] = r.RecordId
		}
		var err error
		if myRatings, err = db.GetSakeRatings(int(request.GameID), database.SakeRatingTable(int(request.GameID), request.TableID), int32(profileId), ids); err != nil {
			logging.Error(moduleName, "Failed to look up my_rating:", err)
		}
	}
	for _, record := range records {
		if len(response.ArrayOfRecordValue) >= maxReturnedRecords {
			break
		}
		valueArray := ArrayOfRecordValue{}
		for _, field := range request.Fields.String {
			if field == "my_rating" && myRatings != nil {
				valueArray.RecordValues = append(valueArray.RecordValues, RecordValue{Value: CommonValue{
					XMLName: xml.Name{Local: "byteValue"},
					Value:   strconv.Itoa(int(myRatings[record.RecordId])),
				}})
				continue
			}
			if field == "ownerid" {
				valueArray.RecordValues = append(valueArray.RecordValues, RecordValue{Value: CommonValue{
					XMLName: xml.Name{Local: "intValue"},
					Value:   strconv.FormatInt(int64(int32(record.OwnerId)), 10),
				}})
				continue
			}
			if field == "recordid" {
				valueArray.RecordValues = append(valueArray.RecordValues, RecordValue{Value: CommonValue{
					XMLName: xml.Name{Local: "intValue"},
					Value:   strconv.FormatInt(int64(int32(record.RecordId)), 10),
				}})
				continue
			}

			var fieldValue *database.SakeField
			for name, value := range record.Fields {
				if name == field {
					fieldValue = &value
					break
				}
			}
			if fieldValue == nil && table != nil {
				if t, ok := table.MissingFieldTypes[field]; ok {
					fieldValue = &database.SakeField{Type: t, Value: zeroSakeValue(t)}
				}
			}
			if fieldValue == nil {
				logging.Warn(moduleName, "Field", aurora.Cyan(field), "not found in record", aurora.Cyan(record.RecordId))
				valueArray = ArrayOfRecordValue{}
				break
			}

			var result Result
			fieldValue.Value, result = table.FilterFieldFromDatabase(field, fieldValue.Value, record.OwnerId == int32(profileId))
			if result != ResultSuccess {
				logging.Error(moduleName, "Skipping record", record.RecordId, "as field", aurora.Cyan(field), "failed to filter:", aurora.Cyan(result))
				valueArray = ArrayOfRecordValue{}
				break
			}
			value := fillValue(fieldValue.Type, fieldValue.Value)
			valueArray.RecordValues = append(valueArray.RecordValues, RecordValue{Value: value})
		}
		if len(valueArray.RecordValues) == 0 {
			continue
		}
		response.ArrayOfRecordValue = append(response.ArrayOfRecordValue, valueArray)
	}
	return response, ResultSuccess
}

func zeroSakeValue(t database.SakeFieldType) string {
	switch t {
	case database.SakeFieldTypeAsciiString, database.SakeFieldTypeUnicodeString, database.SakeFieldTypeBinaryData:
		return ""
	case database.SakeFieldTypeBoolean:
		return "false"
	case database.SakeFieldTypeDateAndTime:
		return "2000-01-01T00:00:00.000"
	}
	return "0"
}

func fillValue(valueType database.SakeFieldType, value string) CommonValue {
	return CommonValue{
		XMLName: xml.Name{Local: sakeTypeToTag[valueType]},
		Value:   value,
	}
}

func (body *StorageResponseBody) setResultTag(xmlName string, result Result) {
	switch xmlName {
	case SakeNamespace + "/CreateRecord":
		body.CreateRecordResponse = &CreateRecordResponse{
			CreateRecordResult: result,
		}
	case SakeNamespace + "/UpdateRecord":
		body.UpdateRecordResponse = &UpdateRecordResponse{
			UpdateRecordResult: result,
		}
	case SakeNamespace + "/GetMyRecords":
		body.GetMyRecordsResponse = &GetMyRecordsResponse{
			GetMyRecordsResult: result,
		}
	case SakeNamespace + "/SearchForRecords":
		body.SearchForRecordsResponse = &SearchForRecordsResponse{
			SearchForRecordsResult: result,
		}
	case SakeNamespace + "/DeleteRecord":
		body.DeleteRecordResponse = &DeleteRecordResponse{DeleteRecordResult: result}
	case SakeNamespace + "/GetSpecificRecords":
		body.GetSpecificRecordsResponse = &GetSpecificRecordsResponse{GetSpecificRecordsResult: result}
	case SakeNamespace + "/GetRandomRecords":
		body.GetRandomRecordsResponse = &GetRandomRecordsResponse{GetRandomRecordsResult: result}
	case SakeNamespace + "/GetRecordCount":
		body.GetRecordCountResponse = &GetRecordCountResponse{GetRecordCountResult: result}
	case SakeNamespace + "/GetRecordLimit":
		body.GetRecordLimitResponse = &GetRecordLimitResponse{GetRecordLimitResult: result}
	case SakeNamespace + "/RateRecord":
		body.RateRecordResponse = &RateRecordResponse{RateRecordResult: result}
	}
}
