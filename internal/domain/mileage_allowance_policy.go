package domain

type MileageAllowancePolicy struct{}

const defaultTripSalary int = 2000
const mileageMultiplier int = 30

func NewMileageAllowancePolicy() MileageAllowancePolicy {
	return MileageAllowancePolicy{}
}

func (p MileageAllowancePolicy) Surcharge(mileage int) int {
	return defaultTripSalary + mileageMultiplier*mileage
}
