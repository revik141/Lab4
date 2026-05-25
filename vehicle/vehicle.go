package vehicle

import "fmt"

type Vehicle struct {
	Brand string
	speed int
	fuel  int
}

func NewVehicle(brand string, speed int, fuel int) *Vehicle {
	v := &Vehicle{
		Brand: brand,
		speed: speed,
		fuel:  fuel,
	}
	v.validateFuel()
	return v
}

func (v *Vehicle) validateFuel() {
	if v.fuel < 0 {
		v.fuel = 0
	}
	if v.fuel > 100 {
		v.fuel = 100
	}
}

func (v *Vehicle) GetSpeed() int { return v.speed }
func (v *Vehicle) GetFuel() int  { return v.fuel }

func (v *Vehicle) SetSpeed(speed int) {
	if speed >= 0 {
		v.speed = speed
	}
}

func (v *Vehicle) SetFuel(fuel int) {
	v.fuel = fuel
	v.validateFuel()
}

func (v *Vehicle) Start() {
	fmt.Printf("%s: двигатель запущен (топливо: %d%%)\n", v.Brand, v.fuel)
}

func (v *Vehicle) Stop() {
	fmt.Printf("%s: остановка. Скорость %d → 0\n", v.Brand, v.speed)
	v.speed = 0
}

func (v *Vehicle) Accelerate(amount int) {
	if v.fuel <= 0 {
		fmt.Printf("%s: нет топлива!\n", v.Brand)
		return
	}
	v.speed += amount
	v.fuel -= amount / 5
	v.validateFuel()
	fmt.Printf("%s: разогнался до %d км/ч, топливо: %d%%\n", v.Brand, v.speed, v.fuel)
}

func (v *Vehicle) Refuel(amount int) {
	v.fuel += amount
	v.validateFuel()
	fmt.Printf("%s: заправился, топливо: %d%%\n", v.Brand, v.fuel)
}

func (v *Vehicle) Honk() {
	fmt.Printf("%s: БИП-БИП!\n", v.Brand)
}

func (v *Vehicle) Info() string {
	return fmt.Sprintf("%s [%d км/ч, топливо %d%%]", v.Brand, v.speed, v.fuel)
}
