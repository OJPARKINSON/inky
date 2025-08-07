package main

import (
	"fmt"
	"log"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/host/v3"
)

func main() {
	fmt.Println("Testing GPIO pins directly...")
	
	if _, err := host.Init(); err != nil {
		log.Fatal("Failed to initialize periph:", err)
	}

	// Test the pins we're using
	resetPin := gpioreg.ByName("GPIO27")
	busyPin := gpioreg.ByName("GPIO17")
	dcPin := gpioreg.ByName("GPIO22")

	fmt.Printf("Reset pin: %s\n", resetPin)
	fmt.Printf("Busy pin: %s\n", busyPin)
	fmt.Printf("DC pin: %s\n", dcPin)

	// Test busy pin reading
	fmt.Printf("Busy pin state: %v\n", busyPin.Read())

	// Blink the reset pin to see if display reacts
	fmt.Println("Blinking reset pin (watch for display activity)...")
	for i := 0; i < 5; i++ {
		resetPin.Out(gpio.Low)
		time.Sleep(500 * time.Millisecond)
		resetPin.Out(gpio.High)
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("Blink %d - Busy pin: %v\n", i+1, busyPin.Read())
	}

	fmt.Println("GPIO test complete")
}