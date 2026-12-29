package local

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

// LookupFromRepository reads current file metadata and applies bucket visibility.
func LookupFromRepository(repo repository.Repository, buckets map[string]bool) Lookup {
	return func(ctx context.Context, id string) (File, error) {
		file, err := repo.GetByID(ctx, id)
		if err != nil {
			return File{}, err
		}
		bucket := file.Bucket()
		return File{
			Location: repository.FileLocation{
				FileID:    file.ID(),
				Bucket:    bucket,
				ObjectKey: file.ObjectKey(),
			},
			State:     file.State(),
			ByteLimit: file.ByteLimit(),
			MediaType: file.VerifiedMediaType(),
			Public:    buckets[bucket],
		}, nil
	}
}
