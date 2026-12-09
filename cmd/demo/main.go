package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-real-estate-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.DefaultPortfolio().Dashboard()
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}
