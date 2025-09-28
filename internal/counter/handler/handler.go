package handler

import (
	"encoding/json"
	"highloadCounter/internal/counter/usecase"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type CounterHandler struct {
	uc 				usecase.CounterUsecaseInterface
	counterKey 		string
}


func NewCounterHandler(uc usecase.CounterUsecaseInterface) *CounterHandler {
	return &CounterHandler{
		uc: uc,
	}
}



func (ch *CounterHandler) RegisterRoutes(mux *mux.Router) {
	mux.HandleFunc("/increment", ch.IncrementCounter).Methods(http.MethodPost)
	mux.HandleFunc("/", ch.GetCounter).Methods(http.MethodGet)

}


func (ch *CounterHandler) IncrementCounter(w http.ResponseWriter, r *http.Request) {

	ch.uc.Increment(r.Context(), ch.counterKey)

	w.WriteHeader(http.StatusOK)
}

func (ch *CounterHandler) GetCounter(w http.ResponseWriter, r *http.Request) {

	val, err := ch.uc.GetCounterValue(r.Context(), ch.counterKey)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
        
        w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
			"message": "ошибка получения значения счетчика",
		})
        return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(val)
	if err != nil {
		log.Println("Ошибка возврата значения счетчика")
	}
}

