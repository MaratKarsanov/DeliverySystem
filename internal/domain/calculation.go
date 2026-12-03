package domain

import "github.com/google/uuid"

type Calculation struct {
	id      uuid.UUID
	driver  *Driver
	payRows []*PayRow
}

func NewCalculation(driver *Driver) *Calculation {
	return &Calculation{
		id:      uuid.New(),
		driver:  driver,
		payRows: make([]*PayRow, 0),
	}
}

func (c *Calculation) ID() uuid.UUID   { return c.id }
func (c *Calculation) Driver() *Driver { return c.driver }

func (c *Calculation) PayRows() []*PayRow {
	result := make([]*PayRow, len(c.payRows))
	copy(result, c.payRows)
	return result
}

func (c *Calculation) SetDriver(driver *Driver) {
	c.driver = driver
}

func (c *Calculation) AddPayRow(trip *Trip) int {
	surcharge := 0
	if trip.HasSurcharge() {
		surcharge += 10 * trip.Distance()
	}
	if trip.Driver().HasSurcharge() {
		surcharge += 10 * trip.Distance()
	}
	rate := 2000 + 30*trip.Distance() + surcharge
	c.payRows = append(c.payRows, NewPayRow(c, trip, rate))

	return rate
}
