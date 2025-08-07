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
	fmt.Println("Testing different GPIO pin combinations for Inky pHAT...")
	
	if _, err := host.Init(); err != nil {
		log.Fatal("Failed to initialize periph:", err)
	}

	// Common pin combinations for different Inky pHAT revisions
	pinConfigs := []struct {
		name      string
		resetPin  string
		busyPin   string
		dcPin     string
	}{
		{"Standard", "GPIO27", "GPIO17", "GPIO22"},
		{"Alt1", "GPIO27", "GPIO17", "GPIO21"},    // DC on GPIO21
		{"Alt2", "GPIO25", "GPIO17", "GPIO22"},    // Reset on GPIO25  
		{"Alt3", "GPIO27", "GPIO24", "GPIO22"},    // Busy on GPIO24
		{"Original", "GPIO27", "GPIO17", "GPIO25"}, // Very early pHATs
	}

	for _, config := range pinConfigs {
		fmt.Printf("\n--- Testing %s configuration ---\n", config.name)
		fmt.Printf("Reset: %s, Busy: %s, DC: %s\n", config.resetPin, config.busyPin, config.dcPin)
		
		resetPin := gpioreg.ByName(config.resetPin)
		busyPin := gpioreg.ByName(config.busyPin)
		dcPin := gpioreg.ByName(config.dcPin)

		if resetPin == nil || busyPin == nil || dcPin == nil {
			fmt.Println("  ❌ Some pins not available")
			continue
		}

		// Test reset sequence and check busy pin response
		fmt.Println("  Initial busy state:", busyPin.Read())
		
		// Reset sequence
		resetPin.Out(gpio.High)
		time.Sleep(100 * time.Millisecond)
		resetPin.Out(gpio.Low)
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  Busy during reset:", busyPin.Read())
		resetPin.Out(gpio.High)
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  Busy after reset:", busyPin.Read())
		
		// Test DC pin
		dcPin.Out(gpio.Low)
		time.Sleep(10 * time.Millisecond)
		dcPin.Out(gpio.High)
		fmt.Println("  ✅ DC pin toggle successful")
	}
	
	fmt.Println("\nPin test complete. Look for any changes in busy pin state during reset.")
}