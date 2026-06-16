package render

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"

	xdraw "golang.org/x/image/draw"
)

func mosaic(w io.Writer, img image.Image, width int, height int, fit Fit) error {
	tile := "  "
	tileWidth := maxInt(1, width/2)
	if width < 2 {
		tile = " "
	}

	scaled := scaleForANSI(img, tileWidth, height, fit)
	for y := 0; y < scaled.Bounds().Dy(); y++ {
		for x := 0; x < scaled.Bounds().Dx(); x++ {
			r, g, b := rgb(scaled.At(x, y))
			if _, err := fmt.Fprintf(w, "\x1b[48;2;%d;%d;%dm%s", r, g, b, tile); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, "\x1b[0m\n"); err != nil {
			return err
		}
	}
	return nil
}

func ascii(w io.Writer, img image.Image, width int, height int, fit Fit) error {
	const density = " .:-=+*#%@"
	scaled := scaleForANSI(img, width, height, fit)
	for y := 0; y < scaled.Bounds().Dy(); y++ {
		for x := 0; x < scaled.Bounds().Dx(); x++ {
			idx := quantize(luma(scaled.At(x, y)), len(density))
			if _, err := fmt.Fprintf(w, "%c", density[idx]); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return err
		}
	}
	return nil
}

func scaleForANSI(img image.Image, width int, height int, fit Fit) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, maxInt(1, width), maxInt(1, height)))
	fill(dst, color.RGBA{A: 255})

	src := img.Bounds()
	if src.Empty() {
		return dst
	}
	dstRect := dst.Bounds()
	switch fit {
	case FitCover:
		src = coverSourceRect(src, dstRect.Dx(), dstRect.Dy())
	case FitStretch:
	default:
		dstRect = containDestRect(src, dstRect)
	}
	xdraw.CatmullRom.Scale(dst, dstRect, img, src, xdraw.Over, nil)
	return dst
}

func containDestRect(src image.Rectangle, dst image.Rectangle) image.Rectangle {
	scale := math.Min(float64(dst.Dx())/float64(src.Dx()), float64(dst.Dy())/float64(src.Dy()))
	width := maxInt(1, int(math.Round(float64(src.Dx())*scale)))
	height := maxInt(1, int(math.Round(float64(src.Dy())*scale)))
	x := dst.Min.X + (dst.Dx()-width)/2
	y := dst.Min.Y + (dst.Dy()-height)/2
	return image.Rect(x, y, x+width, y+height)
}

func coverSourceRect(src image.Rectangle, dstWidth int, dstHeight int) image.Rectangle {
	srcAspect := float64(src.Dx()) / float64(src.Dy())
	dstAspect := float64(dstWidth) / float64(dstHeight)
	if srcAspect > dstAspect {
		width := maxInt(1, int(math.Round(float64(src.Dy())*dstAspect)))
		x := src.Min.X + (src.Dx()-width)/2
		return image.Rect(x, src.Min.Y, x+width, src.Max.Y)
	}
	height := maxInt(1, int(math.Round(float64(src.Dx())/dstAspect)))
	y := src.Min.Y + (src.Dy()-height)/2
	return image.Rect(src.Min.X, y, src.Max.X, y+height)
}

func fill(img *image.RGBA, c color.RGBA) {
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func quantize(value float64, levels int) int {
	idx := int(math.Round(clamp(value) / 255 * float64(levels-1)))
	if idx < 0 {
		return 0
	}
	if idx >= levels {
		return levels - 1
	}
	return idx
}

func luma(c color.Color) float64 {
	r, g, b := rgb(c)
	return 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func rgb(c color.Color) (uint8, uint8, uint8) {
	r, g, b, _ := c.RGBA()
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
}
