package domain

type TripPaymentPolicy struct{}

const defaultTripSalary int = 2000

func NewTripPaymentPolicy() *TripPaymentPolicy {
	return &TripPaymentPolicy{}
}

func (p TripPaymentPolicy) CalculateSalary(trip *Trip, tariff *Tariff) int {
	salary := defaultTripSalary
	salary += tariff.MileagePolicy().Surcharge(trip.Distance())

	driver := NewDriver("временный водитель", true)
	salary += salary * (1 + 1/tariff.PrivilegedDriverPolicy().SurchargePercent(driver.isPrivileged))

	return salary
}
