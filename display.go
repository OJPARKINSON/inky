package inky

import (
	"image"
	"image/color"
	"time"

	"github.com/ojparkinson/inky/internal/hardware"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	// Display dimensions (user-facing)
	DisplayWidth  = 212
	DisplayHeight = 104

	// Internal hardware dimensions (after rotation)
	InternalWidth  = 104
	InternalHeight = 212
)

type Display struct {
	width, height int
	hw            *hardware.Hardware
}

func NewDisplay() (*Display, error) {
	hw, err := hardware.New()
	if err != nil {
		return nil, err
	}

	return &Display{
		width:  DisplayWidth,
		height: DisplayHeight,
		hw:     hw,
	}, nil
}

func (d *Display) SetImage(img image.Image) error {
	return nil
}

func (d *Display) Show() error {
	return nil
}

func (d *Display) SetBorder(colour uint8) error {
	return nil
}

func (d *Display) ShowText(text string) error {
	img := image.NewGray(image.Rect(0, 0, d.width, d.height))

	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	point := fixed.Point26_6{
		X: fixed.I(5),
		Y: fixed.I(6),
	}

	drawer := font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{color.Black},
		Face: basicfont.Face7x13,
		Dot:  point,
	}
	drawer.DrawString(text)

	return d.showImage(img)
}

func (d *Display) showImage(img image.Image) error {
	totalPixels := InternalWidth * InternalHeight
	numBytes := (totalPixels + 7) / 8
	bufA := make([]byte, numBytes)
	bufB := make([]byte, numBytes) // Red buffer (mostly zeros)

	// Single-pass pixel processing with direct bit packing
	for y := 0; y < d.height; y++ {
		for x := 0; x < d.width; x++ {
			gray := img.At(x, y)
			r, _, _, _ := gray.RGBA()

			// Apply -90° rotation: new_x = y, new_y = (width - 1 - x)
			internal_x := y
			internal_y := d.width - 1 - x

			// Direct bit index calculation (row-major order)
			bitIndex := internal_y*InternalWidth + internal_x
			byteIndex := bitIndex / 8
			bitPos := 7 - (bitIndex % 8)

			// Determine pixel value: 0=WHITE, 1=BLACK, 2=RED
			pixelValue := 0
			if r <= 32768 {
				pixelValue = 1 // BLACK
			}

			// Pack bits directly: bufA gets non-BLACK pixels as 1-bits
			if pixelValue != 1 {
				bufA[byteIndex] |= 1 << bitPos
			}

			// Pack bits directly: bufB gets RED pixels as 1-bits
			if pixelValue == 2 {
				bufB[byteIndex] |= 1 << bitPos
			}
		}
	}

	return d.updateDisplay(bufA, bufB, InternalWidth, InternalHeight)
}

func (d *Display) updateDisplay(bufA, bufB []byte, cols, rows int) error {
	if err := d.hw.Reset(); err != nil {
		return err
	}

	// Initialization sequence - batch for better error handling
	initCmds := []struct {
		cmd  byte
		data []byte
	}{
		{0x74, []byte{0x54}},                             // Analog Block Control
		{0x7E, []byte{0x3B}},                             // Digital Block Control
		{0x01, []byte{byte(rows - 1), 0x00, 0x00}},       // Gate setting
		{0x03, []byte{0x17}},                             // Gate Driving Voltage
		{0x04, []byte{0x41, 0xAC, 0x32}},                 // Source Driving Voltage
		{0x3A, []byte{0x07}},                             // Dummy line period
		{0x3B, []byte{0x04}},                             // Gate line width
		{0x11, []byte{0x03}},                             // Data entry mode
		{0x2C, []byte{0x3C}},                             // VCOM Register
		{0x3C, []byte{0x00}},                             // Border control
		{0x44, []byte{0x00, byte((cols / 8) - 1)}},       // RAM X Start/End
		{0x45, []byte{0x00, 0x00, byte(rows - 1), 0x00}}, // RAM Y Start/End
	}

	for _, cmd := range initCmds {
		if err := d.hw.WriteCommand(cmd.cmd); err != nil {
			return err
		}
		if err := d.hw.WriteData(cmd.data); err != nil {
			return err
		}
	}

	if err := d.hw.WaitForReady(); err != nil {
		return err
	}

	// Send buffer data
	for _, bufData := range []struct {
		cmd byte
		buf []byte
	}{{0x24, bufA}, {0x26, bufB}} {
		if err := d.hw.WriteCommand(0x4E); err != nil {
			return err
		}
		if err := d.hw.WriteData([]byte{0x00}); err != nil {
			return err
		}
		if err := d.hw.WriteCommand(0x4F); err != nil {
			return err
		}
		if err := d.hw.WriteData([]byte{0x00, 0x00}); err != nil {
			return err
		}

		if err := d.hw.WriteCommand(bufData.cmd); err != nil {
			return err
		}
		if err := d.hw.WriteData(bufData.buf); err != nil {
			return err
		}
	}

	// Display update sequence
	if err := d.hw.WriteCommand(0x22); err != nil {
		return err
	}
	if err := d.hw.WriteData([]byte{0xC7}); err != nil {
		return err
	}
	if err := d.hw.WriteCommand(0x20); err != nil {
		return err
	}

	time.Sleep(100 * time.Millisecond)
	return d.hw.WaitForReady()
}

func (d *Display) Close() error {
	return d.hw.Close()
}
