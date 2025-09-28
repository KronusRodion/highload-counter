package module

import (
	"highloadCounter/internal/counter/handler"
	"highloadCounter/internal/counter/repository"
	"highloadCounter/internal/counter/usecase"
	domain "highloadCounter/internal/config"

	"github.com/gorilla/mux"
)


type counterBuilder struct {
	config 		*domain.Config		
}

func NewCounterBuilder(cfg *domain.Config) *counterBuilder {
	return &counterBuilder{
		config: cfg,
	}
}


func (cb *counterBuilder) Build() *mux.Router {

	cacheClient := repository.NewRedisClient(cb.config)

	cacheClient.SetTickerFlush()

	us := usecase.NewCounterUsecase(cacheClient)

	handler := handler.NewCounterHandler(us)

	mux := mux.NewRouter()

	handler.RegisterRoutes(mux)

	return mux
}