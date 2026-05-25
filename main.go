package main

import (
	"cars/car"
	"cars/sportscar"
	"cars/vehicle"
	"fmt"
)

func main() {
	fmt.Println("========== ДЕМОНСТРАЦИЯ ИЕРАРХИИ МАШИНЫ ==========")
	fmt.Println()

	// 1. Vehicle
	fmt.Println("--- 1. Транспортное средство (Vehicle) ---")
	v := vehicle.NewVehicle("ГАЗель", 0, 60)
	v.Start()
	v.Accelerate(30)
	v.Honk()
	fmt.Println(v.Info())
	v.Stop()
	fmt.Println()

	// 2. Car
	fmt.Println("--- 2. Автомобиль (Car наследует Vehicle) ---")
	c := car.NewCar("Toyota", "Camry", 0, 80, 4)
	c.Start()
	c.Accelerate(40)
	c.OpenDoors()
	c.Lock()
	c.LoadCargo(200)
	fmt.Println(c.CarInfo())
	c.Stop()
	fmt.Println()

	// 3. SportsCar
	fmt.Println("--- 3. Спортивный автомобиль (SportsCar наследует Car) ---")
	s := sportscar.NewSportsCar("Ferrari", "F8", 0, 90, 2, 720)
	s.Start()
	s.ActivateTurbo()
	s.Race()
	s.Drift()
	s.NOS()
	fmt.Println(s.SportsInfo())
	s.DeactivateTurbo()
	s.Refuel(20)
	s.Stop()
	fmt.Println()

	// 4. Полиморфизм
	fmt.Println("--- 4. Полиморфизм ---")
	machines := []interface {
		Start()
		Stop()
		Honk()
		Info() string
	}{
		vehicle.NewVehicle("Lada", 10, 40),
		car.NewCar("Honda", "Civic", 20, 70, 4),
		sportscar.NewSportsCar("Porsche", "911", 30, 80, 2, 580),
	}

	for i, m := range machines {
		fmt.Printf("\nМашина #%d:\n", i+1)
		m.Start()
		m.Honk()
		fmt.Println(m.Info())
		m.Stop()
	}
}
