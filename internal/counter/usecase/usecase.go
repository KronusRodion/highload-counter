package usecase

import (
	repo "highloadCounter/internal/counter/repository"
	"context"

)


type CounterUsecase struct {
	CacheClient		repo.CounterCacheRepository
}



func NewCounterUsecase(cc repo.CounterCacheRepository) *CounterUsecase {
	return &CounterUsecase{
		CacheClient: cc,
	}
}



func (cu *CounterUsecase) Increment(ctx context.Context, key string) {
	cu.CacheClient.Increment(ctx, key)
}

func (cu *CounterUsecase) GetCounterValue(ctx context.Context, key string) (int64, error) {
	return cu.CacheClient.GetCountertValue(ctx, key)
}





