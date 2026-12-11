package http

import (
	"reflect"
	"testing"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/scoring"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/speech"
)

func TestTiming(t *testing.T) {
	tests := []struct {
		name string
		in   speech.Transcript
		want []scoring.Segment
	}{
		{
			"per token, End kosong = Start",
			speech.Transcript{
				Tokens: []speech.Token{{Text: "キョ", Start: 0.1, End: 0.25}, {Text: "ウ", Start: 0.3}},
			},
			[]scoring.Segment{{Start: 0.1, End: 0.25}, {Start: 0.3, End: 0.3}},
		},
		{
			"tanpa token",
			speech.Transcript{},
			[]scoring.Segment{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := timing(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("timing = %v, want %v", got, tt.want)
			}
		})
	}
}
