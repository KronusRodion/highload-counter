package main

import (
	"highloadCounter/internal/config"
	"highloadCounter/internal/counter/module"
	"log"
	"net/http"
)

func main() {
	filePath := "../..//configs/config.yaml"
	cfg, err := config.LoadConfig(filePath)

	if err != nil {
		log.Fatalln(err)
	}

	counterBuilder := module.NewCounterBuilder(cfg)

	mux := counterBuilder.Build()

	log.Fatalln(http.ListenAndServe(":8080", mux))
}