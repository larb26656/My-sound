package service

import "strings"

// verifiedExtensions maps a verified media type to the filename extension used
// for published objects. The original upload filename is never consulted.
var verifiedExtensions = map[string]string{
	"image/webp":  ".webp",
	"image/png":   ".png",
	"audio/mpeg":  ".mp3",
	"audio/wav":   ".wav",
	"audio/x-wav": ".wav",
	"audio/flac":  ".flac",
	"audio/ogg":   ".ogg",
	"audio/mp4":   ".m4a",
}

func extensionFor(mediaType string) (string, bool) {
	ext, ok := verifiedExtensions[mediaType]
	return ext, ok
}

func objectKeyWithExtension(objectKey, extension string) string {
	if extension == "" || strings.HasSuffix(objectKey, extension) {
		return objectKey
	}
	return objectKey + extension
}
