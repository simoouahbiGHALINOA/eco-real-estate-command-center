package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-real-estate-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "inspection", Priority: 5},
		{ID: "secondary", Action: "inspection", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Real-estate operations: %v\n", result.Accepted)
}
