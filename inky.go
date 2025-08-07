package inky

import (
	"fmt"
)

type Colour int

const (
	WHITE Colour = iota
	BLACK
	RED
	YELLOW
)

type InkyDisplay struct {
	resolution [2]int
	colour     Colour
	cS0Pin     int
	dc_pin     int
	resetPin   int
	busyPin    int
	hFlip      bool
	vFlip      bool
	spiBus     string
	i2c_bus    string
	gpio       string
}

func Inky(resolution [2]int, colour Colour, hFlip bool, vFlip bool) *InkyDisplay {
	return &InkyDisplay{
		resolution: resolution,
		colour:     colour,
		cS0Pin:     8,
		dc_pin:     22,
		resetPin:   27,
		busyPin:    17,
		hFlip:      hFlip,
		vFlip:      vFlip,
		// spiBus:     nil,
		// i2c_bus:    nil,
		// gpio:       nil,
	}
}

func (i *InkyDisplay) setup() {
	fmt.Println("gpio: ", i.gpio)
}

func main() {
	fmt.Println("Welcome to the inky package")

	inky := Inky([2]int{12, 12}, BLACK, false, false)

	inky.setup()
}
