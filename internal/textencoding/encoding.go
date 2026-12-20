package textencoding

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	textunicode "golang.org/x/text/encoding/unicode"
)

type textCodec struct {
	encoding encoding.Encoding
	bom      []byte
}

var textCodecs = map[string]textCodec{
	"utf-8":        {},
	"utf-8-bom":    {bom: []byte{0xef, 0xbb, 0xbf}},
	"utf-16le":     {encoding: textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM)},
	"utf-16be":     {encoding: textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM)},
	"utf-16le-bom": {encoding: textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM), bom: []byte{0xff, 0xfe}},
	"utf-16be-bom": {encoding: textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM), bom: []byte{0xfe, 0xff}},
	"big5":         {encoding: traditionalchinese.Big5},
	"gb18030":      {encoding: simplifiedchinese.GB18030},
	"gbk":          {encoding: simplifiedchinese.GBK},
	"shift_jis":    {encoding: japanese.ShiftJIS},
	"euc-jp":       {encoding: japanese.EUCJP},
	"iso-2022-jp":  {encoding: japanese.ISO2022JP},
	"euc-kr":       {encoding: korean.EUCKR},
	"windows-1252": {encoding: charmap.Windows1252},
	"windows-1251": {encoding: charmap.Windows1251},
	"iso-8859-1":   {encoding: charmap.ISO8859_1},
}

// Decoded holds UTF-8 Markdown and the encoding used to read it.
type Decoded struct {
	Markdown string `json:"markdown"`
	Encoding string `json:"encoding"`
}

// Decode reads the specified encoding, or detects it when name is empty or auto.
func Decode(raw []byte, name string) (Decoded, error) {
	if name != "" && name != "auto" {
		text, err := decodeWithCodec(raw, name)
		return Decoded{text, name}, err
	}
	for _, name := range []string{"utf-8-bom", "utf-16le-bom", "utf-16be-bom"} {
		if bytes.HasPrefix(raw, textCodecs[name].bom) {
			return Decode(raw, name)
		}
	}
	if utf8.Valid(raw) && !bytes.ContainsRune(raw, 0) && !bytes.ContainsRune(raw, '\x1b') {
		return Decode(raw, "utf-8")
	}
	// A regular alternating NUL pattern distinguishes BOM-less UTF-16
	// from UTF-8 text that happens to contain an isolated NUL.
	if len(raw) >= 4 && len(raw)%2 == 0 {
		var even, odd int
		for i := 0; i < len(raw); i += 2 {
			if raw[i] == 0 {
				even++
			}
			if raw[i+1] == 0 {
				odd++
			}
		}
		if odd*4 > len(raw) && even*8 < len(raw) {
			return Decode(raw, "utf-16le")
		}
		if even*4 > len(raw) && odd*8 < len(raw) {
			return Decode(raw, "utf-16be")
		}
	}
	guesses, _ := chardet.NewTextDetector().DetectAll(raw)
	best := Decoded{}
	bestScore := -1
	for _, guess := range guesses {
		name := strings.ToLower(guess.Charset)
		switch name {
		case "gb-18030":
			name = "gb18030"
		case "iso-8859-1":
			name = "windows-1252"
		}
		if text, err := decodeWithCodec(raw, name); err == nil && !strings.ContainsRune(text, 0) {
			score := guess.Confidence + scriptEvidence(text, guess.Language)
			if score > bestScore {
				bestScore = score
				best = Decoded{text, name}
			}
		}
	}
	if bestScore >= 0 {
		return best, nil
	}
	return Decoded{}, errors.New("could not detect the encoding; select one explicitly")
}

// The detector gives short East Asian samples low confidence even when a
// decoder yields coherent text. Use script evidence to break those ties.
func scriptEvidence(text, language string) int {
	if language != "zh" && language != "ja" && language != "ko" {
		return 0
	}
	const commonChinese = "的一是不了在人有我他這这個个們们中來来上大為为和國国地到說说時时會会可也你對对生能而子那得於于著着下自之年過过去發发後后作裡里用道行所然家種种事成方多經经麼么前實实同面學学法看使動动等從从定分進进好現现去就加沒没想主本比情力意理量使樣样關关已合向明因部名又才要制度電电竞文檔档文件測测试编码編碼儲储讀读寫写開始开始完成繁體简体中文"
	var total, han, kana, hangul, common int
	for _, char := range text {
		if char > 127 && unicode.IsLetter(char) {
			total++
		}
		switch {
		case unicode.Is(unicode.Han, char):
			han++
			if strings.ContainsRune(commonChinese, char) {
				common++
			}
		case unicode.Is(unicode.Hiragana, char), unicode.Is(unicode.Katakana, char):
			kana++
		case unicode.Is(unicode.Hangul, char):
			hangul++
		}
	}
	if total < 3 {
		return 0
	}
	switch language {
	case "zh":
		if han*5 >= total*4 && common >= 2 {
			return 40 + 25*common/han
		}
	case "ja":
		if (han+kana)*5 >= total*4 && kana >= 2 {
			return 55
		}
	case "ko":
		if hangul*5 >= total*4 {
			return 55
		}
	}
	return 0
}

func decodeWithCodec(raw []byte, name string) (string, error) {
	codec, ok := textCodecs[name]
	if !ok {
		return "", fmt.Errorf("unsupported encoding %q", name)
	}
	var bom []byte
	switch {
	case strings.HasPrefix(name, "utf-8"):
		bom = textCodecs["utf-8-bom"].bom
	case strings.HasPrefix(name, "utf-16le"):
		bom = textCodecs["utf-16le-bom"].bom
	case strings.HasPrefix(name, "utf-16be"):
		bom = textCodecs["utf-16be-bom"].bom
	}
	if len(bom) > 0 {
		raw = bytes.TrimPrefix(raw, bom)
	}
	if codec.encoding == nil {
		if !utf8.Valid(raw) {
			return "", fmt.Errorf("invalid %s text", name)
		}
		return string(raw), nil
	}
	text, err := codec.encoding.NewDecoder().Bytes(raw)
	if err != nil {
		return "", err
	}
	if bytes.ContainsRune(text, utf8.RuneError) {
		encoded, err := codec.encoding.NewEncoder().Bytes(text)
		if err != nil || !bytes.Equal(raw, encoded) {
			return "", fmt.Errorf("invalid %s text", name)
		}
	}
	return string(text), nil
}

// Encode converts UTF-8 text to the requested encoding without replacing characters.
func Encode(text, name string) ([]byte, error) {
	codec, ok := textCodecs[name]
	if !ok {
		return nil, fmt.Errorf("unsupported encoding %q", name)
	}
	data := []byte(text)
	if codec.encoding != nil {
		var err error
		data, err = codec.encoding.NewEncoder().Bytes(data)
		if err != nil {
			return nil, fmt.Errorf("some characters cannot be written in %s; choose another encoding", name)
		}
	}
	if len(codec.bom) == 0 {
		return data, nil
	}
	return append(bytes.Clone(codec.bom), data...), nil
}
