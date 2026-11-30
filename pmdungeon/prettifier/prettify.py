def fullen(s):
    HALF2FULL = dict((i, i + 0xFEE0) for i in range(0x21, 0x7F))
    HALF2FULL[0x20] = 0x3000
    """
     Convert all ASCII characters to the full-width counterpart.
     """
    return str(s).translate(HALF2FULL)


def halfen(s):
    FULL2HALF = dict((i + 0xFEE0, i) for i in range(0x21, 0x7F))
    FULL2HALF[0x3000] = 0x20
    """
     Convert full-width characters to ASCII counterpart
     """
    return str(s).translate(FULL2HALF)


def translate(istring, lang):
    if lang == 0:
        return istring
    size = len(istring)
    istring = halfen(istring).replace("「", "　")
    N = 18
    istring = istring[:N] + "| " + istring[N:]
    vocab = istring.split()
    replace = []
    needcap = 1
    lastflag = 0
    for x in vocab:
        if x == "|":
            if lastflag == 1:
                needcap = 1
            replace.append(x)
            continue
        if any(filter(str.islower, x)):
            needcap = 2
            lastflag = 0
        if x == "I" or x == "POKひMON":
            needcap = 1
            lastflag = 0
        if needcap == 0:
            replace.append(x.lower())
            lastflag = 0
        if needcap == 1:
            replace.append(x.capitalize())
            lastflag = 0
            needcap = 0
        if needcap == 2:
            replace.append(x)
            lastflag = 0
            needcap = 0
        if "." in x or "!" in x or "?" in x:
            needcap = 1
            lastflag = 1
    istring = ""
    for x in replace:
        istring += x
        istring += " "
    istring = fullen(istring)
    istring = istring.split("｜　")
    final = ""
    for x in istring:
        final += (
            x.replace("　．", "．")
            .replace("　！", "！")
            .replace("　？", "？")
            .replace("  ", " ")
            .replace("  ", " ")
            .replace("  ", " ")
        ).ljust(18, "　")
    final = final.replace("　","「")
    final = final[0:size]
    return final


def make_pretty(istring, lang):
    if lang == 0:
        return istring
    N=18
    if len(istring)>N:
        istring=istring[0:N]+"\n"+istring[N:]
    istring = istring.replace("「", "　")
    istring = halfen(istring)
    # Create a translation table using str.maketrans
    translation_table = str.maketrans({
    "ぁ": "Å", "あ": "À", "ぃ": "å", "い": "È", "ぅ": "Ç", "う": "Ì", "ぇ": "ç", "え": "Ò",
    "ぉ": "ž", "お": "Ù", "か": "Á", "が": "", "き": "É", "ぎ": "", "く": "Í", "ぐ": "", 
    "け": "Ó", "げ": "", "こ": "Ú", "ご": " Treasure ", "さ": "Â", "ざ": "", "し": "Ê", 
    "じ": "", "す": "Î", "ず": "", "せ": "Ô", "ぜ": "", "そ": "Û", "ぞ": "", "た": "Ä", 
    "だ": "", "ち": "Ë", "ぢ": "", "っ": "ÿ", "つ": "Ï", "づ": "", "て": "Ö", "で": "", 
    "と": "Ü", "ど": "", "な": "à", "に": "è", "ぬ": "ì", "ね": "ò", "の": "ù", "は": "á", 
    "ば": "", "ぱ": "", "ひ": "é", "び": "", "ぴ": "", "ふ": "í", "ぶ": "", "ぷ": "", 
    "へ": "ó", "べ": "", "ぺ": "", "ほ": "ú", "ぼ": "", "ぽ": "", "ま": "â", "み": "ê", 
    "む": "î", "め": "ô", "も": "û", "ゃ": "Ç", "や": "Æ", "ゅ": "ø", "ゆ": "æ", "ょ": "Ÿ", 
    "よ": "Œ", "ら": "ä", "り": "ë", "る": "ï", "れ": "ö", "ろ": "ü", "ゎ": "ž", "わ": "Ñ", 
    "を": "ñ", "ん": "œ", "ァ": "", "ア": "", "ィ": "", "イ": "", "ゥ": "", "ウ": "", "ェ": "", 
    "エ": "", "ォ": "", "オ": "", "カ": "", "ガ": "", "キ": "", "ギ": "", "ク": "", "ケ": "", 
    "ゲ": "", "コ": "", "ゴ": "", "サ": "", "ザ": "", "シ": "", "ジ": "", "ス": "", "ズ": "", 
    "セ": "", "ゼ": "", "ソ": "", "ゾ": "", "タ": "", "ダ": "", "チ": "", "ヂ": "", "ツ": "", 
    "ヅ": "", "デ": "", "ト": "", "ド": "", "ナ": "", "ニ": "", "ヌ": "", "ネ": "", "ノ": "", 
    "ハ": "", "バ": "ß", "パ": "", "ヒ": "", "ビ": "", "ピ": "", "フ": "", "ブ": "", "プ": "", 
    "ヘ": "", "ベ": "", "ペ": "", "ホ": "", "ボ": "", "ポ": "", "マ": "", "ミ": "", "ム": "", 
    "メ": "", "モ": "¡", "ャ": "¿", "ヤ": "", "ュ": "", "ユ": "", "ョ": "", "ヨ": "", "ラ": "", 
    "リ": "", "ル": "", "レ": "", "ロ": "", "ヮ": "", "ワ": "", "ヲ": "", "ン": "", "ヴ": "", 
    "ヵ": ""
    })
    # Apply the translation to the string using translate()
    istring = istring.translate(translation_table)
    return istring
