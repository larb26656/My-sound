package model

type TranscriptSegment struct {
	ID      string  `json:"id"`
	Text    string  `json:"text"`
	Speaker *string `json:"speaker" extensions:"x-nullable"`
	StartMs *int64  `json:"startMs" extensions:"x-nullable"`
	EndMs   *int64  `json:"endMs" extensions:"x-nullable"`
}
type Transcript struct {
	TrackID             string              `json:"trackId"`
	AudioFileID         string              `json:"-"`
	Revision            int                 `json:"revision"`
	AudioBindingCurrent bool                `json:"audioBindingCurrent"`
	Segments            []TranscriptSegment `json:"segments"`
	CreatedAt           int64               `json:"-"`
	UpdatedAt           int64               `json:"-"`
}
