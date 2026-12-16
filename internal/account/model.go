package account

import "errors"

const BaseInterest float32 = 0.05

var multiplierBonus = [2]float32{1.15, 2.25}

type InterestAccount interface {
	GetName() string
	GetInitialDeposit() float32
	GetInterestRate() float32
}

type FitnessCustomer struct {
	Name         string  `json:"name"`
	WeightKG     float32 `json:"weight_kg"`
	HeightCM     int     `json:"height_cm"`
	DepositSGD   float32 `json:"deposit_sgd"`
	InterestRate float32 `json:"total_interest"`
}

func (fc FitnessCustomer) GetName() string {
	return fc.Name
}

func (fc FitnessCustomer) GetInitialDeposit() float32 {
	return fc.DepositSGD
}

func (fc FitnessCustomer) GetInterestRate() (float32, error) {
	bmi, err := fc.getBMI()
	if err != nil {
		return 0, err
	}
	if bmi >= 18.5 && bmi <= 22.9 {
		return BaseInterest + (1 * multiplierBonus[1]), nil
	}
	return BaseInterest + (1 * multiplierBonus[0]), nil
}

func (fc FitnessCustomer) getBMI() (float32, error) {
	if fc.HeightCM <= 0 || fc.WeightKG <= 0 {
		return 0, errors.New("height in CM and weight in KG must be greater than 0")
	}
	heightM := float32(fc.HeightCM) / 100.0
	return fc.WeightKG / (heightM * heightM), nil
}
