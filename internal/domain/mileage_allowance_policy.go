package domain

type MileageAllowancePolicy struct{}

const mileageMultiplier int = 30

func NewMileageAllowancePolicy() *MileageAllowancePolicy {
	return &MileageAllowancePolicy{}
}

func (p MileageAllowancePolicy) Surcharge(mileage int) int {
	return mileageMultiplier * mileage
}
