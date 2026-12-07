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
	id        uuid.UUID
	sum       int
	startDate time.Time
	endDate   time.Time
	status    PayrollStatus
}

func NewPayroll(sum int, startDate time.Time, endDate time.Time, status PayrollStatus) *Payroll {
	return &Payroll{
		id:        uuid.New(),
		startDate: startDate,
		endDate:   endDate,
		status:    status,
		sum:       sum,
	}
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

func (p *Payroll) SetSum(rate int) {
	p.sum = rate
}

func (p *Payroll) SetStatus(status PayrollStatus) error {
	if status == PayrollStatusCreated && p.status == PayrollStatusPayed {
		return errors.New("Payroll is already payed")
	}

	p.status = status
	return nil
}
