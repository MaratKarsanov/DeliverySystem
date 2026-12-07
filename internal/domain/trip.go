package domain

import (
	"errors"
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
	id        uuid.UUID
	driverId  uuid.UUID
	distance  int
	startDate time.Time
	endDate   time.Time
	status    TripStatus
}

func NewTrip(driverId uuid.UUID, distance int, startDate time.Time, endDate time.Time) (*Trip, error) {
	if distance < 0 {
		return nil, errors.New("distance must be greater than or equal to 0")
	}

	if startDate.After(endDate) {
		return nil, errors.New("start date is after end date")
	}

	trip := &Trip{
		id:        uuid.New(),
		driverId:  driverId,
		distance:  distance,
		startDate: startDate,
		endDate:   endDate,
		status:    TripStatusCreated,
	}
	return trip, nil
}

func (t *Trip) ID() uuid.UUID        { return t.id }
func (t *Trip) DriverID() uuid.UUID  { return t.driverId }
func (t *Trip) Distance() int        { return t.distance }
func (t *Trip) StartDate() time.Time { return t.startDate }
func (t *Trip) EndDate() time.Time   { return t.endDate }
func (t *Trip) Status() TripStatus   { return t.status }

func (t *Trip) SetDriverId(driverId uuid.UUID) error {
	if driverId == uuid.Nil {
		return errors.New("driverId is nil")
	}

	t.driverId = driverId
	return nil
}

func (t *Trip) SetDistance(distance int) error {
	if distance < 0 {
		return errors.New("distance must be greater than or equal to 0")
	}

	t.distance = distance
	return nil
}

func (t *Trip) SetStartDate(startDate time.Time) error {
	if startDate.After(t.endDate) {
		return errors.New("start date is after end date")
	}

	t.startDate = startDate
	return nil
}

func (t *Trip) SetEndDate(endDate time.Time) error {
	if t.startDate.After(endDate) {
		return errors.New("start date is after end date")
	}

	t.endDate = endDate
	return nil
}

func (t *Trip) SetStatus(newStatus TripStatus) error {
	if !((newStatus == TripStatusActive && t.status == TripStatusCreated) ||
		(newStatus == TripStatusCompleted && t.status == TripStatusActive) ||
		(newStatus == TripStatusPayed && t.status == TripStatusCompleted)) {
		return errors.New("trip status is invalid")
	}

	t.status = newStatus
	return nil
}
