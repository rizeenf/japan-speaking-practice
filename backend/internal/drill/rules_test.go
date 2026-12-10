package drill

import "testing"

func TestProgress(t *testing.T) {
	ids := []int64{1, 2, 3}
	tests := []struct {
		name     string
		best     map[int64]float64
		done     int
		complete bool
	}{
		{"belum ada attempt", nil, 0, false},
		{"sebagian", map[int64]float64{1: 90, 2: 50}, 1, false},
		{"tepat di ambang", map[int64]float64{1: PassScore, 2: 80, 3: 100}, 3, true},
		{"materi lain tidak dihitung", map[int64]float64{1: 90, 2: 90, 99: 90}, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Progress(ids, tt.best)
			if s.Done != tt.done || s.Total != 3 || s.Complete() != tt.complete {
				t.Errorf("Progress = %+v complete=%v, mau done=%d complete=%v", s, s.Complete(), tt.done, tt.complete)
			}
		})
	}
}

func TestProgressEmptyDrillNeverComplete(t *testing.T) {
	if Progress(nil, nil).Complete() {
		t.Error("drill kosong tidak boleh dianggap selesai")
	}
}

func TestRewardFor(t *testing.T) {
	if got := RewardFor(0); got != Coins {
		t.Errorf("RewardFor(0) = %d, mau %d", got, Coins)
	}
	if got := RewardFor(1); got != 0 {
		t.Errorf("RewardFor(1) = %d, mau 0", got)
	}
}
