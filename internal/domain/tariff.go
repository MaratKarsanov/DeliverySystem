package domain

type Tariff struct {
	mileagePolicy          *MileageAllowancePolicy
	privilegedDriverPolicy *PrivilegedDriverPolicy
	salary                 int
}

func NewTariff() *Tariff {
	return &Tariff{
		mileagePolicy:          NewMileageAllowancePolicy(),
		privilegedDriverPolicy: NewPrivilegedDriverPolicy(),
	}
}

func (t *Tariff) MileagePolicy() *MileageAllowancePolicy          { return t.mileagePolicy }
func (t *Tariff) PrivilegedDriverPolicy() *PrivilegedDriverPolicy { return t.privilegedDriverPolicy }

func (t *Tariff) CalculateSalary(trip *Trip) {
	tripPaymentPolicy := NewTripPaymentPolicy()
	t.salary = tripPaymentPolicy.CalculateSalary(trip, t)
}
