package service

// CreateRadioStationInput contains the information needed to save a radio station.
type CreateRadioStationInput struct {
	Name      string
	StreamURL string
}

// EditRadioStationInput contains the details that replace a radio station's current ones.
type EditRadioStationInput struct {
	Name      string
	StreamURL string
}
