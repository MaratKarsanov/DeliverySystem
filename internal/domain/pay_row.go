package domain

import "github.com/google/uuid"

type PayRow struct {
	id          uuid.UUID
	calculation *Calculation
	trip        *Trip
	rate        int
}

func NewPayRow(calculation *Calculation, trip *Trip, rate int) *PayRow {
	return &PayRow{
		id:          uuid.New(),
		calculation: calculation,
		trip:        trip,
		rate:        rate,
	}
}

func (p *PayRow) ID() uuid.UUID             { return p.id }
func (p *PayRow) Calculation() *Calculation { return p.calculation }
func (p *PayRow) Trip() *Trip               { return p.trip }
func (p *PayRow) Rate() int                 { return p.rate }

func (p *PayRow) SetCalculation(c *Calculation) {
	p.calculation = c
}

func (p *PayRow) SetTrip(t *Trip) {
	p.trip = t
}

func (p *PayRow) SetRate(rate int) {
	p.rate = rate
}
