package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/thegabrielbee/rental_houses/internal/presentation"
)

func Start() {
	r := presentation.SetupRouters()

	p := os.Getenv("BACKEND_PORT")
	if p == "" {
		log.Fatal("non port specified")
	}
	if err := r.Run(fmt.Sprintf(":%s", p)); err != nil {
		log.Fatal("error starting server:", err)
	}
}
