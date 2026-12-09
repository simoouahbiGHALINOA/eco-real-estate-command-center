package commandcenter

import (
	"errors"
	"fmt"
	"sort"
)

var ErrInvalidPortfolio = errors.New("invalid real-estate portfolio")

type Property struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Units   int    `json:"units"`
}

type Lease struct {
	ID          string  `json:"id"`
	PropertyID  string  `json:"propertyId"`
	Tenant      string  `json:"tenant"`
	MonthlyRent float64 `json:"monthlyRent"`
	Status      string  `json:"status"`
}

type WorkOrder struct {
	ID          string `json:"id"`
	PropertyID  string `json:"propertyId"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
}

type Portfolio struct {
	Properties  []Property  `json:"properties"`
	Leases      []Lease     `json:"leases"`
	Maintenance []WorkOrder `json:"maintenance"`
}

type Dashboard struct {
	PropertyCount        int     `json:"propertyCount"`
	UnitCount            int     `json:"unitCount"`
	OccupiedUnits        int     `json:"occupiedUnits"`
	OccupancyPercent     float64 `json:"occupancyPercent"`
	MonthlyScheduledRent float64 `json:"monthlyScheduledRent"`
	OpenWorkOrders       int     `json:"openWorkOrders"`
	CriticalWorkOrders   int     `json:"criticalWorkOrders"`
}

func DefaultPortfolio() Portfolio {
	return Portfolio{
		Properties: []Property{
			{ID: "cedar-101", Name: "Cedar Court", Address: "101 Cedar Avenue", Units: 24},
			{ID: "harbor-22", Name: "Harbor Lofts", Address: "22 Wharf Street", Units: 18},
			{ID: "meadow-7", Name: "Meadow Apartments", Address: "7 Meadow Lane", Units: 12},
		},
		Leases: []Lease{
			{ID: "lease-1001", PropertyID: "cedar-101", Tenant: "A. Morgan", MonthlyRent: 1850, Status: "active"},
			{ID: "lease-1002", PropertyID: "cedar-101", Tenant: "J. Chen", MonthlyRent: 1725, Status: "active"},
			{ID: "lease-2001", PropertyID: "harbor-22", Tenant: "R. Patel", MonthlyRent: 2200, Status: "active"},
			{ID: "lease-3001", PropertyID: "meadow-7", Tenant: "S. Brooks", MonthlyRent: 1475, Status: "active"},
			{ID: "lease-3002", PropertyID: "meadow-7", Tenant: "L. Diaz", MonthlyRent: 1525, Status: "pending"},
		},
		Maintenance: []WorkOrder{
			{ID: "wo-401", PropertyID: "cedar-101", Description: "Boiler inspection", Priority: "critical", Status: "open"},
			{ID: "wo-402", PropertyID: "harbor-22", Description: "Replace hallway lighting", Priority: "normal", Status: "in_progress"},
			{ID: "wo-403", PropertyID: "meadow-7", Description: "Repair lobby door closer", Priority: "high", Status: "completed"},
		},
	}
}

func (p Portfolio) Validate() error {
	properties := make(map[string]Property, len(p.Properties))
	for _, property := range p.Properties {
		if property.ID == "" || property.Name == "" || property.Units <= 0 {
			return fmt.Errorf("%w: property requires an id, name, and positive unit count", ErrInvalidPortfolio)
		}
		if _, exists := properties[property.ID]; exists {
			return fmt.Errorf("%w: duplicate property %q", ErrInvalidPortfolio, property.ID)
		}
		properties[property.ID] = property
	}
	leases := make(map[string]struct{}, len(p.Leases))
	occupied := make(map[string]int, len(p.Leases))
	for _, lease := range p.Leases {
		if lease.ID == "" || lease.Tenant == "" || lease.MonthlyRent < 0 {
			return fmt.Errorf("%w: lease requires an id, tenant, and non-negative rent", ErrInvalidPortfolio)
		}
		if _, exists := leases[lease.ID]; exists {
			return fmt.Errorf("%w: duplicate lease %q", ErrInvalidPortfolio, lease.ID)
		}
		leases[lease.ID] = struct{}{}
		property, exists := properties[lease.PropertyID]
		if !exists {
			return fmt.Errorf("%w: lease %q references unknown property", ErrInvalidPortfolio, lease.ID)
		}
		if lease.Status != "active" && lease.Status != "pending" && lease.Status != "ended" {
			return fmt.Errorf("%w: lease %q has unsupported status", ErrInvalidPortfolio, lease.ID)
		}
		if lease.Status == "active" {
			occupied[property.ID]++
			if occupied[property.ID] > property.Units {
				return fmt.Errorf("%w: active leases exceed units at %q", ErrInvalidPortfolio, property.ID)
			}
		}
	}
	workOrders := make(map[string]struct{}, len(p.Maintenance))
	for _, order := range p.Maintenance {
		if order.ID == "" || order.Description == "" {
			return fmt.Errorf("%w: work order requires an id and description", ErrInvalidPortfolio)
		}
		if _, exists := workOrders[order.ID]; exists {
			return fmt.Errorf("%w: duplicate work order %q", ErrInvalidPortfolio, order.ID)
		}
		workOrders[order.ID] = struct{}{}
		if _, exists := properties[order.PropertyID]; !exists {
			return fmt.Errorf("%w: work order %q references unknown property", ErrInvalidPortfolio, order.ID)
		}
		if order.Status != "open" && order.Status != "in_progress" && order.Status != "completed" {
			return fmt.Errorf("%w: work order %q has unsupported status", ErrInvalidPortfolio, order.ID)
		}
		if order.Priority != "critical" && order.Priority != "high" && order.Priority != "normal" {
			return fmt.Errorf("%w: work order %q has unsupported priority", ErrInvalidPortfolio, order.ID)
		}
	}
	return nil
}

func (p Portfolio) Dashboard() (Dashboard, error) {
	if err := p.Validate(); err != nil {
		return Dashboard{}, err
	}
	result := Dashboard{PropertyCount: len(p.Properties)}
	for _, property := range p.Properties {
		result.UnitCount += property.Units
	}
	for _, lease := range p.Leases {
		if lease.Status == "active" {
			result.OccupiedUnits++
			result.MonthlyScheduledRent += lease.MonthlyRent
		}
	}
	for _, order := range p.Maintenance {
		if order.Status == "completed" {
			continue
		}
		result.OpenWorkOrders++
		if order.Priority == "critical" {
			result.CriticalWorkOrders++
		}
	}
	if result.UnitCount > 0 {
		result.OccupancyPercent = 100 * float64(result.OccupiedUnits) / float64(result.UnitCount)
	}
	return result, nil
}

func (p Portfolio) SortedProperties() []Property {
	properties := append([]Property(nil), p.Properties...)
	sort.Slice(properties, func(i, j int) bool { return properties[i].ID < properties[j].ID })
	return properties
}
