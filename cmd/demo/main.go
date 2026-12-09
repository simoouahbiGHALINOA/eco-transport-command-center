package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-transport-command-center/internal/commandcenter"
)

func main() {
	center, err := commandcenter.NewCenter(
		[]commandcenter.Route{
			{ID: "R-101", Name: "Riverside express", Status: commandcenter.RouteActive, TripsPerDay: 6},
			{ID: "R-204", Name: "University connector", Status: commandcenter.RouteActive, TripsPerDay: 4},
		},
		[]commandcenter.Vehicle{
			{ID: "bus-18", Capacity: 52, Status: commandcenter.VehicleReady},
			{ID: "bus-23", Capacity: 38, Status: commandcenter.VehicleReady},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := center.AssignVehicle("R-101", "bus-18"); err != nil {
		log.Fatal(err)
	}
	if err := center.AssignVehicle("R-204", "bus-23"); err != nil {
		log.Fatal(err)
	}
	_ = center.RecordIncident(commandcenter.Incident{
		ID: "INC-17", RouteID: "R-204", Summary: "Road closure at station",
		Severity: commandcenter.SeverityMajor,
	})
	output, err := json.MarshalIndent(center.Capacity(), "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
