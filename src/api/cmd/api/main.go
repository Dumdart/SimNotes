package main

import (
	_ "embed"
	"flag"
	"fmt"
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
	log "github.com/sirupsen/logrus"
)

//go:embed openapi.yml
var openAPISpec []byte

func main() {
	env := loadEnvironment()

	log.SetReportCaller(true)

	var r *chi.Mux = chi.NewRouter()

	handlers.Handler(r)
	routes.Routes(r)

	if *env == "dev" {
		handlers.RegisterApiDocs(r, openAPISpec)
	}

	fmt.Println("Starting GO API service ...")

	if err := http.ListenAndServe("localhost:8000", r); err != nil {
		log.Fatal(err)
	}
}

func loadEnvironment() *string {
	environment := flag.String("env", "prod", "Runtime environment")
	flag.Parse()
	return environment
}
