package core

import "context"

type CacheService struct {
	Storage    Storage
	Calculator Calculator
}

func (s *CacheService) Query(ctx context.Context, text string) (string, error) {
	vec, _ := s.Calculator.Compute(ctx, text)
	res, score, _ := s.Storage.Search(ctx, vec)

	if score < 0.1 {
		return "[CACHE HIT] " + res, nil
	}
	return "", nil
}
