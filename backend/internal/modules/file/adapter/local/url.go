package local

import (
	"net/url"
	"strings"

	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

func (s *Store) mediaURL(fileID, rawQuery string) string {
	return s.absoluteURL("/media/"+fileID, rawQuery)
}

func (s *Store) readURL(file repository.FileLocation, rawQuery string) string {
	return s.absoluteURL(mediaPath(file.Bucket, file.ObjectKey), rawQuery)
}

func (s *Store) absoluteURL(path, rawQuery string) string {
	u := path
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	if s.appURL == "" {
		return u
	}
	return s.appURL + u
}

func mediaPath(bucket, objectKey string) string {
	parts := append([]string{bucket}, strings.Split(objectKey, "/")...)
	escaped := make([]string, len(parts))
	for i, part := range parts {
		escaped[i] = url.PathEscape(part)
	}
	return "/media/" + strings.Join(escaped, "/")
}
