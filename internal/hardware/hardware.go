package hardware

import (
	"fmt"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/physic" // Add this import
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"
	"periph.io/x/host/v3"
)

type Hardware struct {
	resetPin gpio.PinOut
	busyPin  gpio.PinIn
	dcPin    gpio.PinOut
	spiConn  spi.Conn
	spiPort  spi.PortCloser
}

func New() (*Hardware, error) {
	if _, err := host.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize periph: %w", err)
	}

	spiPort, err := spireg.Open("SPI0.0")
	if err != nil {
		return nil, fmt.Errorf("failed to open SPI: %w", err)
	}

	// Try Python library SPI settings: 488kHz, Mode0, 8 bits
	spiConn, err := spiPort.Connect(488*physic.KiloHertz, spi.Mode0, 8)
	if err != nil {
		spiPort.Close()
		return nil, fmt.Errorf("failed to connect SPI: %w", err)
	}

	return &Hardware{
		resetPin: gpioreg.ByName("GPIO27"), // Try original pHAT pins
		busyPin:  gpioreg.ByName("GPIO17"), // These might be different for early pHAT
		dcPin:    gpioreg.ByName("GPIO22"), // Let's also try GPIO21 if this fails
		spiConn:  spiConn,
		spiPort:  spiPort,
	}, nil
}

func (h *Hardware) Close() error {
	return h.spiPort.Close()
}

func (h *Hardware) Reset() error {
	if err := h.resetPin.Out(gpio.High); err != nil {
		return fmt.Errorf("failed to set reset high: %w", err)
	}
	time.Sleep(100 * time.Millisecond)
	
	if err := h.resetPin.Out(gpio.Low); err != nil {
		return fmt.Errorf("failed to set reset low: %w", err)
	}
	time.Sleep(100 * time.Millisecond)
	
	if err := h.resetPin.Out(gpio.High); err != nil {
		return fmt.Errorf("failed to set reset high: %w", err)
	}
	time.Sleep(100 * time.Millisecond)
	return nil
}

func (h *Hardware) IsBusy() bool {
	return h.busyPin.Read() == gpio.High
}

func (h *Hardware) WriteCommand(cmd byte) error {
	if err := h.dcPin.Out(gpio.Low); err != nil {
		return fmt.Errorf("failed to set DC low: %w", err)
	}
	return h.spiWrite([]byte{cmd})
}

func (h *Hardware) WriteData(data []byte) error {
	if err := h.dcPin.Out(gpio.High); err != nil {
		return fmt.Errorf("failed to set DC high: %w", err)
	}
	return h.spiWrite(data)
}

func (h *Hardware) spiWrite(data []byte) error {
	return h.spiConn.Tx(data, nil)
}

func (h *Hardware) WaitForReady() error {
	start := time.Now()
	for h.IsBusy() {
		time.Sleep(10 * time.Millisecond)
		if time.Since(start) > 30*time.Second {
			return fmt.Errorf("timeout waiting for display ready")
		}
	}
	return nil
}
