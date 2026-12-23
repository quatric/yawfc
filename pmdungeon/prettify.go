package pmdungeon

// A port of prettifier/prettify.py. Strings are handled as code points, like Python str.

import (
	"strconv"
	"strings"
	"unicode"
)

func fullen(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 0x20 {
			return 0x3000
		}
		if r >= 0x21 && r < 0x7F {
			return r + 0xFEE0
		}
		return r
	}, s)
}

func halfen(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 0x3000 {
			return 0x20
		}
		if r >= 0x21+0xFEE0 && r < 0x7F+0xFEE0 {
			return r - 0xFEE0
		}
		return r
	}, s)
}

// pyIsSpace is str.isspace() for one character, which str.split() splits on.
func pyIsSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1C && r <= 0x1F)
}

func pyIsLower(r rune) bool {
	return unicode.IsLower(r) || unicode.Is(unicode.Other_Lowercase, r)
}

// pyCapitalize is str.capitalize(): first character title-cased, the rest lower-cased.
func pyCapitalize(s string) string {
	rs := []rune(s)
	if len(rs) == 0 {
		return s
	}
	return string(unicode.ToTitle(rs[0])) + strings.ToLower(string(rs[1:]))
}

func ljust(s string, n int, pad string) string {
	if l := pyLen(s); l < n {
		return s + strings.Repeat(pad, n-l)
	}
	return s
}

func translate(istring string, lang int64) string {
	if lang == 0 {
		return istring
	}
	size := pyLen(istring)
	rs := []rune(strings.ReplaceAll(halfen(istring), "「", "　"))
	const N = 18
	cut := min(N, len(rs))
	istring = string(rs[:cut]) + "| " + string(rs[cut:])
	var replace []string
	needcap, lastflag := 1, 0
	for _, x := range strings.FieldsFunc(istring, pyIsSpace) {
		if x == "|" {
			if lastflag == 1 {
				needcap = 1
			}
			replace = append(replace, x)
			continue
		}
		if strings.IndexFunc(x, pyIsLower) >= 0 {
			needcap, lastflag = 2, 0
		}
		if x == "I" || x == "POKひMON" {
			needcap, lastflag = 1, 0
		}
		if needcap == 0 {
			replace = append(replace, strings.ToLower(x))
			lastflag = 0
		}
		if needcap == 1 {
			replace = append(replace, pyCapitalize(x))
			lastflag, needcap = 0, 0
		}
		if needcap == 2 {
			replace = append(replace, x)
			lastflag, needcap = 0, 0
		}
		if strings.ContainsAny(x, ".!?") {
			needcap, lastflag = 1, 1
		}
	}
	istring = ""
	for _, x := range replace {
		istring += x + " "
	}
	final := ""
	for _, x := range strings.Split(fullen(istring), "｜　") {
		x = strings.NewReplacer("　．", "．", "　！", "！", "　？", "？").Replace(x)
		for range 3 {
			x = strings.ReplaceAll(x, "  ", " ")
		}
		final += ljust(x, 18, "　")
	}
	frs := []rune(strings.ReplaceAll(final, "　", "「"))
	return string(frs[:min(size, len(frs))])
}

var prettyTable = strings.NewReplacer(
	"ぁ", "Å", "あ", "À", "ぃ", "å", "い", "È", "ぅ", "Ç", "う", "Ì", "ぇ", "ç", "え", "Ò",
	"ぉ", "ž", "お", "Ù", "か", "Á", "が", "", "き", "É", "ぎ", "", "く", "Í", "ぐ", "",
	"け", "Ó", "げ", "", "こ", "Ú", "ご", " Treasure ", "さ", "Â", "ざ", "", "し", "Ê",
	"じ", "", "す", "Î", "ず", "", "せ", "Ô", "ぜ", "", "そ", "Û", "ぞ", "", "た", "Ä",
	"だ", "", "ち", "Ë", "ぢ", "", "っ", "ÿ", "つ", "Ï", "づ", "", "て", "Ö", "で", "",
	"と", "Ü", "ど", "", "な", "à", "に", "è", "ぬ", "ì", "ね", "ò", "の", "ù", "は", "á",
	"ば", "", "ぱ", "", "ひ", "é", "び", "", "ぴ", "", "ふ", "í", "ぶ", "", "ぷ", "",
	"へ", "ó", "べ", "", "ぺ", "", "ほ", "ú", "ぼ", "", "ぽ", "", "ま", "â", "み", "ê",
	"む", "î", "め", "ô", "も", "û", "ゃ", "Ç", "や", "Æ", "ゅ", "ø", "ゆ", "æ", "ょ", "Ÿ",
	"よ", "Œ", "ら", "ä", "り", "ë", "る", "ï", "れ", "ö", "ろ", "ü", "ゎ", "ž", "わ", "Ñ",
	"を", "ñ", "ん", "œ", "ァ", "", "ア", "", "ィ", "", "イ", "", "ゥ", "", "ウ", "", "ェ", "",
	"エ", "", "ォ", "", "オ", "", "カ", "", "ガ", "", "キ", "", "ギ", "", "ク", "", "ケ", "",
	"ゲ", "", "コ", "", "ゴ", "", "サ", "", "ザ", "", "シ", "", "ジ", "", "ス", "", "ズ", "",
	"セ", "", "ゼ", "", "ソ", "", "ゾ", "", "タ", "", "ダ", "", "チ", "", "ヂ", "", "ツ", "",
	"ヅ", "", "デ", "", "ト", "", "ド", "", "ナ", "", "ニ", "", "ヌ", "", "ネ", "", "ノ", "",
	"ハ", "", "バ", "ß", "パ", "", "ヒ", "", "ビ", "", "ピ", "", "フ", "", "ブ", "", "プ", "",
	"ヘ", "", "ベ", "", "ペ", "", "ホ", "", "ボ", "", "ポ", "", "マ", "", "ミ", "", "ム", "",
	"メ", "", "モ", "¡", "ャ", "¿", "ヤ", "", "ュ", "", "ユ", "", "ョ", "", "ヨ", "", "ラ", "",
	"リ", "", "ル", "", "レ", "", "ロ", "", "ヮ", "", "ワ", "", "ヲ", "", "ン", "", "ヴ", "",
	"ヵ", "",
)

func makePretty(istring string, lang int64) string {
	if lang == 0 {
		return istring
	}
	if rs := []rune(istring); len(rs) > 18 {
		istring = string(rs[:18]) + "\n" + string(rs[18:])
	}
	return prettyTable.Replace(halfen(strings.ReplaceAll(istring, "「", "　")))
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// padLeftZero is f"{n:0{w}d}".
func padLeftZero(n int64, w int) string {
	s, sign := itoa(n), ""
	if n < 0 {
		s, sign = s[1:], "-"
	}
	return sign + strings.Repeat("0", max(0, w-len(sign)-len(s))) + s
}

// pyStr is str(v) for column values.
func pyStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	case int64:
		return itoa(x)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case []byte:
		return "b'" + string(x) + "'"
	}
	return ""
}
