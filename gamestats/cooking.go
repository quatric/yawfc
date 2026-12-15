package gamestats

import (
	"encoding/binary"
	"sort"
	"time"
	"wwfc/database"
)

// Personal Trainer: Cooking (sekainodokods, CNV*). Found by reading the Japanese ROM (overlay 54 and ARM9):
//   - The game uploads (put.asp) category 1: score = today's date as YYYYMMDD, data = 314 bytes, one per dish.
//   - It reads the "Wi-Fi popular dish ranking" with get.asp category 2, mode 2, 10 rows. The reply must hold rows whose
//     pid is 1, 2 and 3 (the row's pid selects which of three lists it is); a missing or invalid row ends in the
//     "servers that cannot obtain ranking data" screen.
//   - Each row's data is a 634-byte record: three 16-bit words (year, month, day; month and day must not be 0), then
//     314 16-bit words listing the dishes by popularity. The game checks they are distinct and at most 314. Each is a
//     1-based index into the upload's 314 bytes: the game subtracts 1 and looks it up in its dish table (ARM9
//     0x2002130), and a 0 becomes 0xFFFF, which matches a table entry for an excluded dish. A 0 inside the top five
//     hung the Top 5 screen, so every value is 1 to 314.
const (
	cookingDishRankingCategory = 2
	cookingUploadCategory      = 1
	cookingDishes              = 314
	cookingBlobSize            = 6 + 2*cookingDishes
	cookingLists               = 3
)

// cookingRankingOrder lists the dish indexes (0 to 313, the position of the dish's byte in the upload), most popular first (the number of players whose upload has the dish's
// byte set), ties in index order.
func cookingRankingOrder(uploads [][]byte) []uint16 {
	var count [cookingDishes]int
	for _, u := range uploads {
		for i := 0; i < cookingDishes && i < len(u); i++ {
			if u[i] != 0 {
				count[i]++
			}
		}
	}
	order := make([]uint16, cookingDishes)
	for i := range order {
		order[i] = uint16(i)
	}
	sort.SliceStable(order, func(a, b int) bool { return count[order[a]] > count[order[b]] })
	return order
}

func cookingRankingBlob(order []uint16, now time.Time) []byte {
	b := make([]byte, 0, cookingBlobSize)
	b = binary.LittleEndian.AppendUint16(b, uint16(now.Year()))
	b = binary.LittleEndian.AppendUint16(b, uint16(now.Month()))
	b = binary.LittleEndian.AppendUint16(b, uint16(now.Day()))
	for _, d := range order {
		b = binary.LittleEndian.AppendUint16(b, d+1)
	}
	return b
}

// cookingRankingRows is the reply to the dish ranking request: the same ranking in each of the three lists.
func cookingRankingRows(region uint32) ([]database.RankingRow, error) {
	_, rows, err := db.GetRanking("sekainodokods", database.RankingQuery{Region: 0xFFFFFFFF, Category: cookingUploadCategory, Mode: 1, Limit: 1 << 20})
	if err != nil {
		return nil, err
	}
	uploads := make([][]byte, len(rows))
	for i, r := range rows {
		uploads[i] = r.Data
	}
	blob := cookingRankingBlob(cookingRankingOrder(uploads), time.Now().UTC())
	out := make([]database.RankingRow, cookingLists)
	for i := range out {
		out[i] = database.RankingRow{Order: uint32(i + 1), Pid: uint32(i + 1), Region: region, Data: blob}
	}
	return out, nil
}
