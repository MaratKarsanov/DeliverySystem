package domain

import (
	"time"

	"github.com/google/uuid"
)

type Driver struct {
	id           uuid.UUID
	name         string
	trips        []*Trip
	hasSurcharge bool
}

func NewDriver(name string, hasSurcharge bool) *Driver {
	return &Driver{
		id:           uuid.New(),
		name:         name,
		trips:        make([]*Trip, 0),
		hasSurcharge: hasSurcharge,
	}
}

func (d *Driver) ID() uuid.UUID      { return d.id }
func (d *Driver) Name() string       { return d.name }
func (d *Driver) Trips() []*Trip     { return d.trips }
func (d *Driver) HasSurcharge() bool { return d.hasSurcharge }

func (d *Driver) SetName(name string) {
	d.name = name
}

func (d *Driver) AddTrips(trips ...*Trip) {
	d.trips = append(d.trips, trips...)
}

func (d *Driver) TryRemoveTripById(id uuid.UUID) bool {
	for i, t := range d.trips {
		if t.ID() == id {
			d.trips = append(d.trips[:i], d.trips[i+1:]...)
			return true
		}
	}
	return false
}

func (d *Driver) SetHasSurcharge(has bool) {
	d.hasSurcharge = has
}

func (d *Driver) CalculateSalary(startDate time.Time, endDate time.Time) int {
	calculation := NewCalculation(d)
	salary := 0

	for _, t := range d.trips {
		if t.status == TripStatusCompleted && t.EndDate().Before(endDate) {
			salary += calculation.AddPayRow(t)
			t.status = TripStatusPayed
		}
	}

	return salary
}
