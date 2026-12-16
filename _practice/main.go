package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const baseInterest = 0.05

// fixed array (Standard, Healthy)
var multiplierBonus = [...]float32{1.15, 2.25}

// InterestAccount sets minimum number of methods required
type InterestAccount interface {
	GetName() string
	GetDeposit() float32
	GetTotalInterest() float32
	BMI() (float32, error)
	TierAndBonus() (string, float32, error)
	TotalInterestRate() error
}

type FitnessCustomer struct {
	Name          string
	WeightKG      float32
	HeightCM      int
	DepositSGD    float32
	TotalInterest float32
}

func (c FitnessCustomer) GetInitialDeposit() float32 {
	//TODO implement me
	panic("implement me")
}

func (c FitnessCustomer) GetName() string           { return c.Name }
func (c FitnessCustomer) GetDeposit() float32       { return c.DepositSGD }
func (c FitnessCustomer) GetTotalInterest() float32 { return c.TotalInterest }

// BMI Value Receiver, Read Only
func (c FitnessCustomer) BMI() (float32, error) {
	if c.HeightCM <= 0 || c.WeightKG <= 0 {
		return 0, errors.New("height in CM or weight in KG must be greater than 0")
	}
	heightM := float32(c.HeightCM) / 100.0
	bmi := c.WeightKG / (heightM * heightM)
	return bmi, nil
}

// TierAndBonus Value Receiver, Read Only
func (c FitnessCustomer) TierAndBonus() (string, float32, error) {
	bmi, err := c.BMI()
	if err != nil {
		return "", 0, err
	}

	switch {
	case bmi >= 18.5 && bmi <= 22.9:
		return "Gold Tier", multiplierBonus[1], nil
	default:
		return "Standard Tier", multiplierBonus[0], nil
	}
}

// TotalInterestRate Value Receiver, Read Only
func (c *FitnessCustomer) TotalInterestRate() error {
	_, bonus, err := c.TierAndBonus()
	if err != nil {
		return err
	}
	c.TotalInterest = baseInterest + (1 * bonus)
	return nil
}

// ScaleDeposit Pointer Receiver, values can change
func (c *FitnessCustomer) ScaleDeposit() {
	c.DepositSGD *= c.TotalInterest
}

// maps are unordered
var personas = map[string]InterestAccount{
	"Subject01": &FitnessCustomer{
		Name:       "Richmond",
		WeightKG:   69,
		HeightCM:   167,
		DepositSGD: 300,
	},
	"Subject02": &FitnessCustomer{
		Name:       "Alice",
		WeightKG:   69,
		HeightCM:   175,
		DepositSGD: 115,
	},
}

func simulate(id string, acc InterestAccount, wg *sync.WaitGroup, ch chan<- string) {
	time.Sleep(500 * time.Microsecond)
	defer wg.Done()

	tier, _, err := acc.TierAndBonus()
	if err != nil {
		fmt.Printf("[%s] Error: %v\n", id, err)
		return
	}

	if err = acc.TotalInterestRate(); err != nil {
		fmt.Printf("[%s] Error: %v\n", id, err)
	}

	oldDeposit := acc.GetDeposit()
	if fc, ok := acc.(*FitnessCustomer); ok {
		fc.ScaleDeposit()
	}
	fmt.Printf(
		"Simulating %s (%s)\nTier: %s | Interest: %.2f%%\nDeposit: %.2f -> %.2f\n%s\n",
		id, acc.GetName(), tier, acc.GetTotalInterest(), oldDeposit, acc.GetDeposit(), strings.Repeat("=", 39),
	)

	ch <- fmt.Sprintf("%s (%s) new balance: %.2f", id, acc.GetName(), acc.GetDeposit())
}

func main() {
	var wg sync.WaitGroup

	// channel size of personas
	summaryCh := make(chan string, len(personas))

	for id, acc := range personas {
		wg.Add(1)
		go simulate(id, acc, &wg, summaryCh)
	}

	wg.Wait()
	for i := 0; i < len(personas); i++ {
		fmt.Println(<-summaryCh)
	}

	fmt.Println("All personas were simulated")
}
