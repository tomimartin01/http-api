package mock

import "context"

type MockAdapter struct{}

func (m *MockAdapter) Compute(ctx context.Context, text string) ([]float32, error) {
	return []float32{0.1, 0.2}, nil
}

func (m *MockAdapter) Search(ctx context.Context, vector []float32) (string, float64, error) {
	return "Saved response", 0.05, nil
}
