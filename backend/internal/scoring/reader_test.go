package scoring

import "testing"

// Kasus diambil dari temuan uji Whisper fase 1: bunyinya benar,
// penulisannya beda. Semuanya harus dapat accuracy 100.
func TestEvaluateWritingVariants(t *testing.T) {
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	segs := []Segment{{Start: 0, End: 2}}

	tests := []struct{ name, target, heard string }{
		{"いい vs 良い", "今日はいい天気ですね", "今日は良い天気ですね"},
		{"を ditulis お", "紙を切ってください", "紙お切ってください"},
		{"digit vs kanji", "本を二冊買いました", "本を2冊買いました"},
		{"kanji vs kana", "水を一杯ください", "水をいっぱいください"},
		{"は dibaca ワ", "こんにちは", "こんにちわ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := r.Evaluate(tt.target, tt.heard, segs)
			if err != nil {
				t.Fatal(err)
			}
			if res.Accuracy != 100 {
				t.Errorf("accuracy = %v\n target %s\n heard  %s", res.Accuracy, res.TargetKana, res.HeardKana)
			}
		})
	}
}

func TestEvaluateWrongMora(t *testing.T) {
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	res, err := r.Evaluate("病院に行きます", "美容院に行きます", []Segment{{0, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Accuracy == 100 {
		t.Errorf("病院 vs 美容院 harusnya tidak sempurna: %s vs %s", res.TargetKana, res.HeardKana)
	}
}

// Tampilan: hiragana untuk kata biasa, katakana untuk kata katakana,
// ejaan dipertahankan (は, を, とう) walaupun Key memakai bunyi.
func TestMoraeDisplay(t *testing.T) {
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ in, wantText, wantKey string }{
		{"今日はいい天気ですね", "きょうはいいてんきですね", "キョオワイイテンキデスネ"},
		{"毎朝コーヒーを飲みます。", "まいあさコーヒーをのみます", "マイアサコオヒイオノミマス"},
		{"東京駅で友達に会いました", "とうきょうえきでともだちにあいました", "トオキョオエキデトモダチニアイマシタ"},
		{"すみません、トイレはどこですか。", "すみませんトイレはどこですか", "スミマセントイレワドコデスカ"},
		{"本を2冊", "ほんをにさつ", "ホンオニサツ"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			var text, key string
			for _, m := range r.Morae(tt.in) {
				text += m.Text
				key += m.Key
			}
			if text != tt.wantText || key != tt.wantKey {
				t.Errorf("text=%s key=%s\nwant text=%s key=%s", text, key, tt.wantText, tt.wantKey)
			}
		})
	}
}

// Regresi: いい di transkrip vs さむい di target. "i" terakhir harus
// cocok, tidak boleh jadi "salah, terdengar い".
func TestLongVowelKeepsVowel(t *testing.T) {
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	res, err := r.Evaluate("寒い", "いい", []Segment{{0, 1}})
	if err != nil {
		t.Fatal(err)
	}
	last := res.Morae[len(res.Morae)-1]
	if last.Status != StatusOK {
		t.Errorf("mora terakhir %+v, want ok", last)
	}
}
