package repository

import "context"

type CounterCacheRepository interface {
	// Increment - увеличивает число счетчика
	Increment(ctx context.Context, key string)
	// GetCountertValue - возвращает значение счетчика
	GetCountertValue(ctx context.Context,key string) (int64, error)
}