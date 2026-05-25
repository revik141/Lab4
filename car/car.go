package car

import (
	"cars/vehicle"
	"fmt"
)

type Car struct {
	*vehicle.Vehicle
	Model      string
	DoorsCount int
	locked     bool
}

func NewCar(brand, model string, speed, fuel, doorsCount int) *Car {
	return &Car{
		Vehicle:    vehicle.NewVehicle(brand, speed, fuel),
		Model:      model,
		DoorsCount: doorsCount,
		locked:     false,
	}
}

func (c *Car) IsLocked() bool { return c.locked }

func (c *Car) OpenDoors() {
	if c.locked {
		fmt.Printf("%s %s: двери заблокированы!\n", c.Brand, c.Model)
		return
	}
	fmt.Printf("%s %s: открываю %d дверей\n", c.Brand, c.Model, c.DoorsCount)
}

func (c *Car) CloseDoors() {
	fmt.Printf("%s %s: двери закрыты\n", c.Brand, c.Model)
}

func (c *Car) Lock() {
	c.locked = true
	fmt.Printf("%s %s: заблокирована 🔒\n", c.Brand, c.Model)
}

func (c *Car) Unlock() {
	c.locked = false
	fmt.Printf("%s %s: разблокирована 🔓\n", c.Brand, c.Model)
}

func (c *Car) LoadCargo(kg int) {
	fmt.Printf("%s %s: загружено %d кг\n", c.Brand, c.Model, kg)
}

func (c *Car) CarInfo() string {
	status := "разблокирована"
	if c.locked {
		status = "заблокирована"
	}
	return fmt.Sprintf("%s, модель: %s, дверей: %d, %s", c.Info(), c.Model, c.DoorsCount, status)
}
