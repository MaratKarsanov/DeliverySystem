package domain

type TripPaymentPolicy struct{}

func NewTripPaymentPolicy() (TripPaymentPolicy, error) {
	return TripPaymentPolicy{}, nil
}

func (p TripPaymentPolicy) CalculateSalary(trip *Trip, tariff Tariff) (int, error) {
	salary := defaultTripSalary
	salary += tariff.Mileage

	driver, err := NewDriver("временный водитель", true) // будем брать по trip.driverId
	if err != nil {
		return 0, err
	}
	salary += salary * (1 + 1/tariff.PrivilegedDriverSurchargePercent())

	return salary, nil
}
