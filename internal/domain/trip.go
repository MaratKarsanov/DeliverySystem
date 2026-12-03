package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	TripStatusCreated   TripStatus = "created"
	TripStatusActive    TripStatus = "active"
	TripStatusCompleted TripStatus = "completed"
	TripStatusPayed     TripStatus = "payed"
)

type TripStatus string

type Trip struct {
	id           uuid.UUID
	distance     int
	hasSurcharge bool
	driver       *Driver
	startDate    time.Time
	endDate      time.Time
	status       TripStatus
}

func NewTrip(distance int, hasSurcharge bool, driver *Driver, startDate time.Time, endDate time.Time) *Trip {
	return &Trip{
		id:           uuid.New(),
		distance:     distance,
		driver:       driver,
		startDate:    startDate,
		endDate:      endDate,
		hasSurcharge: hasSurcharge,
		status:       TripStatusCreated,
	}
}

func (t *Trip) ID() uuid.UUID        { return t.id }
func (t *Trip) Distance() int        { return t.distance }
func (t *Trip) HasSurcharge() bool   { return t.hasSurcharge }
func (t *Trip) Driver() *Driver      { return t.driver }
func (t *Trip) StartDate() time.Time { return t.startDate }
func (t *Trip) EndDate() time.Time   { return t.endDate }
func (t *Trip) Status() TripStatus   { return t.status }

func (t *Trip) SetDistance(distance int) bool {
	if distance >= 0 {
		t.distance = distance
		return true
	}

	return false
}

func (t *Trip) SetSurcharge(surcharge bool) {
	t.hasSurcharge = surcharge
}

func (t *Trip) SetDriver(driver *Driver) {
	t.driver = driver
}

func (t *Trip) SetStartDate(startDate time.Time) bool {
	if startDate.After(t.endDate) {
		return false
	}

	t.startDate = startDate
	return true
}

func (t *Trip) SetEndDate(endDate time.Time) bool {
	if t.startDate.After(endDate) {
		return false
	}

	t.endDate = endDate
	return true
}

func (t *Trip) SetStatus(newStatus TripStatus) bool {
	if (newStatus == TripStatusActive && t.status == TripStatusCreated) ||
		(newStatus == TripStatusCompleted && t.status == TripStatusActive) ||
		(newStatus == TripStatusPayed && t.status == TripStatusCompleted) {
		t.status = newStatus
		return true
	}

	return false
}
