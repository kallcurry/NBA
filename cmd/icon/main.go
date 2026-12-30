// Build the court mark at each target resolution, including the Windows taskbar.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func mark(x, y float64) color.NRGBA {
	x, y = math.Abs(x-256), math.Abs(y-256)
	distance := func(side, r float64) float64 { return math.Hypot(math.Max(x-side+r, 0), math.Max(y-side+r, 0)) - r }
	if distance(255, 112) > 0 {
		return color.NRGBA{}
	}
	ring := math.Hypot(x, y)
	switch {
	case math.Abs(ring-35) < 7:
		return color.NRGBA{247, 251, 255, 255}
	case math.Abs(distance(209, 78)) < 7 || math.Abs(ring-94) < 6 || ring < 15:
		return color.NRGBA{111, 148, 255, 255}
	case distance(209, 78) < 0 && (x < 5 || (math.Abs(x-67) < 5 && y > 103) || (x < 72 && math.Abs(y-108) < 5)):
		return color.NRGBA{58, 85, 146, 255}
	case distance(209, 78) < 0:
		return color.NRGBA{22, 34, 63, 255}
	default:
		return color.NRGBA{13, 21, 39, 255}
	}
}
func render(size int) []byte {
	im := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var r, g, b, n int
			for v := range 4 {
				for u := range 4 {
					scale := 128 / float64(size)
					c := mark((float64(x*4+u)+.5)*scale, (float64(y*4+v)+.5)*scale)
					if c.A > 0 {
						r += int(c.R)
						g += int(c.G)
						b += int(c.B)
						n++
					}
				}
			}
			if n > 0 {
				im.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(255 * n / 16)})
			}
		}
	}
	var out bytes.Buffer
	check(png.Encode(&out, im))
	return out.Bytes()
}
func main() {
	check(os.WriteFile("frontend/public/icon.png", render(512), 0644))
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var out, payload bytes.Buffer
	write := func(v any) { check(binary.Write(&out, binary.LittleEndian, v)) }
	write([3]uint16{0, 1, uint16(len(sizes))})
	for _, size := range sizes {
		data := render(size)
		write([4]byte{byte(size), byte(size), 0, 0})
		write([2]uint16{1, 32})
		write([2]uint32{uint32(len(data)), uint32(6 + 16*len(sizes) + payload.Len())})
		payload.Write(data)
	}
	check(os.WriteFile("dist/app.ico", append(out.Bytes(), payload.Bytes()...), 0644))
}
