package commandcenter

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidRoute    = errors.New("invalid route")
	ErrInvalidVehicle  = errors.New("invalid vehicle")
	ErrUnknownRoute    = errors.New("unknown route")
	ErrUnknownVehicle  = errors.New("unknown vehicle")
	ErrVehicleAssigned = errors.New("vehicle is not available for assignment")
	ErrInvalidIncident = errors.New("invalid incident")
	ErrUnknownIncident = errors.New("unknown incident")
)

type RouteStatus string

const (
	RouteActive    RouteStatus = "active"
	RouteSuspended RouteStatus = "suspended"
)

type VehicleStatus string

const (
	VehicleReady       VehicleStatus = "ready"
	VehicleMaintenance VehicleStatus = "maintenance"
)

type IncidentSeverity string

const (
	SeverityMinor    IncidentSeverity = "minor"
	SeverityMajor    IncidentSeverity = "major"
	SeverityCritical IncidentSeverity = "critical"
)

type IncidentStatus string

const (
	IncidentOpen     IncidentStatus = "open"
	IncidentResolved IncidentStatus = "resolved"
)

type Route struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Status      RouteStatus `json:"status"`
	TripsPerDay int         `json:"trips_per_day"`
	VehicleIDs  []string    `json:"vehicle_ids,omitempty"`
}

type Vehicle struct {
	ID       string        `json:"id"`
	Capacity int           `json:"capacity"`
	Status   VehicleStatus `json:"status"`
}

type Incident struct {
	ID       string           `json:"id"`
	RouteID  string           `json:"route_id,omitempty"`
	Summary  string           `json:"summary"`
	Severity IncidentSeverity `json:"severity"`
	Status   IncidentStatus   `json:"status"`
}

type RouteCapacity struct {
	RouteID          string `json:"route_id"`
	AssignedVehicles int    `json:"assigned_vehicles"`
	SeatsPerDay      int    `json:"seats_per_day"`
	OpenIncidents    int    `json:"open_incidents"`
	Suspended        bool   `json:"suspended"`
}

type CapacityReport struct {
	FleetVehicles      int             `json:"fleet_vehicles"`
	ReadyVehicles      int             `json:"ready_vehicles"`
	UnassignedVehicles int             `json:"unassigned_vehicles"`
	PlannedSeatsPerDay int             `json:"planned_seats_per_day"`
	Routes             []RouteCapacity `json:"routes"`
}

type Center struct {
	routes    map[string]Route
	vehicles  map[string]Vehicle
	incidents map[string]Incident
	assigned  map[string]string
}

func NewCenter(routes []Route, vehicles []Vehicle) (*Center, error) {
	center := &Center{
		routes:    make(map[string]Route, len(routes)),
		vehicles:  make(map[string]Vehicle, len(vehicles)),
		incidents: make(map[string]Incident),
		assigned:  make(map[string]string),
	}
	for _, route := range routes {
		if route.ID == "" || route.Name == "" || route.TripsPerDay < 1 || (route.Status != RouteActive && route.Status != RouteSuspended) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidRoute, route.ID)
		}
		if _, exists := center.routes[route.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate id %q", ErrInvalidRoute, route.ID)
		}
		route.VehicleIDs = append([]string(nil), route.VehicleIDs...)
		center.routes[route.ID] = route
	}
	for _, vehicle := range vehicles {
		if vehicle.ID == "" || vehicle.Capacity < 1 || (vehicle.Status != VehicleReady && vehicle.Status != VehicleMaintenance) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidVehicle, vehicle.ID)
		}
		if _, exists := center.vehicles[vehicle.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate id %q", ErrInvalidVehicle, vehicle.ID)
		}
		center.vehicles[vehicle.ID] = vehicle
	}
	for routeID, route := range center.routes {
		for _, vehicleID := range route.VehicleIDs {
			vehicle, exists := center.vehicles[vehicleID]
			if !exists {
				return nil, fmt.Errorf("%w: %q", ErrUnknownVehicle, vehicleID)
			}
			if vehicle.Status != VehicleReady {
				return nil, fmt.Errorf("%w: %q", ErrVehicleAssigned, vehicleID)
			}
			if _, assigned := center.assigned[vehicleID]; assigned {
				return nil, fmt.Errorf("%w: %q", ErrVehicleAssigned, vehicleID)
			}
			center.assigned[vehicleID] = routeID
		}
	}
	return center, nil
}

func (c *Center) AssignVehicle(routeID, vehicleID string) error {
	route, exists := c.routes[routeID]
	if !exists {
		return ErrUnknownRoute
	}
	if route.Status != RouteActive {
		return fmt.Errorf("%w: route %q is suspended", ErrInvalidRoute, routeID)
	}
	vehicle, exists := c.vehicles[vehicleID]
	if !exists {
		return ErrUnknownVehicle
	}
	if vehicle.Status != VehicleReady {
		return ErrVehicleAssigned
	}
	if _, exists := c.assigned[vehicleID]; exists {
		return ErrVehicleAssigned
	}
	route.VehicleIDs = append(route.VehicleIDs, vehicleID)
	c.routes[routeID] = route
	c.assigned[vehicleID] = routeID
	return nil
}

func (c *Center) RecordIncident(incident Incident) error {
	if incident.ID == "" || incident.Summary == "" ||
		(incident.Severity != SeverityMinor && incident.Severity != SeverityMajor && incident.Severity != SeverityCritical) {
		return ErrInvalidIncident
	}
	if incident.RouteID != "" {
		if _, exists := c.routes[incident.RouteID]; !exists {
			return ErrUnknownRoute
		}
	}
	if _, exists := c.incidents[incident.ID]; exists {
		return fmt.Errorf("%w: duplicate id %q", ErrInvalidIncident, incident.ID)
	}
	if incident.Status == "" {
		incident.Status = IncidentOpen
	}
	if incident.Status != IncidentOpen {
		return ErrInvalidIncident
	}
	c.incidents[incident.ID] = incident
	return nil
}

func (c *Center) ResolveIncident(incidentID string) error {
	incident, exists := c.incidents[incidentID]
	if !exists {
		return ErrUnknownIncident
	}
	incident.Status = IncidentResolved
	c.incidents[incidentID] = incident
	return nil
}

func (c *Center) Capacity() CapacityReport {
	report := CapacityReport{FleetVehicles: len(c.vehicles)}
	for _, vehicle := range c.vehicles {
		if vehicle.Status == VehicleReady {
			report.ReadyVehicles++
		}
	}
	report.UnassignedVehicles = report.ReadyVehicles - len(c.assigned)
	for _, route := range c.routes {
		entry := RouteCapacity{
			RouteID:          route.ID,
			AssignedVehicles: len(route.VehicleIDs),
			Suspended:        route.Status == RouteSuspended,
		}
		for _, incident := range c.incidents {
			if incident.Status == IncidentOpen && incident.RouteID == route.ID {
				entry.OpenIncidents++
				if incident.Severity == SeverityCritical {
					entry.Suspended = true
				}
			}
		}
		if route.Status == RouteActive && !entry.Suspended {
			for _, vehicleID := range route.VehicleIDs {
				entry.SeatsPerDay += c.vehicles[vehicleID].Capacity * route.TripsPerDay
			}
			report.PlannedSeatsPerDay += entry.SeatsPerDay
		}
		report.Routes = append(report.Routes, entry)
	}
	sort.Slice(report.Routes, func(i, j int) bool {
		return report.Routes[i].RouteID < report.Routes[j].RouteID
	})
	return report
}
