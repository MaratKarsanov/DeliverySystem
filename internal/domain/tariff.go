package domain

type Tariff struct {
	mileageSurcharge                 int
	privilegedDriverSurchargePercent int
}

func NewTariff() Tariff {
	return Tariff{}
}

func (t Tariff) MileageSurcharge() int                 { return t.mileageSurcharge }
func (t Tariff) PrivilegedDriverSurchargePercent() int { return t.privilegedDriverSurchargePercent }

func (t Tariff) CalculateSalary(trip *Trip) (int, error) {
	tripPaymentPolicy, err := NewTripPaymentPolicy()
	if err != nil {
		return 0, err
	}

	return tripPaymentPolicy.CalculateSalary(trip, t)
}
