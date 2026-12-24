package database

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
)

const (
	mlmPreviewCols = 32
	mlmPreviewRows = 24
	mlmTilesOffset = 0x1d0 // 464
	mlmLevelSize   = 2000
)

// MlmLevelPreview draws the terrain of a Mini-Land Mayhem level (its 2000-byte map_data, base64) as
// 24 rows of 32 characters, one per tile: '0' empty, '1' a plain tile, '2' tile kind 1, and so on.
// It returns "" for anything that is not a level.
//
// Layout (reverse engineered from the game's own 95 levels and 15 player levels): from +0x1d0 comes a list of
// u16 entries in ascending cell order. The low 10 bits are the cell (row*32 + column, a 32x24 grid) and the top
// four bits are the tile kind. The list ends at the first entry that does not ascend or is zero; what follows
// it (objects such as enemies and Mini-Marios) is not decoded, so previews show terrain only.
func MlmLevelPreview(mapDataB64 string) string {
	blob, err := base64.StdEncoding.DecodeString(mapDataB64)
	if err != nil || len(blob) < mlmTilesOffset+2 {
		return ""
	}

	grid := make([]byte, mlmPreviewCols*mlmPreviewRows)
	for i := range grid {
		grid[i] = '0'
	}
	last, tiles := -1, 0
	for off := mlmTilesOffset; off+2 <= len(blob); off += 2 {
		v := binary.LittleEndian.Uint16(blob[off:])
		cell := int(v & 0x3ff)
		if v == 0 || cell <= last || cell >= len(grid) {
			break
		}
		grid[cell] = '1' + byte(v>>12)
		last = cell
		tiles++
	}
	if tiles == 0 {
		return ""
	}
	return string(grid)
}

const (
	mvdkCols       = 32
	mvdkRows       = 48
	mvdkDir        = "mvdk-files"
	mvdkTilesStart = 0x38
)

// mlmLevelData decodes a Mini-Land Mayhem level's map_data, or returns nil if it is not a whole level.
func mlmLevelData(mapDataB64 string) []byte {
	blob, err := base64.StdEncoding.DecodeString(mapDataB64)
	if err != nil || len(blob) != mlmLevelSize {
		return nil
	}
	return blob
}

// MvdkFileLevelPreview draws a March of the Minis or Minis March Again! level from its file in mvdk-files (fileID is
// the record's mapid). It returns "" if there is no such file or it holds no tiles.
func MvdkFileLevelPreview(fileID string) string {
	return MvdkLevelPreview(readMvdkFile(fileID))
}

// readMvdkFile returns the stored level file named by a record's mapid, or nil if there is none.
func readMvdkFile(fileID string) []byte {
	if n, err := strconv.ParseUint(fileID, 10, 32); err != nil || strconv.FormatUint(n, 10) != fileID {
		return nil
	}
	blob, err := os.ReadFile(filepath.Join(mvdkDir, fileID))
	if err != nil {
		return nil
	}
	return blob
}

// MvdkLevelPreview draws the terrain of a March of the Minis / Minis March Again! level file as 48 rows of 32
// characters: '0' empty, '1' a tile. Reverse engineered from the 8 levels on the server: after a header ending at
// +0x38 come 4-byte records [u16 key][u8 type][u8 param]. The key's low 14 bits are a position, 64 per row with
// tiles on even columns, so column = (pos%64)/2 and row = pos/64. A record whose type ends in 1 is a terrain tile;
// the other types (enemies, Mini-Marios, items) are not drawn, and the file ends with a 0x2727 marker and a CRC.
func MvdkLevelPreview(blob []byte) string {
	if len(blob) < mvdkTilesStart+4 {
		return ""
	}
	grid := make([]byte, mvdkCols*mvdkRows)
	for i := range grid {
		grid[i] = '0'
	}
	tiles := 0
	for off := mvdkTilesStart; off+4 <= len(blob); off += 4 {
		pos := int(binary.LittleEndian.Uint16(blob[off:]) & 0x3fff)
		if blob[off+2]&0xf != 1 || pos&1 != 0 || pos/64 >= mvdkRows {
			continue
		}
		grid[pos/64*mvdkCols+pos%64/2] = '1'
		tiles++
	}
	if tiles == 0 {
		return ""
	}
	return string(grid)
}
