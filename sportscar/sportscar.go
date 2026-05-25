package sportscar

import (
	"cars/car"
	"fmt"
)

type SportsCar struct {
	*car.Car
	Horsepower int
	turbo      bool
}

func NewSportsCar(brand, model string, speed, fuel, doorsCount, horsepower int) *SportsCar {
	return &SportsCar{
		Car:        car.NewCar(brand, model, speed, fuel, doorsCount),
		Horsepower: horsepower,
		turbo:      false,
	}
}

func (s *SportsCar) GetHorsepower() int { return s.Horsepower }
func (s *SportsCar) IsTurbo() bool      { return s.turbo }

func (s *SportsCar) ActivateTurbo() {
	s.turbo = true
	s.Horsepower += 50
	fmt.Printf("%s %s: ТУРБО ВКЛЮЧЁН! Мощность: %d л.с. 💨\n", s.Brand, s.Model, s.Horsepower)
}

func (s *SportsCar) DeactivateTurbo() {
	if s.turbo {
		s.turbo = false
		s.Horsepower -= 50
	}
	fmt.Printf("%s %s: турбо выключен, мощность: %d л.с.\n", s.Brand, s.Model, s.Horsepower)
}

func (s *SportsCar) Drift() {
	if s.GetSpeed() < 50 {
		fmt.Printf("%s %s: слишком медленно для дрифта!\n", s.Brand, s.Model)
		return
	}
	fmt.Printf("%s %s: 🔥 ДРИФТУЕТ! 🔥\n", s.Brand, s.Model)
	s.SetFuel(s.GetFuel() - 10)
}

func (s *SportsCar) Race() {
	fmt.Printf("%s %s: 🏁 УЧАСТВУЕТ В ГОНКЕ! 🏁\n", s.Brand, s.Model)
	s.Accelerate(50)
}

func (s *SportsCar) NOS() {
	fmt.Printf("%s %s: 🚀 NITRO АКТИВИРОВАН! 🚀\n", s.Brand, s.Model)
	s.SetSpeed(s.GetSpeed() + 80)
	s.SetFuel(s.GetFuel() - 20)
	fmt.Printf("Мгновенный разгон до %d км/ч!\n", s.GetSpeed())
}

func (s *SportsCar) SportsInfo() string {
	turboStatus := "выкл"
	if s.turbo {
		turboStatus = "вкл"
	}
	return fmt.Sprintf("%s, мощность: %d л.с., турбо: %s", s.CarInfo(), s.Horsepower, turboStatus)
}
