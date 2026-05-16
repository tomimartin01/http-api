package core

import "context"

type Storage interface {
	Search(ctx context.Context, vector []float32) (string, float64, error)
}

type Calculator interface {
	Compute(ctx context.Context, text string) ([]float32, error)
}
