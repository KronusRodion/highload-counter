package usecase

import "context"

type CounterUsecaseInterface interface {
	Increment(ctx context.Context, key string)
	GetCounterValue(ctx context.Context, key string) (int64, error) 
}