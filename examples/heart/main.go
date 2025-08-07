package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ojparkinson/inky"
)

func main() {
	// Check if running as root (needed for GPIO access)
	if os.Geteuid() != 0 {
		fmt.Println("Warning: Not running as root. GPIO access may fail.")
		fmt.Println("Try: sudo ./main")
	}

	fmt.Println("Initializing display hardware...")
	display, err := inky.NewDisplay()
	if err != nil {
		log.Fatal("Failed to initialise the display: ", err)
	}
	defer display.Close()

	heart := `♥ Hello Pi Zero! ♥`

	fmt.Println("Displaying heart on Pi Zero...")

	if err := display.ShowText(heart); err != nil {
		log.Fatal("failed to show heart: ", err)
	}

	fmt.Println("Heart displayed!")
}
