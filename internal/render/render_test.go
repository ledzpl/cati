package render

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestANSIQuarter(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, A: 255})

	var out bytes.Buffer
	err := ANSI(&out, img, Options{Width: 4, Height: 2, Fit: FitStretch})
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "▀") && !strings.Contains(got, "▄") && !strings.Contains(got, "█") {
		t.Fatalf("missing quarter block glyph: %q", got)
	}
	if !strings.Contains(got, "\x1b[38;2;") {
		t.Fatalf("missing foreground color: %q", got)
	}
	if !strings.HasSuffix(got, "\x1b[0m\n") {
		t.Fatalf("missing reset suffix: %q", got)
	}
}

func TestANSIMosaic(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})

	var out bytes.Buffer
	err := ANSI(&out, img, Options{Width: 4, Height: 1, Fit: FitStretch, ANSIRender: ANSIRenderMosaic})
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "\x1b[48;2;255;0;0m  ") {
		t.Fatalf("missing red tile: %q", got)
	}
	if !strings.Contains(got, "\x1b[48;2;0;255;0m  ") {
		t.Fatalf("missing green tile: %q", got)
	}
}

func TestANSINoColor(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 2, 1))
	img.SetGray(0, 0, color.Gray{Y: 0})
	img.SetGray(1, 0, color.Gray{Y: 255})

	var out bytes.Buffer
	err := ANSI(&out, img, Options{Width: 2, Height: 1, Fit: FitStretch, NoColor: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != " @\n" {
		t.Fatalf("ANSI no color = %q, want %q", got, " @\n")
	}
}

func TestANSIHandlesEmptyImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 0, 0))

	var out bytes.Buffer
	err := ANSI(&out, img, Options{Width: 2, Height: 1, Fit: FitContain})
	if err != nil {
		t.Fatal(err)
	}
	if gotLines := strings.Count(out.String(), "\n"); gotLines != 1 {
		t.Fatalf("rendered %d lines, want 1", gotLines)
	}
}

func TestFitCellsShrinksToMaxBounds(t *testing.T) {
	width, height := FitCells(image.Rect(0, 0, 10, 200), 80, 40, false)
	if width != 4 || height != 40 {
		t.Fatalf("FitCells tall = %dx%d, want 4x40", width, height)
	}

	width, height = FitCells(image.Rect(0, 0, 200, 20), 80, 40, false)
	if width != 80 || height != 4 {
		t.Fatalf("FitCells wide = %dx%d, want 80x4", width, height)
	}
}

func TestFitCellsDoesNotUpscaleByDefault(t *testing.T) {
	width, height := FitCells(image.Rect(0, 0, 8, 8), 80, 40, false)
	if width != 16 || height != 8 {
		t.Fatalf("FitCells small = %dx%d, want 16x8", width, height)
	}

	width, height = FitCells(image.Rect(0, 0, 8, 8), 80, 40, true)
	if width != 80 || height != 40 {
		t.Fatalf("FitCells small upscale = %dx%d, want 80x40", width, height)
	}
}

func TestFitCellsHandlesHugeBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	width, height := FitCells(image.Rect(0, 0, maxInt/2+1, 1), 80, 40, false)
	if width != 80 || height != 1 {
		t.Fatalf("FitCells huge = %dx%d, want 80x1", width, height)
	}
}

func TestParseFit(t *testing.T) {
	for _, value := range []string{"contain", "cover", "stretch"} {
		if _, err := ParseFit(value); err != nil {
			t.Fatalf("ParseFit(%q): %v", value, err)
		}
	}
	if _, err := ParseFit("bad"); err == nil {
		t.Fatal("ParseFit(bad) succeeded")
	}
}

func TestParseANSIRender(t *testing.T) {
	for _, value := range []string{"quarter", "mosaic", "ascii"} {
		if _, err := ParseANSIRender(value); err != nil {
			t.Fatalf("ParseANSIRender(%q): %v", value, err)
		}
	}
	if _, err := ParseANSIRender("bad"); err == nil {
		t.Fatal("ParseANSIRender(bad) succeeded")
	}
}

func TestBestQuarterMask(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	black := color.RGBA{A: 255}

	mask, fg, bg := bestQuarterMask([4]color.RGBA{red, black, black, black})
	if mask != 1 {
		t.Fatalf("mask = %d, want 1", mask)
	}
	if fg.R != 255 || fg.G != 0 || fg.B != 0 {
		t.Fatalf("fg = %#v, want red", fg)
	}
	if bg.R != 0 || bg.G != 0 || bg.B != 0 {
		t.Fatalf("bg = %#v, want black", bg)
	}
}
