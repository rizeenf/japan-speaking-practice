package placement

import "testing"

func TestResultLevel(t *testing.T) {
	// 2 soal per level: id 51,52 = N5, 41,42 = N4, ... 11,12 = N1.
	levels := map[int64]int{}
	for lv := 1; lv <= 5; lv++ {
		levels[int64(lv*10+1)] = lv
		levels[int64(lv*10+2)] = lv
	}

	tests := []struct {
		name   string
		scores map[int64]float64
		want   int
	}{
		{"tidak menjawab apa pun → N5", nil, 5},
		{"semua gagal → N5", map[int64]float64{51: 40, 52: 50}, 5},
		{"lulus N5 dan N4", map[int64]float64{51: 90, 52: 80, 41: 75, 42: 70, 31: 50, 32: 60}, 4},
		{"tepat 70 lulus", map[int64]float64{51: 70, 52: 70}, 5},
		{"satu soal N3 tidak dijawab dihitung 0", map[int64]float64{51: 100, 52: 100, 41: 100, 42: 100, 31: 100}, 4},
		{"N5 gagal → N5 walau N2 lulus", map[int64]float64{51: 60, 52: 60, 21: 90, 22: 90}, 5},
		{"N4 gagal → berhenti di N5 walau N3 lulus", map[int64]float64{51: 90, 52: 90, 41: 50, 42: 50, 31: 90, 32: 90}, 5},
		{"N3 gagal → N4 walau N2 lulus", map[int64]float64{51: 90, 52: 90, 41: 90, 42: 90, 31: 40, 32: 40, 21: 90, 22: 90}, 4},
		{"semua lulus → N1", map[int64]float64{51: 100, 52: 100, 41: 100, 42: 100, 31: 100, 32: 100, 21: 100, 22: 100, 11: 95, 12: 90}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResultLevel(Averages(levels, tt.scores)); got != tt.want {
				t.Errorf("got N%d, want N%d", got, tt.want)
			}
		})
	}
}

func TestAveragesOrderAndCounts(t *testing.T) {
	avgs := Averages(map[int64]int{1: 5, 2: 5, 3: 3}, map[int64]float64{1: 80})
	if len(avgs) != 2 || avgs[0].Level != 5 || avgs[1].Level != 3 {
		t.Fatalf("urutan/level salah: %+v", avgs)
	}
	if avgs[0].Avg != 40 || avgs[0].Answered != 1 || avgs[0].Total != 2 || avgs[0].Passed {
		t.Errorf("N5 salah: %+v", avgs[0])
	}
}
