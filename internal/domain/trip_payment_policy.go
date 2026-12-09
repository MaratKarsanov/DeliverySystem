package domain

type TripPaymentPolicy struct{}

func NewTripPaymentPolicy() (TripPaymentPolicy, error) {
	return TripPaymentPolicy{}, nil
}

func (p TripPaymentPolicy) CalculateSalary(tariff Tariff) (int, error) {
	tariffStatus, err := tariff.GetTariffStatus()
	if err != nil {
		return 0, err
	}
	mileageSurcharge, err := tariff.MileageSurcharge()
	if err != nil {
		return 0, err
	}
	if tariffStatus == TariffStatusBasic {
		return mileageSurcharge, nil
	}

	privilegedSurchargePercent := tariff.PrivilegedDriverSurchargePercent()
	return mileageSurcharge * (1 + 1/privilegedSurchargePercent), nil
}
