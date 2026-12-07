package domain

type PrivilegedDriverPolicy struct{}

const privilegedDriverSurchargePercent int = 20

func NewPrivilegedDriverPolicy() *PrivilegedDriverPolicy {
	return &PrivilegedDriverPolicy{}
}

func (p PrivilegedDriverPolicy) SurchargePercent(isPrivileged bool) int {
	if isPrivileged {
		return privilegedDriverSurchargePercent
	}
	return 0
}
