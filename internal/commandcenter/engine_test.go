package commandcenter

import (
	"errors"
	"testing"
)

func sampleCenter(t *testing.T) *Center {
	t.Helper()
	center, err := NewCenter(
		[]Route{{ID: "R1", Name: "Central loop", Status: RouteActive, TripsPerDay: 4}},
		[]Vehicle{
			{ID: "bus-1", Capacity: 40, Status: VehicleReady},
			{ID: "bus-2", Capacity: 30, Status: VehicleReady},
			{ID: "bus-3", Capacity: 20, Status: VehicleMaintenance},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return center
}

func TestAssignVehicleUpdatesRouteCapacity(t *testing.T) {
	center := sampleCenter(t)
	if err := center.AssignVehicle("R1", "bus-1"); err != nil {
		t.Fatal(err)
	}
	report := center.Capacity()
	if report.PlannedSeatsPerDay != 160 || report.UnassignedVehicles != 1 {
		t.Fatalf("unexpected capacity report: %#v", report)
	}
}

func TestAssignVehicleRejectsSuspendedOrUnavailableResources(t *testing.T) {
	center, err := NewCenter(
		[]Route{{ID: "R1", Name: "Closed route", Status: RouteSuspended, TripsPerDay: 1}},
		[]Vehicle{{ID: "bus-1", Capacity: 40, Status: VehicleReady}, {ID: "bus-2", Capacity: 30, Status: VehicleMaintenance}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := center.AssignVehicle("missing", "bus-1"); !errors.Is(err, ErrUnknownRoute) {
		t.Fatalf("AssignVehicle() error = %v, want unknown route", err)
	}
	if err := center.AssignVehicle("R1", "bus-1"); !errors.Is(err, ErrInvalidRoute) {
		t.Fatalf("AssignVehicle() error = %v, want suspended route", err)
	}
	active, err := NewCenter(
		[]Route{{ID: "R2", Name: "Active route", Status: RouteActive, TripsPerDay: 1}},
		[]Vehicle{{ID: "bus-2", Capacity: 30, Status: VehicleMaintenance}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := active.AssignVehicle("R2", "bus-2"); !errors.Is(err, ErrVehicleAssigned) {
		t.Fatalf("AssignVehicle() error = %v, want unavailable vehicle", err)
	}
}

func TestCriticalIncidentRemovesRouteCapacityUntilResolved(t *testing.T) {
	center, err := NewCenter(
		[]Route{{ID: "R1", Name: "Central loop", Status: RouteActive, TripsPerDay: 3, VehicleIDs: []string{"bus-1"}}},
		[]Vehicle{{ID: "bus-1", Capacity: 40, Status: VehicleReady}},
	)
	if err != nil {
		t.Fatal(err)
	}
	incident := Incident{ID: "inc-1", RouteID: "R1", Summary: "Blocked track", Severity: SeverityCritical}
	if err := center.RecordIncident(incident); err != nil {
		t.Fatal(err)
	}
	blocked := center.Capacity()
	if blocked.PlannedSeatsPerDay != 0 || !blocked.Routes[0].Suspended || blocked.Routes[0].OpenIncidents != 1 {
		t.Fatalf("critical incident should suspend route capacity: %#v", blocked)
	}
	if err := center.ResolveIncident("inc-1"); err != nil {
		t.Fatal(err)
	}
	if got := center.Capacity().PlannedSeatsPerDay; got != 120 {
		t.Fatalf("capacity after resolution = %d, want 120", got)
	}
}

func TestNewCenterRejectsDuplicateVehicleAssignment(t *testing.T) {
	_, err := NewCenter(
		[]Route{
			{ID: "R1", Name: "One", Status: RouteActive, TripsPerDay: 1, VehicleIDs: []string{"bus-1"}},
			{ID: "R2", Name: "Two", Status: RouteActive, TripsPerDay: 1, VehicleIDs: []string{"bus-1"}},
		},
		[]Vehicle{{ID: "bus-1", Capacity: 40, Status: VehicleReady}},
	)
	if !errors.Is(err, ErrVehicleAssigned) {
		t.Fatalf("NewCenter() error = %v, want duplicate vehicle assignment", err)
	}
}
