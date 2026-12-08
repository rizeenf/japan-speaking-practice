package material

import "testing"

func TestRuby(t *testing.T) {
	// Table-driven test: pola umum di Go, satu loop untuk banyak kasus.
	tests := []struct {
		in, plain, reading string
	}{
		{"毎朝{まいあさ}コーヒーを飲{の}みます。", "毎朝コーヒーを飲みます。", "まいあさコーヒーをのみます。"},
		{"人々{ひとびと}が来{き}た", "人々が来た", "ひとびとがきた"},
		{"すみません", "すみません", "すみません"},
	}
	for _, tt := range tests {
		if got := StripRuby(tt.in); got != tt.plain {
			t.Errorf("StripRuby(%q) = %q, mau %q", tt.in, got, tt.plain)
		}
		if got := ReadingFromRuby(tt.in); got != tt.reading {
			t.Errorf("ReadingFromRuby(%q) = %q, mau %q", tt.in, got, tt.reading)
		}
	}
}
