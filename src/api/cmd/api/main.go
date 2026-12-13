package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
	log "github.com/sirupsen/logrus"
)

func main() {
	env := loadEnvironment()

	log.SetReportCaller(true)

	var r *chi.Mux = chi.NewRouter()

	handlers.Handler(r)
	routes.Routes(r)

	if *env == "dev" {
		handlers.RegisterApiDocs(r)
	}

	fmt.Println("Starting GO API service ...")

	err := http.ListenAndServe("localhost:8000", r)

	if err != nil {
		log.Error(err)
	}

	fmt.Println("Listening on localhost 8000!")
}

func loadEnvironment() *string {
	environment := flag.String("env", "prod", "Runtime environment")
	flag.Parse()
	return environment
}
