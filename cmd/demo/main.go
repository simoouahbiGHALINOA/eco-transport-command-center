package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-transport-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "trip", Priority: 5},
		{ID: "secondary", Action: "trip", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Passenger transport: %v\n", result.Accepted)
}
