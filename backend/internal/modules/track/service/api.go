package service

import "context"

// DurationSeconds returns the duration of a track.
func (s *Service) DurationSeconds(ctx context.Context, id string) (int, error) {
	track, err := s.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	return track.DurationSeconds(), nil
}
