package api

// CoverURL returns a compatibility File ID URL of a cover File, or nil when
// fileID is nil. Production responses use Files.CoverURL so issued URLs follow
// the storage adapter. The media handler checks File state on every read.
func CoverURL(fileID *string) *string {
	if fileID == nil {
		return nil
	}
	url := "/media/" + *fileID
	return &url
}
