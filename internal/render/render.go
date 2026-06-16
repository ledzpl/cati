package render

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"

	_ "golang.org/x/image/webp"
)

type Fit string
type ANSIRender string

const (
	FitContain Fit = "contain"
	FitCover   Fit = "cover"
	FitStretch Fit = "stretch"

	ANSIRenderQuarter ANSIRender = "quarter"
	ANSIRenderMosaic  ANSIRender = "mosaic"
	ANSIRenderASCII   ANSIRender = "ascii"
)

type Options struct {
	Width      int
	Height     int
	Fit        Fit
	NoColor    bool
	ANSIRender ANSIRender
}

func ParseFit(value string) (Fit, error) {
	switch Fit(value) {
	case FitContain, FitCover, FitStretch:
		return Fit(value), nil
	default:
		return "", fmt.Errorf("invalid --fit %q", value)
	}
}

func ParseANSIRender(value string) (ANSIRender, error) {
	switch ANSIRender(value) {
	case ANSIRenderQuarter, ANSIRenderMosaic, ANSIRenderASCII:
		return ANSIRender(value), nil
	default:
		return "", fmt.Errorf("invalid --ansi-render %q", value)
	}
}

func Decode(r io.Reader) (image.Image, string, error) {
	return image.Decode(r)
}

func FitCells(bounds image.Rectangle, maxWidth int, maxHeight int, allowUpscale bool) (int, int) {
	if maxWidth <= 0 {
		maxWidth = 80
	}
	if maxHeight <= 0 {
		maxHeight = 1
	}

	imgW := bounds.Dx()
	imgH := bounds.Dy()
	if imgW <= 0 || imgH <= 0 {
		return maxWidth, 1
	}

	widthLimit := maxWidth
	heightLimit := maxHeight
	if !allowUpscale {
		widthLimit = minInt(widthLimit, doubleIntSaturating(imgW))
		heightLimit = minInt(heightLimit, imgH)
	}

	heightFromWidth := cellHeightForScaledPixels(imgH, imgW, widthLimit)
	if heightFromWidth <= heightLimit {
		return maxInt(1, widthLimit), maxInt(1, heightFromWidth)
	}

	widthFromHeight := int(math.Floor(float64(imgW) * float64(heightLimit) * 2 / float64(imgH)))
	return maxInt(1, widthFromHeight), maxInt(1, heightLimit)
}

func ANSI(w io.Writer, img image.Image, opts Options) error {
	targetWidth, targetHeight := targetCells(img.Bounds(), opts)
	if targetWidth < 1 {
		targetWidth = 1
	}
	if targetHeight < 1 {
		targetHeight = 1
	}

	renderer := opts.ANSIRender
	if renderer == "" {
		renderer = ANSIRenderQuarter
	}
	if opts.NoColor || renderer == ANSIRenderASCII {
		return ascii(w, img, targetWidth, targetHeight, opts.Fit)
	}
	if renderer == ANSIRenderMosaic {
		return mosaic(w, img, targetWidth, targetHeight, opts.Fit)
	}
	return quarter(w, img, targetWidth, targetHeight, opts.Fit)
}

func targetCells(bounds image.Rectangle, opts Options) (int, int) {
	width := opts.Width
	height := opts.Height
	if width <= 0 {
		width = 80
	}

	imgW := bounds.Dx()
	imgH := bounds.Dy()
	if imgW <= 0 || imgH <= 0 {
		return width, 1
	}

	if height <= 0 {
		height = int(math.Ceil((float64(imgH) / float64(imgW)) * float64(width) / 2.0))
	}
	if opts.Height > 0 && opts.Width <= 0 {
		width = int(math.Ceil((float64(imgW) / float64(imgH)) * float64(height) * 2.0))
	}
	return width, height
}

func cellHeightForScaledPixels(pixelHeight int, pixelWidth int, cellWidth int) int {
	return maxInt(1, int(math.Ceil(float64(pixelHeight)*float64(cellWidth)/(float64(pixelWidth)*2))))
}

func doubleIntSaturating(value int) int {
	maxValue := int(^uint(0) >> 1)
	if value > maxValue/2 {
		return maxValue
	}
	return value * 2
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}
