package main

import (
	"log"
	"net/http"
	"os"

	"github.com/simoouahbiGHALINOA/eco-real-estate-command-center/internal/commandcenter"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("real-estate command center listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, commandcenter.NewHandler(commandcenter.DefaultPortfolio())))
}
