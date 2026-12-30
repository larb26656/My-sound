package api

// CoverURL returns the application-controlled read URL of a cover File, or
// nil when fileID is nil. The endpoint checks the File's state on every read.
func CoverURL(fileID *string) *string {
	if fileID == nil {
		return nil
	}
	url := "/media/" + *fileID
	return &url
}
