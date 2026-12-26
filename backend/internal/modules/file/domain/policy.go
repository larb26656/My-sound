package domain

import (
	"mime"
	"strings"
	"unicode/utf8"
)

func ValidateUploadPolicy(bucket Bucket, key, originalName string, allowedMediaTypes []string) error {
	if (bucket != Public && bucket != Private) || !validKey(key) || originalName == "" || len(allowedMediaTypes) == 0 {
		return ErrInvalidPolicy
	}
	for _, mediaType := range allowedMediaTypes {
		parsed, params, err := mime.ParseMediaType(mediaType)
		if err != nil || parsed == "" || len(params) > 0 || strings.Contains(parsed, "*") {
			return ErrInvalidPolicy
		}
	}
	return nil
}

func validKey(key string) bool {
	if key == "" || !utf8.ValidString(key) || strings.ContainsAny(key, "\\\x00") || strings.HasPrefix(key, "/") {
		return false
	}
	for _, part := range strings.Split(key, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
