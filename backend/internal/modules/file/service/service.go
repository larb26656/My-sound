// Package service implements the File module's application operations.
package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// ErrInvalidContent is returned by a validator when bytes are not valid for it.
// Other validator errors are treated as transient failures and leave File pending.
var ErrInvalidContent = errors.New("invalid file content")

// Validator inspects a stream and returns its verified media type.
type Validator func(context.Context, io.Reader) (string, error)

// Config defines deployment policy. Zero limits use the documented defaults.
// Buckets maps bucket names to whether their contents are public.
type Config struct {
	Buckets         map[string]bool
	Validators      map[string]Validator
	MaxByteLimit    int64
	DefaultLifetime time.Duration
	MaxLifetime     time.Duration
}

type Service struct {
	repo   repository.Repository
	store  repository.Store
	config Config
	now    func() time.Time
}

var _ api.Files = (*Service)(nil)

// New validates deployment policy and constructs a File service.
func New(repo repository.Repository, store repository.Store, config Config) (*Service, error) {
	if repo == nil || store == nil || len(config.Buckets) == 0 {
		return nil, errors.New("file repository, store, and buckets are required")
	}
	if config.MaxByteLimit == 0 {
		config.MaxByteLimit = 50 << 20
	}
	if config.DefaultLifetime == 0 {
		config.DefaultLifetime = 15 * time.Minute
	}
	if config.MaxLifetime == 0 {
		config.MaxLifetime = 15 * time.Minute
	}
	if config.MaxByteLimit < 1 || config.MaxByteLimit == math.MaxInt64 || config.DefaultLifetime < time.Second || config.MaxLifetime < config.DefaultLifetime || config.MaxLifetime%time.Second != 0 || config.DefaultLifetime%time.Second != 0 {
		return nil, errors.New("invalid file service limits")
	}
	buckets := make(map[string]bool, len(config.Buckets))
	for name, public := range config.Buckets {
		if strings.TrimSpace(name) == "" {
			return nil, errors.New("invalid bucket name")
		}
		buckets[name] = public
	}
	config.Buckets = buckets
	validators := make(map[string]Validator, len(config.Validators))
	for name, validator := range config.Validators {
		if strings.TrimSpace(name) == "" || validator == nil {
			return nil, errors.New("invalid validator")
		}
		validators[name] = validator
	}
	config.Validators = validators
	return &Service{repo: repo, store: store, config: config, now: time.Now}, nil
}

func (s *Service) lifetime(requested time.Duration) (time.Duration, error) {
	if requested == 0 {
		return s.config.DefaultLifetime, nil
	}
	if requested < time.Second || requested > s.config.MaxLifetime || requested%time.Second != 0 {
		return 0, apperr.InvalidInput.New("Invalid URL lifetime")
	}
	return requested, nil
}

func location(file *domain.File) repository.FileLocation {
	return repository.FileLocation{FileID: file.ID(), Bucket: file.Bucket(), ObjectKey: file.ObjectKey()}
}

var legacyBuckets = map[string]string{
	"covers":      "public",
	"track-audio": "private",
}

// MigrateExisting copies hashed objects onto the readable public and private
// layout and updates File metadata. The operation is idempotent: Files already
// on public or private buckets are left unchanged. After every legacy File has
// moved, leftover hashed objects are discarded. An interrupted run leaves those
// hashed objects in place so a retry can finish the migration.
func (s *Service) MigrateExisting(ctx context.Context) error {
	files, err := s.repo.ListByBuckets(ctx, []string{"covers", "track-audio"})
	if err != nil {
		return fmt.Errorf("list legacy files: %w", err)
	}
	for _, file := range files {
		if err := s.migrateFile(ctx, file); err != nil {
			return fmt.Errorf("migrate file %s: %w", file.ID(), err)
		}
	}
	if err := s.store.DiscardHashedObjects(ctx); err != nil {
		return fmt.Errorf("discard hashed objects: %w", err)
	}
	return nil
}

func (s *Service) migrateFile(ctx context.Context, file *domain.File) error {
	targetBucket, ok := legacyBuckets[file.Bucket()]
	if !ok {
		return nil
	}
	targetKey := file.ObjectKey()
	from := location(file)
	switch file.State() {
	case domain.Ready, domain.Deleted:
		extension, ok := extensionFor(file.VerifiedMediaType())
		if !ok {
			return fmt.Errorf("verified media type %q has no published extension", file.VerifiedMediaType())
		}
		targetKey = objectKeyWithExtension(file.ObjectKey(), extension)
		published := repository.FileLocation{FileID: file.ID(), Bucket: targetBucket, ObjectKey: targetKey}
		if err := s.store.Publish(ctx, from, published); err != nil {
			return fmt.Errorf("publish migrated file: %w", err)
		}
	default:
		// Pending and rejected uploads stay confirmable or cleanable after the
		// bucket rename. Staging keeps hashed bytes reachable once metadata moves.
		if err := s.store.Stage(ctx, from); err != nil {
			return fmt.Errorf("stage migrated file: %w", err)
		}
	}
	if err := file.Relocate(targetBucket, targetKey); err != nil {
		return err
	}
	if err := s.repo.UpdateLocation(ctx, file); err != nil {
		return fmt.Errorf("save migrated location: %w", err)
	}
	return nil
}

func result(file *domain.File) api.File {
	return api.File{ID: file.ID(), OriginalName: file.OriginalName(), MediaType: file.VerifiedMediaType(), Size: file.ActualSize()}
}

func (s *Service) StartUpload(ctx context.Context, input api.StartUploadInput) (api.Upload, error) {
	if _, ok := s.config.Buckets[input.Bucket]; !ok {
		return api.Upload{}, apperr.InvalidInput.New("Unknown bucket")
	}
	if input.ValidatorID != "" {
		if _, ok := s.config.Validators[input.ValidatorID]; !ok {
			return api.Upload{}, apperr.InvalidInput.New("Unknown file validator")
		}
	}
	limit := input.ByteLimit
	if limit == 0 {
		limit = s.config.MaxByteLimit
	}
	if limit < 1 || limit > s.config.MaxByteLimit {
		return api.Upload{}, apperr.InvalidInput.New("Invalid file byte limit")
	}
	lifetime, err := s.lifetime(input.PutLifetime)
	if err != nil {
		return api.Upload{}, err
	}
	now := s.now().UTC().Truncate(time.Second)
	file, err := domain.NewFile(domain.NewFileInput{Bucket: input.Bucket, ObjectKey: input.ObjectKey, OriginalName: input.OriginalName, AllowedMediaTypes: input.AllowedMediaTypes, ValidatorID: input.ValidatorID, ByteLimit: limit, CreatedAt: now, ConfirmationDeadline: now.Add(24 * time.Hour)})
	if err != nil {
		return api.Upload{}, fmt.Errorf("create pending file: %w", err)
	}
	upload, err := s.putURL(ctx, file, now.Add(lifetime))
	if err != nil {
		return api.Upload{}, err
	}
	if err := s.repo.Create(ctx, file); err != nil {
		return api.Upload{}, fmt.Errorf("reserve file location: %w", err)
	}
	return upload, nil
}

func (s *Service) putURL(ctx context.Context, file *domain.File, expiry time.Time) (api.Upload, error) {
	u, err := s.store.CreatePutURL(ctx, repository.PutURLInput{File: location(file), ExpiresAt: expiry, ByteLimit: file.ByteLimit()})
	if err != nil {
		return api.Upload{}, fmt.Errorf("create upload URL: %w", err)
	}
	return api.Upload{FileID: file.ID(), PutURL: u, ExpiresAt: expiry}, nil
}

func (s *Service) RenewUpload(ctx context.Context, input api.RenewUploadInput) (api.Upload, error) {
	lifetime, err := s.lifetime(input.PutLifetime)
	if err != nil {
		return api.Upload{}, err
	}
	file, err := s.repo.GetByID(ctx, input.FileID)
	if err != nil {
		return api.Upload{}, fmt.Errorf("load file for renewal: %w", err)
	}
	now := s.now().UTC().Truncate(time.Second)
	if file.State() != domain.Pending || !now.Before(file.ConfirmationDeadline()) {
		return api.Upload{}, apperr.ResourceConflict.New("File cannot be renewed")
	}
	stream, err := s.store.Open(ctx, location(file))
	if err == nil {
		if closeErr := stream.Close(); closeErr != nil {
			return api.Upload{}, fmt.Errorf("close uploaded file: %w", closeErr)
		}
		return api.Upload{}, apperr.ResourceConflict.New("File is already uploaded")
	}
	if !errors.Is(err, repository.ErrObjectNotFound) {
		return api.Upload{}, fmt.Errorf("check uploaded file: %w", err)
	}
	return s.putURL(ctx, file, now.Add(lifetime))
}

func (s *Service) Confirm(ctx context.Context, id string) (api.Confirmation, error) {
	file, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return api.Confirmation{}, fmt.Errorf("load file for confirmation: %w", err)
	}
	switch file.State() {
	case domain.Ready:
		return api.Confirmation{File: result(file)}, nil
	case domain.Rejected:
		return api.Confirmation{RejectionReason: file.RejectionReason()}, nil
	case domain.Pending:
	default:
		return api.Confirmation{}, apperr.ResourceConflict.New("Invalid file state")
	}
	if !s.now().Before(file.ConfirmationDeadline()) {
		return api.Confirmation{}, apperr.ResourceConflict.New("File confirmation window expired")
	}
	mediaType, size, err := s.verify(ctx, file)
	if errors.Is(err, repository.ErrObjectNotFound) {
		return api.Confirmation{}, apperr.ResourceConflict.Wrap(err, "File has not been uploaded")
	}
	if err != nil && !errors.Is(err, ErrInvalidContent) {
		return api.Confirmation{}, fmt.Errorf("verify file: %w", err)
	}
	if errors.Is(err, ErrInvalidContent) {
		const reason = "File content does not match the upload rule"
		if err := file.Reject(reason); err != nil {
			return api.Confirmation{}, fmt.Errorf("reject file: %w", err)
		}
		if err := s.repo.UpdateState(ctx, file); err != nil {
			return api.Confirmation{}, fmt.Errorf("save rejection: %w", err)
		}
		return api.Confirmation{RejectionReason: reason}, nil
	}
	extension, ok := extensionFor(mediaType)
	if !ok {
		return api.Confirmation{}, fmt.Errorf("verified media type %q has no published extension", mediaType)
	}
	published := location(file)
	published.ObjectKey = objectKeyWithExtension(file.ObjectKey(), extension)
	if err := s.store.Publish(ctx, location(file), published); err != nil {
		return api.Confirmation{}, fmt.Errorf("publish verified file: %w", err)
	}
	if err := file.AssignVerifiedObjectKey(published.ObjectKey); err != nil {
		return api.Confirmation{}, fmt.Errorf("assign verified object key: %w", err)
	}
	if err := file.MarkReady(mediaType, size); err != nil {
		return api.Confirmation{}, fmt.Errorf("mark file ready: %w", err)
	}
	if err := s.repo.UpdateState(ctx, file); err != nil {
		return api.Confirmation{}, fmt.Errorf("save ready file: %w", err)
	}
	return api.Confirmation{File: result(file)}, nil
}

func (s *Service) verify(ctx context.Context, file *domain.File) (string, int64, error) {
	stream, err := s.store.Open(ctx, location(file))
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = stream.Close() }()
	counter := &countingReader{reader: io.LimitReader(stream, file.ByteLimit()+1)}
	var mediaType string
	if file.ValidatorID() != "" {
		validator, ok := s.config.Validators[file.ValidatorID()]
		if !ok {
			return "", 0, fmt.Errorf("validator %q is unavailable", file.ValidatorID())
		}
		mediaType, err = validator(ctx, counter)
	} else {
		var detected *mimetype.MIME
		detected, err = mimetype.DetectReader(counter)
		if err == nil {
			mediaType = detected.String()
		}
	}
	if err != nil {
		return "", 0, err
	}
	if _, err = io.Copy(io.Discard, counter); err != nil {
		return "", 0, err
	}
	if counter.n > file.ByteLimit() {
		return "", 0, ErrInvalidContent
	}
	for _, allowed := range file.AllowedMediaTypes() {
		if allowed == mediaType {
			return mediaType, counter.n, nil
		}
	}
	return "", 0, ErrInvalidContent
}

type countingReader struct {
	reader io.Reader
	n      int64
}

// MarkDeleted makes a ready file unavailable without removing its bytes.
func (s *Service) MarkDeleted(ctx context.Context, id string) error {
	file, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("load file for deletion: %w", err)
	}
	if file.State() == domain.Deleted {
		return nil
	}
	if err := file.MarkDeleted(); err != nil {
		return err
	}
	if err := s.repo.UpdateState(ctx, file); err != nil {
		return fmt.Errorf("mark file deleted: %w", err)
	}
	return nil
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.n += int64(n)
	return n, err
}

func (s *Service) GetReadURL(ctx context.Context, input api.GetReadURLInput) (api.ReadURL, error) {
	file, err := s.repo.GetByID(ctx, input.FileID)
	if err != nil {
		return api.ReadURL{}, fmt.Errorf("load file for read: %w", err)
	}
	if file.State() != domain.Ready {
		return api.ReadURL{}, apperr.ResourceNotFound.New("File not found")
	}
	if _, ok := s.config.Buckets[file.Bucket()]; !ok {
		return api.ReadURL{}, fmt.Errorf("file bucket %q is not configured", file.Bucket())
	}
	lifetime, err := s.lifetime(input.GetLifetime)
	if err != nil {
		return api.ReadURL{}, err
	}
	expires := s.now().UTC().Truncate(time.Second).Add(lifetime)
	read, err := s.store.CreateReadURL(ctx, repository.ReadURLInput{File: location(file), ExpiresAt: expires})
	if err != nil {
		return api.ReadURL{}, fmt.Errorf("create read URL: %w", err)
	}
	return api.ReadURL{URL: read.URL, ExpiresAt: read.ExpiresAt}, nil
}

// CoverURL returns the application-controlled read URL of a cover File.
func (s *Service) CoverURL(ctx context.Context, fileID *string) (*string, error) {
	if fileID == nil {
		return nil, nil
	}
	read, err := s.GetReadURL(ctx, api.GetReadURLInput{FileID: *fileID})
	if err != nil {
		return nil, fmt.Errorf("resolve cover URL: %w", err)
	}
	return &read.URL, nil
}

// GetLocation returns the reserved location for feature-level authorization.
func (s *Service) GetLocation(ctx context.Context, id string) (api.Location, error) {
	file, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return api.Location{}, fmt.Errorf("load file location: %w", err)
	}
	return api.Location{Bucket: file.Bucket(), ObjectKey: file.ObjectKey()}, nil
}

// Open returns the contents of a confirmed file to an authorized feature.
func (s *Service) Open(ctx context.Context, id string) (io.ReadCloser, error) {
	file, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("load file: %w", err)
	}
	if file.State() != domain.Ready {
		return nil, apperr.ResourceNotFound.New("File not found")
	}
	return s.store.Open(ctx, location(file))
}
