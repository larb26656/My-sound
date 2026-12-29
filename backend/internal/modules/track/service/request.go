package service

// CreateTrackInput contains the information needed to create a draft track.
type CreateTrackInput struct {
	Title           string
	Artist          string
	CoverKey        *string
	AudioKey        string
	DurationSeconds int
}

// EditMetadataInput contains the editable track metadata.
type EditMetadataInput struct {
	Title  string
	Artist string
}
