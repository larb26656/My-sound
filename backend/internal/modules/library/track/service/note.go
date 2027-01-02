package service

import "context"

type Note struct {
	Content string `json:"content"`
}

func (s *Service) GetNote(ctx context.Context, id string) (Note, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return Note{}, err
	}
	content, err := s.repo.GetNote(ctx, id)
	return Note{Content: content}, err
}

func (s *Service) PutNote(ctx context.Context, id, content string) (Note, error) {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return Note{}, err
	}
	if err := s.repo.SaveNote(ctx, id, content); err != nil {
		return Note{}, err
	}
	return Note{Content: content}, nil
}
