package textencoding

import "testing"

func TestEncodingRoundTrip(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"utf-8-bom", "開始 → 完成\r\n"},
		{"utf-16le-bom", "繁體字和表情 🙂"},
		{"utf-16be", "日本語"},
		{"big5", "繁體中文的文件內容，測試編碼和重新讀取。"},
		{"gb18030", "这是需要保存的简体中文文档。"},
		{"shift_jis", "このファイルの内容を日本語で保存します。"},
		{"euc-kr", "한국어 문서를 저장합니다."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := Encode(tc.text, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(raw, tc.name)
			if err != nil || decoded.Markdown != tc.text || decoded.Encoding != tc.name {
				t.Fatalf("decoded %#v, %v", decoded, err)
			}
		})
	}
	if _, err := Encode("🙂", "big5"); err == nil {
		t.Fatal("Big5 conversion silently accepted an unsupported character")
	}
}

func TestAutomaticEncoding(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"utf-8", "Hello, 世界"},
		{"utf-8-bom", "BOM text"},
		{"utf-16le-bom", "ABC 測試"},
		{"utf-16be", "Longer ASCII heading with a 中文 label"},
		{"big5", "這是一個使用繁體中文撰寫的文件，我們需要檢查自動判斷是否正確，可以閱讀並儲存所有內容。"},
		{"big5", "# 繁體中文文件\r\n"},
		{"gb18030", "这是一个使用简体中文编写的文件，我们需要检查自动识别是否正确，并且可以读取和保存全部内容。"},
		{"shift_jis", "これは日本語のファイルです。文字コードの自動認識が正しいことを確認してから保存します。"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := Encode(tc.text, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(raw, "auto")
			if err != nil || decoded.Markdown != tc.text || decoded.Encoding != tc.name {
				t.Fatalf("decoded %#v, %v", decoded, err)
			}
		})
	}
}
