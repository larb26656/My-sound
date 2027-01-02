package service

import (
	"testing"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	"github.com/stretchr/testify/require"
)

func TestValidateTranscriptTiming(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	cases := []struct {
		name     string
		segments []model.TranscriptSegment
		valid    bool
	}{
		{"untimed between timed segments", []model.TranscriptSegment{{ID: "a", Text: "a", StartMs: ms(0), EndMs: ms(1000)}, {ID: "b", Text: "b"}, {ID: "c", Text: "c", StartMs: ms(1000)}}, true},
		{"overlapping through untimed", []model.TranscriptSegment{{ID: "a", Text: "a", StartMs: ms(0), EndMs: ms(1001)}, {ID: "b", Text: "b"}, {ID: "c", Text: "c", StartMs: ms(1000)}}, false},
		{"duplicate ID", []model.TranscriptSegment{{ID: "a", Text: "a"}, {ID: "a", Text: "b"}}, false},
		{"end without start", []model.TranscriptSegment{{ID: "a", Text: "a", EndMs: ms(1)}}, false},
		{"negative start", []model.TranscriptSegment{{ID: "a", Text: "a", StartMs: ms(-1)}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTranscript(TranscriptInput{Segments: tc.segments})
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
