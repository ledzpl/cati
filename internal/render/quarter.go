package render

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
)

var quarterGlyphs = [16]string{
	" ", "▘", "▝", "▀",
	"▖", "▌", "▞", "▛",
	"▗", "▚", "▐", "▜",
	"▄", "▙", "▟", "█",
}

func quarter(w io.Writer, img image.Image, width int, height int, fit Fit) error {
	scaled := scaleForANSI(img, width*2, height*4, fit)
	for cellY := 0; cellY < height; cellY++ {
		for cellX := 0; cellX < width; cellX++ {
			glyph, fg, bg := quarterCell(scaled, cellX, cellY)
			fr, fgGreen, fb := rgb(fg)
			br, bgGreen, bb := rgb(bg)
			if _, err := fmt.Fprintf(w, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm%s", fr, fgGreen, fb, br, bgGreen, bb, glyph); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, "\x1b[0m\n"); err != nil {
			return err
		}
	}
	return nil
}

func quarterCell(img *image.RGBA, cellX int, cellY int) (string, color.RGBA, color.RGBA) {
	x := cellX * 2
	y := cellY * 4
	colors := [4]color.RGBA{
		averageRGBA(img, image.Rect(x, y, x+1, y+2)),
		averageRGBA(img, image.Rect(x+1, y, x+2, y+2)),
		averageRGBA(img, image.Rect(x, y+2, x+1, y+4)),
		averageRGBA(img, image.Rect(x+1, y+2, x+2, y+4)),
	}

	mask, fg, bg := bestQuarterMask(colors)
	return quarterGlyphs[mask], fg, bg
}

func bestQuarterMask(colors [4]color.RGBA) (int, color.RGBA, color.RGBA) {
	bestMask := 0
	bestFG := color.RGBA{A: 255}
	bestBG := averageMaskedColors(colors, 0, false)
	bestError := math.Inf(1)

	for mask := 0; mask < 16; mask++ {
		fg := averageMaskedColors(colors, mask, true)
		bg := averageMaskedColors(colors, mask, false)
		err := maskError(colors, mask, fg, bg)
		if err < bestError {
			bestMask = mask
			bestFG = fg
			bestBG = bg
			bestError = err
		}
	}
	return bestMask, bestFG, bestBG
}

func averageMaskedColors(colors [4]color.RGBA, mask int, wantSet bool) color.RGBA {
	var r, g, b, a, count uint32
	for i, c := range colors {
		isSet := mask&(1<<i) != 0
		if isSet != wantSet {
			continue
		}
		r += uint32(c.R)
		g += uint32(c.G)
		b += uint32(c.B)
		a += uint32(c.A)
		count++
	}
	if count == 0 {
		return color.RGBA{A: 255}
	}
	return color.RGBA{
		R: uint8(r / count),
		G: uint8(g / count),
		B: uint8(b / count),
		A: uint8(a / count),
	}
}

func maskError(colors [4]color.RGBA, mask int, fg color.RGBA, bg color.RGBA) float64 {
	var total float64
	for i, c := range colors {
		target := bg
		if mask&(1<<i) != 0 {
			target = fg
		}
		total += colorDistance(c, target)
	}
	return total
}

func averageRGBA(img *image.RGBA, bounds image.Rectangle) color.RGBA {
	bounds = bounds.Intersect(img.Bounds())
	if bounds.Empty() {
		return color.RGBA{A: 255}
	}

	var r, g, b, a, count uint32
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			r += uint32(c.R)
			g += uint32(c.G)
			b += uint32(c.B)
			a += uint32(c.A)
			count++
		}
	}
	return color.RGBA{
		R: uint8(r / count),
		G: uint8(g / count),
		B: uint8(b / count),
		A: uint8(a / count),
	}
}

func colorDistance(a color.RGBA, b color.RGBA) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	return dr*dr*0.2126 + dg*dg*0.7152 + db*db*0.0722
}
