package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	PayrollStatusCreated PayrollStatus = "created"
	PayrollStatusPayed   PayrollStatus = "payed"
)

type PayrollStatus string

type Payroll struct {
	id           uuid.UUID
	sum          int
	startDate    time.Time
	endDate      time.Time
	status       PayrollStatus
	tripsTariffs map[*Trip]Tariff
}

func NewPayroll(sum int, startDate time.Time, endDate time.Time, status PayrollStatus) (*Payroll, error) {
	if startDate.After(endDate) {
		return nil, errors.New("start date is after end date")
	}

	payroll := &Payroll{
		id:           uuid.New(),
		startDate:    startDate,
		endDate:      endDate,
		status:       status,
		sum:          sum,
		tripsTariffs: make(map[*Trip]Tariff),
	}
	return payroll, nil
}

func (p *Payroll) ID() uuid.UUID         { return p.id }
func (p *Payroll) StartDate() time.Time  { return p.startDate }
func (p *Payroll) EndDate() time.Time    { return p.endDate }
func (p *Payroll) Sum() int              { return p.sum }
func (p *Payroll) Status() PayrollStatus { return p.status }

func (p *Payroll) SetStartDate(startDate time.Time) error {
	if startDate.After(p.endDate) {
		return errors.New("start date is after end date")
	}

	p.startDate = startDate
	return nil
}

func (p *Payroll) SetEndDate(endDate time.Time) error {
	if p.startDate.After(endDate) {
		return errors.New("start date is after end date")
	}

	p.endDate = endDate
	return nil
}

func (p *Payroll) CalculateSum() error {
	trips := make([]*Trip, 0) // select * from trips where условие_по_датам

	for _, t := range trips {

	}
}
