package database

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/filter"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

const (
	SakeFieldTypeByte          = 0
	SakeFieldTypeShort         = 1
	SakeFieldTypeInt           = 2
	SakeFieldTypeFloat         = 3
	SakeFieldTypeAsciiString   = 4
	SakeFieldTypeUnicodeString = 5
	SakeFieldTypeBoolean       = 6
	SakeFieldTypeDateAndTime   = 7
	SakeFieldTypeBinaryData    = 8
	SakeFieldTypeInt64         = 9
)

type SakeFieldType int

type SakeField struct {
	Type  SakeFieldType `json:"type"`
	Value string        `json:"value"`
}

type SakeRecord struct {
	GameId   int
	OwnerId  int32
	TableId  string
	RecordId int32
	Fields   map[string]SakeField
}

const (
	maxSakeRowsRead  = 20000
	sakeQueryTimeout = 15 * time.Second
)

const (
	getSakeRecordsQuery = `
		SELECT owner_id, record_id, fields 
		FROM sake_records 
		WHERE game_id = $1 
		  AND table_id = $2 
		  AND (cardinality($4::integer[]) = 0 OR record_id = ANY($4::integer[])) 
		  AND (cardinality($3::integer[]) = 0 OR owner_id = ANY($3::integer[]))`

	updateSakeRecordQuery = `
        UPDATE sake_records 
        SET 
            fields = CASE WHEN owner_id = $4 THEN fields || $5 ELSE fields END, 
            update_time = CASE WHEN owner_id = $4 THEN CURRENT_TIMESTAMP ELSE update_time END 
        WHERE game_id = $1 
          AND table_id = $2 
          AND record_id = $3 
        RETURNING owner_id`

	insertSakeRecordQuery = `
		INSERT INTO sake_records (game_id, table_id, owner_id, fields) 
		VALUES ($1, $2, $3, $4)
		RETURNING record_id`

	// insertSakeContentQuery is for player-made levels and songs, whose IDs players see.
	insertSakeContentQuery = `
		INSERT INTO sake_records (game_id, table_id, record_id, owner_id, fields)
		VALUES ($1, $2, nextval('public.sake_content_id_seq'), $3, $4)
		RETURNING record_id`

	deleteSakeRecordQuery = `
		DELETE FROM sake_records 
		WHERE game_id = $1 
		  AND table_id = $2 
		  AND record_id = $3 
		  AND owner_id = $4`

	isProfileBannedQuery = `
		SELECT COALESCE(has_ban, false) AND (ban_expires IS NULL OR ban_expires > $2)
		FROM users
		WHERE profile_id = $1`

	checkMaxSakeRecordsQuery = `
		SELECT COUNT(*) 
		FROM sake_records 
		WHERE owner_id = $1`
)

// Virtual tables GameSpy served as server-side views, keyed "<game id>/<table>"; here each is a subquery
// over sake_records with the same columns, so the normal filter, sort and paging code applies unchanged.
// $1 = game id, $2 = the virtual table name.
// shortcut: approval_flag defaults to 1 (approved) because there is no moderation queue yet.
var sakeVirtualTables = map[string]string{
	// Mini-Land Mayhem (playgroundds)
	"2999/tblJoinMapPlayerInfo": `
		SELECT m.game_id, $2::varchar AS table_id, m.record_id, m.owner_id,
			'{"approval_flag": {"type": 2, "value": "1"}, "num_contestwins": {"type": 2, "value": "0"},
			  "num_ratings": {"type": 2, "value": "0"}, "average_rating": {"type": 3, "value": "0"}}'::jsonb
			|| COALESCE(p.fields, '{}'::jsonb)
			|| jsonb_strip_nulls(jsonb_build_object('author_name', p.fields->'player_name'))
			|| m.fields
			|| jsonb_strip_nulls(jsonb_build_object('approval_flag', a.fields->'approval_flag')) AS fields
		FROM sake_records m
		LEFT JOIN sake_records p ON p.game_id = m.game_id AND p.table_id = 'tblPlayerInfo' AND p.owner_id = m.owner_id
		LEFT JOIN sake_records a ON a.game_id = m.game_id AND a.table_id = 'tblApproval'
			AND a.record_id::text = m.fields->'approval_recordid'->>'value'
		WHERE m.game_id = $1 AND m.table_id = 'tblMapInfo'`,

	"2999/tblJoinPlayerFavorites": `
		SELECT p.game_id, $2::varchar AS table_id, p.record_id, p.owner_id,
			'{"num_contestwins": {"type": 2, "value": "0"}}'::jsonb || p.fields
			|| jsonb_build_object('num_fans', jsonb_build_object('type', 2, 'value', (
				SELECT COUNT(*) FROM sake_records f
				WHERE f.game_id = p.game_id AND f.table_id = 'tblFavorites'
				  AND f.fields->'favoriteid'->>'value' = p.owner_id::text)::text)) AS fields
		FROM sake_records p
		WHERE p.game_id = $1 AND p.table_id = 'tblPlayerInfo'`,

	// shortcut: download counts are not tracked yet, so *_downloads are 0 and lifetime_* equal cum_*.
	"2999/tblJoinPlayerAllStats": `
		SELECT p.game_id, $2::varchar AS table_id, p.record_id, p.owner_id,
			'{"num_contestwins": {"type": 2, "value": "0"}}'::jsonb || p.fields || jsonb_build_object(
				'cum_num_ratings', jsonb_build_object('type', 2, 'value', s.n::text),
				'cum_average_rating', jsonb_build_object('type', 3, 'value', s.avg::text),
				'cum_downloads', jsonb_build_object('type', 2, 'value', '0'),
				'lifetime_num_ratings', jsonb_build_object('type', 2, 'value', s.n::text),
				'lifetime_average_rating', jsonb_build_object('type', 3, 'value', s.avg::text),
				'lifetime_downloads', jsonb_build_object('type', 2, 'value', '0')) AS fields
		FROM sake_records p
		CROSS JOIN LATERAL (
			SELECT COALESCE(SUM(r.n), 0)::bigint AS n,
				ROUND(COALESCE(SUM(r.n * r.avg) / NULLIF(SUM(r.n), 0), 0), 4)::float8 AS avg
			FROM (
				SELECT CASE WHEN m.fields->'num_ratings'->>'value' ~ '^[0-9]+$' THEN (m.fields->'num_ratings'->>'value')::numeric ELSE 0 END AS n,
					CASE WHEN m.fields->'average_rating'->>'value' ~ '^-?[0-9.]+$' THEN (m.fields->'average_rating'->>'value')::numeric ELSE 0 END AS avg
				FROM sake_records m
				WHERE m.game_id = p.game_id AND m.table_id = 'tblMapInfo' AND m.owner_id = p.owner_id
			) r
		) s
		WHERE p.game_id = $1 AND p.table_id = 'tblPlayerInfo'`,

	// The games ask tblMapInfo for approval_recordid and call a level "under review" (blocking further uploads) while
	// it is missing; GameSpy filled it in on approval. Levels here are approved at once, so it is the record's own id.
	"2999/tblMapInfo": approvedMapInfoView,
	"2448/tblMapInfo": approvedMapInfoView,

	// Minis March Again! (mvsdk25ds) lists other players' levels through tblApproval rows, which GameSpy
	// created on approval; the game never creates them. One row per level, same record id as the level.
	"2448/tblApproval": approvalView,
	// Mini-Land Mayhem asks tblApproval for the id in approval_recordid and calls the level under review if no row comes back.
	"2999/tblApproval": approvalView,

	// Jam with the Band (bandbrosEUds) searches songs through bbdx_search, a view of the uploaded bbdx_scores
	// rows; serialid is the record id. The game filters by a region bitmap in `country`, one byte per 8 regions:
	// every byte is U+00FF so all regions match.
	// shortcut: is_lyric and weekly_download are constant 0, because uploads carry no lyric flag and downloads are not counted.
	"2649/bbdx_search": bandBrosSearchView,
	"1443/bbdx_search": bandBrosSearchView,
}

const approvalView = `
		SELECT m.game_id, $2::varchar AS table_id, m.record_id, m.owner_id,
			'{"num_ratings": {"type": 2, "value": "0"}, "average_rating": {"type": 3, "value": "0"}}'::jsonb
			|| m.fields
			|| jsonb_build_object(
				'map_recordid', jsonb_build_object('type', 2, 'value', m.record_id::text),
				'approval_flag', jsonb_build_object('type', 2, 'value',
					CASE WHEN m.fields->'private'->>'value' IN ('1', 'true') THEN '0' ELSE '1' END)) AS fields
		FROM sake_records m
		WHERE m.game_id = $1 AND m.table_id = 'tblMapInfo'`

const approvedMapInfoView = `
			SELECT m.game_id, m.table_id, m.record_id, m.owner_id,
				jsonb_build_object('approval_recordid', jsonb_build_object('type', 2, 'value', m.record_id::text)) || m.fields AS fields
			FROM sake_records m
			WHERE m.game_id = $1 AND m.table_id = 'tblMapInfo'`

const bandBrosSearchView = `
		SELECT m.game_id, $2::varchar AS table_id, m.record_id, m.owner_id,
			'{"num_ratings": {"type": 2, "value": "0"}, "average_rating": {"type": 3, "value": "0"},
			  "is_lyric": {"type": 6, "value": "0"}, "weekly_download": {"type": 2, "value": "0"}}'::jsonb
			|| m.fields
			|| jsonb_build_object(
				'serialid', jsonb_build_object('type', 2, 'value', m.record_id::text),
				'country', jsonb_build_object('type', 4, 'value', repeat(chr(255), 32)),
				'filestore.create_time', jsonb_build_object('type', 7, 'value', to_char(m.create_time, 'YYYY-MM-DD"T"HH24:MI:SS.MS'))) AS fields
		FROM sake_records m
		WHERE m.game_id = $1 AND m.table_id = 'bbdx_scores'`

// Virtual tables whose record ids are those of a real table, so rating one rates that record.
var sakeRatesTable = map[string]string{
	"2999/tblJoinMapPlayerInfo": "tblMapInfo",
	"2448/tblApproval":          "tblMapInfo",
	"2999/tblApproval":          "tblMapInfo",
	"2649/bbdx_search":          "bbdx_scores",
	"1443/bbdx_search":          "bbdx_scores",
}

// SakeRatingTable is the table a RateRecord on tableId actually rates.
func SakeRatingTable(gameId int, tableId string) string {
	if t, ok := sakeRatesTable[strconv.Itoa(gameId)+"/"+tableId]; ok {
		return t
	}
	return tableId
}

var (
	ErrSakeNotOwned           = errors.New("record is not owned by the specified owner ID")
	ErrSakeFieldLimitExceeded = errors.New("record has too many fields")
)

var _ = common.MaybeUnused(deleteSakeRecordQuery)

func parseSakeFieldsFromJson(fieldsJson []byte) (map[string]SakeField, error) {
	var fields map[string]SakeField
	err := json.Unmarshal(fieldsJson, &fields)
	if err != nil {
		return nil, err
	}

	return fields, nil
}

func (c *Connection) GetSakeRecords(gameId int, ownerIds []int32, tableId string, recordIds []int32, fields []string, filterExpr string) ([]SakeRecord, error) {
	if fields == nil {
		fields = []string{}
	}
	common.MaybeUnused(fields)
	if ownerIds == nil {
		ownerIds = []int32{}
	}
	if recordIds == nil {
		recordIds = []int32{}
	}

	query := getSakeRecordsQuery
	if sub, ok := sakeVirtualTables[strconv.Itoa(gameId)+"/"+tableId]; ok {
		query = strings.Replace(query, "FROM sake_records", "FROM ("+sub+") sake_records", 1)
	}
	if filterExpr != "" {
		tree, err := filter.Parse(filterExpr)
		if err != nil {
			return nil, err
		}

		var filterQuery string
		err = c.pool.AcquireFunc(c.ctx, func(conn *pgxpool.Conn) error {
			filterQuery, err = createSqlFilter(conn.Conn().PgConn(), tree)
			return err
		})
		if err != nil {
			return nil, err
		}

		// This filter has been entirely rewritten by our filter code,
		// based on the expression supplied by the user. This should be safe!!!
		query += " AND (" + filterQuery + ")"
	}

	ctx, cancel := context.WithTimeout(c.ctx, sakeQueryTimeout)
	defer cancel()
	query += " LIMIT " + strconv.Itoa(maxSakeRowsRead)

	rows, err := c.pool.Query(ctx, query, gameId, tableId, ownerIds, recordIds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []SakeRecord
	for rows.Next() {
		record := SakeRecord{
			GameId:  gameId,
			TableId: tableId,
		}
		var fieldsJson []byte
		if err := rows.Scan(&record.OwnerId, &record.RecordId, &fieldsJson); err != nil {
			return nil, err
		}
		fields, err := parseSakeFieldsFromJson(fieldsJson)
		if err != nil {
			return nil, err
		}
		record.Fields = fields

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func (c *Connection) UpdateSakeRecord(record SakeRecord, ownerId int32) error {
	fieldsJson, err := json.Marshal(record.Fields)
	if err != nil {
		return err
	}
	var existingOwnerId int32
	err = c.pool.QueryRow(c.ctx, updateSakeRecordQuery, record.GameId, record.TableId, record.RecordId, ownerId, fieldsJson).Scan(&existingOwnerId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.CheckViolation {
			return ErrSakeFieldLimitExceeded
		}
		return err
	}
	if ownerId != 0 && existingOwnerId != ownerId {
		return ErrSakeNotOwned
	}

	return nil
}

func (c *Connection) InsertSakeRecord(record SakeRecord) (recordId int32, err error) {
	fieldsJson, err := json.Marshal(record.Fields)
	if err != nil {
		return 0, err
	}

	query := insertSakeRecordQuery
	// tblMapInfo holds Mario vs. Donkey Kong levels, bbdx_scores Jam with the Band songs.
	if record.TableId == "tblMapInfo" || record.TableId == "bbdx_scores" {
		query = insertSakeContentQuery
	}

	for i := 0; i < 10; i++ {
		err = c.pool.QueryRow(c.ctx, query, record.GameId, record.TableId, record.OwnerId, fieldsJson).Scan(&recordId)
		if err == nil {
			break
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) {
			break
		}
		if pgErr.Code != pgerrcode.UniqueViolation {
			break
		}
		// Retry if unique violation occurred: the next try takes another random or counted ID
	}
	return recordId, err
}

// IsProfileBanned reports whether the profile has a ban in force.
func (c *Connection) IsProfileBanned(profileId uint32) (bool, error) {
	var banned bool
	err := c.pool.QueryRow(c.ctx, isProfileBannedQuery, profileId, time.Now().UTC()).Scan(&banned)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return banned, err
}

func (c *Connection) IsMaxSakeRecordsReached(profileId uint32, maxRecords int) (bool, error) {
	var count int
	err := c.pool.QueryRow(c.ctx, checkMaxSakeRecordsQuery, profileId).Scan(&count)
	if err != nil {
		return false, err
	}
	return count >= maxRecords, nil
}
