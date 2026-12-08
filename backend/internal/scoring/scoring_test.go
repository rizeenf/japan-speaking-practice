package scoring

import (
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"hiragana ke katakana", "ありがとう", "アリガトオ"},
		{"tanda baca & spasi dibuang", "キョウハ、イイ テンキ。", "キョオハイイテンキ"},
		{"ヲ jadi オ", "ミズヲ", "ミズオ"},
		{"ヂ ヅ", "ハナヂ ツヅク", "ハナジツズク"},
		{"ou jadi oo", "トウキョウ", "トオキョオ"},
		{"ー jadi vokal", "トーキョー", "トオキョオ"},
		{"ei jadi ee", "センセイ", "センセエ"},
		{"varian tanda panjang", "ラ〜メン ラｰメン", "ラアメンラアメン"},
		{"ン tidak memanjangkan", "ホンウ", "ホンウ"},
		{"vokal small kana", "キャー", "キャア"},
		{"ii tetap ii", "イイ", "イイ"},
		{"ー di awal dibuang", "ーア", "ア"},
		{"kanji sisa dibuang", "今ハ", "ハ"},
	}
	for _, tt := range tests {
		// t.Run membuat sub-test bernama, jadi kalau gagal kelihatan kasus mana.
		t.Run(tt.name, func(t *testing.T) {
			if got := Normalize(tt.in); got != tt.want {
				t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSplitMora(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"キャット", []string{"キャ", "ッ", "ト"}},
		{"シンブン", []string{"シ", "ン", "ブ", "ン"}},
		{"トーキョー", []string{"ト", "ー", "キョ", "ー"}},
		{"ファイル", []string{"ファ", "イ", "ル"}},
		{"", []string{}},
	}
	for _, tt := range tests {
		if got := SplitMora(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SplitMora(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNumberToKanji(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "零"}, {2, "二"}, {10, "十"}, {15, "十五"}, {100, "百"},
		{150, "百五十"}, {1000, "千"}, {3456, "三千四百五十六"},
		{10000, "一万"}, {20500, "二万五百"}, {12345678, "千二百三十四万五千六百七十八"},
	}
	for _, tt := range tests {
		if got := NumberToKanji(tt.in); got != tt.want {
			t.Errorf("NumberToKanji(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestReplaceDigits(t *testing.T) {
	tests := []struct{ in, want string }{
		{"本を2冊買った", "本を二冊買った"},
		{"１５０円", "百五十円"},
		{"3時と10分", "三時と十分"},
		{"angka123456789", "angka123456789"},
		{"tanpa angka", "tanpa angka"},
	}
	for _, tt := range tests {
		if got := ReplaceDigits(tt.in); got != tt.want {
			t.Errorf("ReplaceDigits(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestAlign(t *testing.T) {
	m := kanaMorae // singkat
	tests := []struct {
		name         string
		target       string
		heard        string
		wantDistance int
		wantExtra    int
		wantStatus   []Status
	}{
		{"sama persis", "ネコ", "ネコ", 0, 0, []Status{StatusOK, StatusOK}},
		{"substitusi", "ネコ", "ネゴ", 1, 0, []Status{StatusOK, StatusWrong}},
		{"delesi", "キッテ", "キテ", 1, 0, []Status{StatusOK, StatusMissing, StatusOK}},
		{"insersi", "キテ", "キッテ", 1, 1, []Status{StatusOK, StatusOK}},
		{"tidak terdengar", "ネコ", "", 2, 0, []Status{StatusMissing, StatusMissing}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			al := Align(m(tt.target), m(tt.heard))
			if al.Distance != tt.wantDistance || al.Extra != tt.wantExtra {
				t.Errorf("distance=%d extra=%d, want %d %d", al.Distance, al.Extra, tt.wantDistance, tt.wantExtra)
			}
			var got []Status
			for _, mr := range al.Morae {
				got = append(got, mr.Status)
			}
			if !reflect.DeepEqual(got, tt.wantStatus) {
				t.Errorf("status = %v, want %v", got, tt.wantStatus)
			}
		})
	}
}

func TestAlignHeard(t *testing.T) {
	al := Align(kanaMorae("ネコ"), kanaMorae("ネゴ"))
	if al.Morae[1].Heard != "ゴ" {
		t.Errorf("Heard = %q, want ゴ", al.Morae[1].Heard)
	}
}

func TestScore(t *testing.T) {
	// 11 mora dalam 2 detik = 5.5 mora/detik → fluency 100.
	oneSeg := []Segment{{Start: 0, End: 2}}

	tests := []struct {
		name                   string
		target, heard          string
		segs                   []Segment
		wantAcc, wantComp      float64
		wantFluency, wantTotal float64
	}{
		{"sempurna, beda penulisan", "きょうはいいてんきですね", "キョーハイーテンキデスネ", oneSeg, 100, 100, 100, 100},
		{"satu mora salah", "きょうはいいてんきですね", "きょうはいいてんきですな", oneSeg, 90.9, 90.9, 100, 92.7},
		{"tidak ada suara", "ねこ", "", nil, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Score(tt.target, tt.heard, tt.segs)
			if err != nil {
				t.Fatal(err)
			}
			if r.Accuracy != tt.wantAcc || r.Completeness != tt.wantComp ||
				r.Fluency != tt.wantFluency || r.Total != tt.wantTotal {
				t.Errorf("got acc=%v comp=%v flu=%v total=%v, want %v %v %v %v",
					r.Accuracy, r.Completeness, r.Fluency, r.Total,
					tt.wantAcc, tt.wantComp, tt.wantFluency, tt.wantTotal)
			}
		})
	}
}

func TestScoreEmptyTarget(t *testing.T) {
	if _, err := Score("。", "ネコ", nil); err != ErrEmptyTarget {
		t.Errorf("err = %v, want ErrEmptyTarget", err)
	}
}

func TestFluency(t *testing.T) {
	tests := []struct {
		name  string
		morae int
		segs  []Segment
		want  float64
	}{
		{"wajar", 10, []Segment{{0, 2}}, 100},
		{"lambat 2.5 mora/dtk", 5, []Segment{{0, 2}}, 50},
		{"sangat lambat", 1, []Segment{{0, 2}}, 0},
		{"terlalu cepat", 30, []Segment{{0, 2}}, 50},
		{"satu jeda panjang", 10, []Segment{{0, 0.8}, {2.0, 2.0}}, 85},
		{"tanpa segmen", 10, nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Fluency(tt.morae, tt.segs); got != tt.want {
				t.Errorf("Fluency = %v, want %v", got, tt.want)
			}
		})
	}
}
