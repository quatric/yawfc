package database

import (
	"encoding/base64"
	"encoding/binary"
)

const (
	mlmPreviewCols = 32
	mlmPreviewRows = 24
	mlmTilesOffset = 0x1d0 // 464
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
